// Package updateplan resolves already-authenticated plugin package metadata
// into a deterministic offline install/update plan. It performs no I/O,
// signature verification, artifact fetching or activation.
package updateplan

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	// MaxCandidates bounds the total candidate releases accepted by Resolve.
	MaxCandidates = 1024
	// MaxModules bounds candidate and selected dependency-graph modules.
	MaxModules = 128
	// MaxCandidatesPerModule bounds solver fanout for one module.
	MaxCandidatesPerModule = 32
	// MaxSearchSteps bounds deterministic backtracking work.
	MaxSearchSteps = 100_000
	// MaxRequests bounds the roots of one requested plan.
	MaxRequests = 64
	// MaxDependencies bounds direct dependencies declared by one release.
	MaxDependencies = 32
	// MaxPlatforms bounds exact platform declarations on one release.
	MaxPlatforms = 16
	// MaxExtensionSlots bounds typed child slots declared by one parent.
	MaxExtensionSlots = 16
	// MaxPermissions bounds each slot or child permission set.
	MaxPermissions = 32
	// MaxIdentifierBytes bounds identifiers and SemVer strings.
	MaxIdentifierBytes = 128
	// MaxCPUUnits is the absolute parser bound, not a resource grant.
	MaxCPUUnits = 256
	// MaxMemoryBytes is the absolute parser bound, not a resource grant.
	MaxMemoryBytes = int64(1 << 40)
	// MaxScratchBytes is the absolute parser bound, not a resource grant.
	MaxScratchBytes = int64(8 << 40)
	// MaxWallTimeSeconds is the absolute parser bound, not a resource grant.
	MaxWallTimeSeconds = int64(7 * 24 * 60 * 60)
)

var (
	ErrInvalid    = errors.New("updateplan: invalid metadata")
	ErrNoSolution = errors.New("updateplan: no compatible release set")
	ErrCycle      = errors.New("updateplan: dependency cycle")
	ErrAuthority  = errors.New("updateplan: child authority exceeds parent slot")
	ErrComplexity = errors.New("updateplan: resolution complexity limit exceeded")

	identifierPattern = regexp.MustCompile(`^[a-z0-9]+(?:[.-][a-z0-9]+)*$`)
	hexDigestPattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Runtime is a package's ADR-0241 execution posture.
type Runtime string

const (
	RuntimeDeclarative Runtime = "declarative"
	RuntimeWASM        Runtime = "wasm"
	RuntimeWorker      Runtime = "worker"
)

// Target is the exact host against which a plan is resolved.
type Target struct {
	CoreVersion string
	SDKVersion  string
	OS          string
	Arch        string
}

// Platform is one exact native worker build target.
type Platform struct {
	OS   string
	Arch string
}

// VersionRange is an inclusive SemVer range.
type VersionRange struct {
	Floor   string
	Ceiling string
}

// Dependency requires one module in an inclusive version range.
type Dependency struct {
	ModuleID string
	Range    VersionRange
}

// Resources is an explicit maximum resource envelope.
type Resources struct {
	CPUUnits        int
	MemoryBytes     int64
	ScratchBytes    int64
	WallTimeSeconds int64
}

// ExtensionSlot is authority a parent makes available to typed child modules.
// Core and operator policy can only lower this ceiling.
type ExtensionSlot struct {
	ID                string
	Interface         string
	APIRange          VersionRange
	PermissionCeiling []string
	ResourceCeiling   Resources
}

// ExtensionBinding binds a child to one typed slot in a parent release.
type ExtensionBinding struct {
	ParentModuleID      string
	SlotID              string
	Interface           string
	InterfaceVersion    string
	RequiredPermissions []string
	RequiredResources   Resources
}

// Release is authenticated, digest-bound package metadata supplied by the
// caller. Delivery locations are deliberately absent.
type Release struct {
	ModuleID       string
	Version        string
	ArtifactSHA256 string
	Runtime        Runtime
	CoreRange      VersionRange
	SDKRange       VersionRange
	Platforms      []Platform
	Dependencies   []Dependency
	ExtensionSlots []ExtensionSlot
	Parent         *ExtensionBinding
}

// Request asks for one module. Pin is an exact SemVer when non-empty.
type Request struct {
	ModuleID string
	Pin      string
}

// Entry is one selected release in dependency-before-dependent order.
type Entry struct {
	Release Release
}

// Plan is an immutable semantic installation intent. SHA256 excludes any
// network or delivery reference and binds Target plus Entries.
type Plan struct {
	Target  Target
	Entries []Entry
	SHA256  string
}

type constraint struct {
	rangeValue VersionRange
	pin        string
}

type solveState struct {
	selected    map[string]Release
	constraints map[string][]constraint
	required    map[string]bool
}

// Resolve returns one deterministic plan or no partial plan on failure.
func Resolve(target Target, requests []Request, candidates []Release) (Plan, error) {
	if err := validateTarget(target); err != nil {
		return Plan{}, err
	}
	if len(requests) == 0 || len(requests) > MaxRequests || len(candidates) == 0 || len(candidates) > MaxCandidates {
		return Plan{}, ErrInvalid
	}

	byModule := make(map[string][]Release)
	seenRelease := make(map[string]bool)
	for _, candidate := range candidates {
		normalized, err := normalizeRelease(candidate)
		if err != nil {
			return Plan{}, err
		}
		key := normalized.ModuleID + "\x00" + normalized.Version
		if seenRelease[key] {
			return Plan{}, fmt.Errorf("%w: duplicate release %s %s", ErrInvalid, normalized.ModuleID, normalized.Version)
		}
		for _, existing := range byModule[normalized.ModuleID] {
			if compareVersion(mustVersion(existing.Version), mustVersion(normalized.Version)) == 0 {
				return Plan{}, fmt.Errorf("%w: ambiguous SemVer-equivalent release %s %s", ErrInvalid, normalized.ModuleID, normalized.Version)
			}
		}
		seenRelease[key] = true
		byModule[normalized.ModuleID] = append(byModule[normalized.ModuleID], normalized)
		if len(byModule) > MaxModules || len(byModule[normalized.ModuleID]) > MaxCandidatesPerModule {
			return Plan{}, ErrComplexity
		}
	}
	for moduleID := range byModule {
		slices.SortFunc(byModule[moduleID], func(a, b Release) int {
			return -compareVersion(mustVersion(a.Version), mustVersion(b.Version))
		})
	}

	state := solveState{
		selected:    map[string]Release{},
		constraints: map[string][]constraint{},
		required:    map[string]bool{},
	}
	seenRequest := map[string]bool{}
	for _, request := range requests {
		if !validIdentifier(request.ModuleID) || seenRequest[request.ModuleID] {
			return Plan{}, ErrInvalid
		}
		seenRequest[request.ModuleID] = true
		if request.Pin != "" {
			if !validVersion(request.Pin) {
				return Plan{}, ErrInvalid
			}
		}
		state.required[request.ModuleID] = true
		state.constraints[request.ModuleID] = append(state.constraints[request.ModuleID], constraint{pin: request.Pin})
	}

	searchBudget := MaxSearchSteps
	selected, ok, authorityFailure, cycleFailure, complexityFailure := solve(target, byModule, state, &searchBudget)
	if !ok {
		if complexityFailure {
			return Plan{}, ErrComplexity
		}
		if authorityFailure {
			return Plan{}, ErrAuthority
		}
		if cycleFailure {
			return Plan{}, ErrCycle
		}
		return Plan{}, ErrNoSolution
	}
	ordered, err := topological(selected)
	if err != nil {
		return Plan{}, err
	}
	plan := Plan{Target: target, Entries: make([]Entry, len(ordered))}
	for index, release := range ordered {
		plan.Entries[index] = Entry{Release: release}
	}
	digest := sha256.Sum256(canonicalPlan(plan))
	plan.SHA256 = hex.EncodeToString(digest[:])
	return plan, nil
}

func solve(target Target, byModule map[string][]Release, state solveState, searchBudget *int) (map[string]Release, bool, bool, bool, bool) {
	var unresolved []string
	for moduleID := range state.required {
		if _, ok := state.selected[moduleID]; !ok {
			unresolved = append(unresolved, moduleID)
		}
	}
	sort.Strings(unresolved)
	if len(unresolved) == 0 {
		if err := validateBindings(state.selected); err != nil {
			return nil, false, errors.Is(err, ErrAuthority), false, false
		}
		if _, err := topological(state.selected); err != nil {
			return nil, false, false, errors.Is(err, ErrCycle), false
		}
		return cloneSelected(state.selected), true, false, false, false
	}

	moduleID := unresolved[0]
	authorityFailure := false
	cycleFailure := false
	complexityFailure := false
	for _, candidate := range byModule[moduleID] {
		if *searchBudget == 0 {
			return nil, false, authorityFailure, cycleFailure, true
		}
		(*searchBudget)--
		if !matchesTarget(candidate, target) || !matchesConstraints(candidate.Version, state.constraints[moduleID]) {
			continue
		}
		if isPrerelease(candidate.Version) && !hasExactPin(candidate.Version, state.constraints[moduleID]) {
			continue
		}
		next := cloneState(state)
		next.selected[moduleID] = candidate
		valid := true
		for _, dependency := range candidate.Dependencies {
			next.required[dependency.ModuleID] = true
			next.constraints[dependency.ModuleID] = append(next.constraints[dependency.ModuleID], constraint{rangeValue: dependency.Range})
			if selected, exists := next.selected[dependency.ModuleID]; exists && !matchesConstraints(selected.Version, next.constraints[dependency.ModuleID]) {
				valid = false
				break
			}
		}
		if valid && candidate.Parent != nil {
			next.required[candidate.Parent.ParentModuleID] = true
		}
		if !valid {
			continue
		}
		if len(next.required) > MaxModules {
			complexityFailure = true
			continue
		}
		if result, ok, auth, cycle, complexity := solve(target, byModule, next, searchBudget); ok {
			return result, true, false, false, false
		} else {
			if complexity {
				complexityFailure = true
			}
			if auth {
				authorityFailure = true
			}
			if cycle {
				cycleFailure = true
			}
		}
	}
	return nil, false, authorityFailure, cycleFailure, complexityFailure
}

func validateTarget(target Target) error {
	if !validVersion(target.CoreVersion) {
		return ErrInvalid
	}
	if !validVersion(target.SDKVersion) || !validIdentifier(target.OS) || !validIdentifier(target.Arch) {
		return ErrInvalid
	}
	return nil
}

func normalizeRelease(release Release) (Release, error) {
	release = cloneRelease(release)
	if !validIdentifier(release.ModuleID) || !hexDigestPattern.MatchString(release.ArtifactSHA256) {
		return Release{}, ErrInvalid
	}
	if !validVersion(release.Version) || !validRange(release.CoreRange) || !validRange(release.SDKRange) {
		return Release{}, ErrInvalid
	}
	if release.Runtime != RuntimeDeclarative && release.Runtime != RuntimeWASM && release.Runtime != RuntimeWorker {
		return Release{}, ErrInvalid
	}
	if len(release.Platforms) > MaxPlatforms || (release.Runtime == RuntimeWorker && len(release.Platforms) == 0) {
		return Release{}, ErrInvalid
	}
	seenPlatforms := map[string]bool{}
	for _, platform := range release.Platforms {
		if !validIdentifier(platform.OS) || !validIdentifier(platform.Arch) {
			return Release{}, ErrInvalid
		}
		key := platform.OS + "\x00" + platform.Arch
		if seenPlatforms[key] {
			return Release{}, ErrInvalid
		}
		seenPlatforms[key] = true
	}
	slices.SortFunc(release.Platforms, func(a, b Platform) int {
		if a.OS != b.OS {
			return strings.Compare(a.OS, b.OS)
		}
		return strings.Compare(a.Arch, b.Arch)
	})
	if len(release.Dependencies) > MaxDependencies {
		return Release{}, ErrInvalid
	}
	seenDependencies := map[string]bool{}
	for _, dependency := range release.Dependencies {
		if !validIdentifier(dependency.ModuleID) || dependency.ModuleID == release.ModuleID || !validRange(dependency.Range) || seenDependencies[dependency.ModuleID] {
			return Release{}, ErrInvalid
		}
		seenDependencies[dependency.ModuleID] = true
	}
	slices.SortFunc(release.Dependencies, func(a, b Dependency) int { return strings.Compare(a.ModuleID, b.ModuleID) })
	if len(release.ExtensionSlots) > MaxExtensionSlots || (release.Parent != nil && len(release.ExtensionSlots) != 0) {
		return Release{}, ErrInvalid
	}
	seenSlots := map[string]bool{}
	for index := range release.ExtensionSlots {
		slot := &release.ExtensionSlots[index]
		if !validIdentifier(slot.ID) || !validIdentifier(slot.Interface) || !validRange(slot.APIRange) ||
			seenSlots[slot.ID] || !validPermissions(slot.PermissionCeiling) || !validResources(slot.ResourceCeiling) {
			return Release{}, ErrInvalid
		}
		seenSlots[slot.ID] = true
		slices.Sort(slot.PermissionCeiling)
	}
	slices.SortFunc(release.ExtensionSlots, func(a, b ExtensionSlot) int { return strings.Compare(a.ID, b.ID) })
	if release.Parent != nil {
		binding := release.Parent
		if !validIdentifier(binding.ParentModuleID) || binding.ParentModuleID == release.ModuleID ||
			!validIdentifier(binding.SlotID) || !validIdentifier(binding.Interface) ||
			!validPermissions(binding.RequiredPermissions) || !validResources(binding.RequiredResources) {
			return Release{}, ErrInvalid
		}
		if !validVersion(binding.InterfaceVersion) {
			return Release{}, ErrInvalid
		}
		slices.Sort(binding.RequiredPermissions)
	}
	return release, nil
}

func cloneRelease(release Release) Release {
	release.Platforms = append([]Platform(nil), release.Platforms...)
	release.Dependencies = append([]Dependency(nil), release.Dependencies...)
	release.ExtensionSlots = append([]ExtensionSlot(nil), release.ExtensionSlots...)
	for index := range release.ExtensionSlots {
		release.ExtensionSlots[index].PermissionCeiling = append([]string(nil), release.ExtensionSlots[index].PermissionCeiling...)
	}
	if release.Parent != nil {
		parent := *release.Parent
		parent.RequiredPermissions = append([]string(nil), parent.RequiredPermissions...)
		release.Parent = &parent
	}
	return release
}

func validateBindings(selected map[string]Release) error {
	for _, child := range selected {
		if child.Parent == nil {
			continue
		}
		parent, ok := selected[child.Parent.ParentModuleID]
		if !ok {
			return ErrAuthority
		}
		var slot *ExtensionSlot
		for index := range parent.ExtensionSlots {
			if parent.ExtensionSlots[index].ID == child.Parent.SlotID {
				slot = &parent.ExtensionSlots[index]
				break
			}
		}
		if slot == nil || slot.Interface != child.Parent.Interface ||
			!rangeContains(slot.APIRange, child.Parent.InterfaceVersion) ||
			!subset(child.Parent.RequiredPermissions, slot.PermissionCeiling) ||
			!resourcesWithin(child.Parent.RequiredResources, slot.ResourceCeiling) {
			return ErrAuthority
		}
	}
	return nil
}

func matchesTarget(release Release, target Target) bool {
	if !rangeContains(release.CoreRange, target.CoreVersion) || !rangeContains(release.SDKRange, target.SDKVersion) {
		return false
	}
	if len(release.Platforms) == 0 {
		return release.Runtime != RuntimeWorker
	}
	for _, platform := range release.Platforms {
		if platform.OS == target.OS && platform.Arch == target.Arch {
			return true
		}
	}
	return false
}

func matchesConstraints(version string, constraints []constraint) bool {
	var pin string
	for _, constraint := range constraints {
		if constraint.pin != "" {
			if pin != "" && pin != constraint.pin {
				return false
			}
			pin = constraint.pin
			if version != constraint.pin {
				return false
			}
		}
		if constraint.rangeValue.Floor != "" && !rangeContains(constraint.rangeValue, version) {
			return false
		}
	}
	return true
}

func hasExactPin(version string, constraints []constraint) bool {
	for _, constraint := range constraints {
		if constraint.pin == version {
			return true
		}
	}
	return false
}

func topological(selected map[string]Release) ([]Release, error) {
	state := map[string]uint8{}
	ordered := make([]Release, 0, len(selected))
	var visit func(string) error
	visit = func(moduleID string) error {
		switch state[moduleID] {
		case 1:
			return ErrCycle
		case 2:
			return nil
		}
		state[moduleID] = 1
		release := selected[moduleID]
		dependencies := make([]string, 0, len(release.Dependencies)+1)
		for _, dependency := range release.Dependencies {
			dependencies = append(dependencies, dependency.ModuleID)
		}
		if release.Parent != nil {
			dependencies = append(dependencies, release.Parent.ParentModuleID)
		}
		sort.Strings(dependencies)
		dependencies = slices.Compact(dependencies)
		for _, dependency := range dependencies {
			if _, ok := selected[dependency]; !ok {
				return ErrNoSolution
			}
			if err := visit(dependency); err != nil {
				return err
			}
		}
		state[moduleID] = 2
		ordered = append(ordered, release)
		return nil
	}
	modules := make([]string, 0, len(selected))
	for moduleID := range selected {
		modules = append(modules, moduleID)
	}
	sort.Strings(modules)
	for _, moduleID := range modules {
		if err := visit(moduleID); err != nil {
			return nil, err
		}
	}
	return ordered, nil
}

func canonicalPlan(plan Plan) []byte {
	var out bytes.Buffer
	writeString(&out, "beamfall-plugin-update-plan/v1")
	writeString(&out, plan.Target.CoreVersion)
	writeString(&out, plan.Target.SDKVersion)
	writeString(&out, plan.Target.OS)
	writeString(&out, plan.Target.Arch)
	writeUint(&out, uint64(len(plan.Entries)))
	for _, entry := range plan.Entries {
		writeRelease(&out, entry.Release)
	}
	return out.Bytes()
}

func writeRelease(out *bytes.Buffer, release Release) {
	for _, value := range []string{release.ModuleID, release.Version, release.ArtifactSHA256, string(release.Runtime), release.CoreRange.Floor, release.CoreRange.Ceiling, release.SDKRange.Floor, release.SDKRange.Ceiling} {
		writeString(out, value)
	}
	writeUint(out, uint64(len(release.Platforms)))
	for _, platform := range release.Platforms {
		writeString(out, platform.OS)
		writeString(out, platform.Arch)
	}
	writeUint(out, uint64(len(release.Dependencies)))
	for _, dependency := range release.Dependencies {
		writeString(out, dependency.ModuleID)
		writeString(out, dependency.Range.Floor)
		writeString(out, dependency.Range.Ceiling)
	}
	writeUint(out, uint64(len(release.ExtensionSlots)))
	for _, slot := range release.ExtensionSlots {
		writeString(out, slot.ID)
		writeString(out, slot.Interface)
		writeString(out, slot.APIRange.Floor)
		writeString(out, slot.APIRange.Ceiling)
		writeStrings(out, slot.PermissionCeiling)
		writeResources(out, slot.ResourceCeiling)
	}
	if release.Parent == nil {
		writeUint(out, 0)
		return
	}
	writeUint(out, 1)
	for _, value := range []string{release.Parent.ParentModuleID, release.Parent.SlotID, release.Parent.Interface, release.Parent.InterfaceVersion} {
		writeString(out, value)
	}
	writeStrings(out, release.Parent.RequiredPermissions)
	writeResources(out, release.Parent.RequiredResources)
}

func writeStrings(out *bytes.Buffer, values []string) {
	writeUint(out, uint64(len(values)))
	for _, value := range values {
		writeString(out, value)
	}
}

func writeResources(out *bytes.Buffer, resources Resources) {
	writeUint(out, uint64(resources.CPUUnits))
	writeUint(out, uint64(resources.MemoryBytes))
	writeUint(out, uint64(resources.ScratchBytes))
	writeUint(out, uint64(resources.WallTimeSeconds))
}

func writeString(out *bytes.Buffer, value string) {
	writeUint(out, uint64(len(value)))
	_, _ = out.WriteString(value)
}

func writeUint(out *bytes.Buffer, value uint64) { _ = binary.Write(out, binary.BigEndian, value) }

func validIdentifier(value string) bool {
	return value != "" && len(value) <= MaxIdentifierBytes && identifierPattern.MatchString(value) && !strings.Contains(value, "..")
}

func validRange(value VersionRange) bool {
	if !validVersion(value.Floor) || !validVersion(value.Ceiling) {
		return false
	}
	floor, floorOK := parseVersion(value.Floor)
	ceiling, ceilingOK := parseVersion(value.Ceiling)
	return floorOK && ceilingOK && compareVersion(floor, ceiling) <= 0
}

func validVersion(value string) bool {
	if value == "" || len(value) > MaxIdentifierBytes {
		return false
	}
	_, ok := parseVersion(value)
	return ok
}

func rangeContains(value VersionRange, candidate string) bool {
	parsed, ok := parseVersion(candidate)
	if !ok {
		return false
	}
	return compareVersion(mustVersion(value.Floor), parsed) <= 0 && compareVersion(parsed, mustVersion(value.Ceiling)) <= 0
}

func validPermissions(values []string) bool {
	if len(values) > MaxPermissions {
		return false
	}
	seen := map[string]bool{}
	for _, value := range values {
		if !validIdentifier(value) || seen[value] {
			return false
		}
		seen[value] = true
	}
	return true
}

func validResources(value Resources) bool {
	return value.CPUUnits >= 0 && value.CPUUnits <= MaxCPUUnits &&
		value.MemoryBytes >= 0 && value.MemoryBytes <= MaxMemoryBytes &&
		value.ScratchBytes >= 0 && value.ScratchBytes <= MaxScratchBytes &&
		value.WallTimeSeconds >= 0 && value.WallTimeSeconds <= MaxWallTimeSeconds
}

func resourcesWithin(required, ceiling Resources) bool {
	return required.CPUUnits <= ceiling.CPUUnits && required.MemoryBytes <= ceiling.MemoryBytes &&
		required.ScratchBytes <= ceiling.ScratchBytes && required.WallTimeSeconds <= ceiling.WallTimeSeconds
}

func subset(required, allowed []string) bool {
	set := make(map[string]bool, len(allowed))
	for _, value := range allowed {
		set[value] = true
	}
	for _, value := range required {
		if !set[value] {
			return false
		}
	}
	return true
}

func cloneState(state solveState) solveState {
	out := solveState{selected: cloneSelected(state.selected), constraints: map[string][]constraint{}, required: map[string]bool{}}
	for moduleID, constraints := range state.constraints {
		out.constraints[moduleID] = append([]constraint(nil), constraints...)
	}
	for moduleID, required := range state.required {
		out.required[moduleID] = required
	}
	return out
}

func cloneSelected(selected map[string]Release) map[string]Release {
	out := make(map[string]Release, len(selected))
	for moduleID, release := range selected {
		out[moduleID] = release
	}
	return out
}

type version struct {
	core       [3]uint64
	prerelease []string
}

func mustVersion(value string) version {
	parsed, ok := parseVersion(value)
	if !ok {
		panic("validated SemVer became invalid")
	}
	return parsed
}

func parseVersion(value string) (version, bool) {
	main := value
	if plus := strings.IndexByte(main, '+'); plus >= 0 {
		if plus == len(main)-1 || !validIdentifiers(main[plus+1:], false) {
			return version{}, false
		}
		main = main[:plus]
	}
	var prerelease []string
	if dash := strings.IndexByte(main, '-'); dash >= 0 {
		if dash == len(main)-1 || !validIdentifiers(main[dash+1:], true) {
			return version{}, false
		}
		prerelease = strings.Split(main[dash+1:], ".")
		main = main[:dash]
	}
	parts := strings.Split(main, ".")
	if len(parts) != 3 {
		return version{}, false
	}
	var parsed version
	parsed.prerelease = prerelease
	for index, part := range parts {
		if part == "" || len(part) > 1 && part[0] == '0' {
			return version{}, false
		}
		number, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return version{}, false
		}
		parsed.core[index] = number
	}
	return parsed, true
}

func validIdentifiers(value string, numericNoLeadingZero bool) bool {
	for _, part := range strings.Split(value, ".") {
		if part == "" {
			return false
		}
		numeric := true
		for _, r := range part {
			if !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == '-') {
				return false
			}
			if r < '0' || r > '9' {
				numeric = false
			}
		}
		if numericNoLeadingZero && numeric && len(part) > 1 && part[0] == '0' {
			return false
		}
	}
	return true
}

func compareVersion(a, b version) int {
	for index := range a.core {
		if a.core[index] < b.core[index] {
			return -1
		}
		if a.core[index] > b.core[index] {
			return 1
		}
	}
	if len(a.prerelease) == 0 && len(b.prerelease) == 0 {
		return 0
	}
	if len(a.prerelease) == 0 {
		return 1
	}
	if len(b.prerelease) == 0 {
		return -1
	}
	for index := 0; index < len(a.prerelease) && index < len(b.prerelease); index++ {
		left, right := a.prerelease[index], b.prerelease[index]
		if left == right {
			continue
		}
		leftNumeric := allDigits(left)
		rightNumeric := allDigits(right)
		switch {
		case leftNumeric && rightNumeric:
			if len(left) < len(right) || len(left) == len(right) && left < right {
				return -1
			}
			return 1
		case leftNumeric:
			return -1
		case rightNumeric:
			return 1
		default:
			return strings.Compare(left, right)
		}
	}
	return len(a.prerelease) - len(b.prerelease)
}

func allDigits(value string) bool {
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return value != ""
}

func isPrerelease(value string) bool { return len(mustVersion(value).prerelease) != 0 }
