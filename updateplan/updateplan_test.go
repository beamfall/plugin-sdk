package updateplan

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const fixtureDigest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

var fixtureTarget = Target{CoreVersion: "1.4.0", SDKVersion: "0.5.0", OS: "linux", Arch: "arm64"}

func fixtureRelease(moduleID, version string) Release {
	return Release{
		ModuleID: moduleID, Version: version, ArtifactSHA256: fixtureDigest, Runtime: RuntimeDeclarative,
		CoreRange: VersionRange{Floor: "1.0.0", Ceiling: "1.9.0"},
		SDKRange:  VersionRange{Floor: "0.4.0", Ceiling: "0.9.0"},
	}
}

func TestResolveDeterministicDiamond(t *testing.T) {
	common15 := fixtureRelease("shared.codec", "1.5.0")
	common18 := fixtureRelease("shared.codec", "1.8.0")
	common21 := fixtureRelease("shared.codec", "2.1.0")
	left := fixtureRelease("plugin.left", "1.0.0")
	left.Dependencies = []Dependency{{ModuleID: "shared.codec", Range: VersionRange{Floor: "1.0.0", Ceiling: "1.9.0"}}}
	right := fixtureRelease("plugin.right", "1.0.0")
	right.Dependencies = []Dependency{{ModuleID: "shared.codec", Range: VersionRange{Floor: "1.7.0", Ceiling: "2.0.0"}}}
	candidates := []Release{common15, left, common21, right, common18}
	requests := []Request{{ModuleID: "plugin.right"}, {ModuleID: "plugin.left"}}

	first, err := Resolve(fixtureTarget, requests, candidates)
	if err != nil {
		t.Fatal(err)
	}
	slices.Reverse(candidates)
	slices.Reverse(requests)
	second, err := Resolve(fixtureTarget, requests, candidates)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("plan depends on input order:\nfirst=%#v\nsecond=%#v", first, second)
	}
	if got := entryVersions(first); !reflect.DeepEqual(got, map[string]string{"shared.codec": "1.8.0", "plugin.left": "1.0.0", "plugin.right": "1.0.0"}) {
		t.Fatalf("selected versions = %#v", got)
	}
	if len(first.Entries) != 3 || first.Entries[0].Release.ModuleID != "shared.codec" {
		t.Fatalf("dependency is not first: %#v", first.Entries)
	}
}

func TestResolvePrefersStableUnlessPrereleasePinned(t *testing.T) {
	stable := fixtureRelease("plugin.reader", "1.9.0")
	preview := fixtureRelease("plugin.reader", "2.0.0-beta.2")
	plan, err := Resolve(fixtureTarget, []Request{{ModuleID: "plugin.reader"}}, []Release{preview, stable})
	if err != nil {
		t.Fatal(err)
	}
	if got := plan.Entries[0].Release.Version; got != "1.9.0" {
		t.Fatalf("selected %s, want stable 1.9.0", got)
	}
	pinned, err := Resolve(fixtureTarget, []Request{{ModuleID: "plugin.reader", Pin: "2.0.0-beta.2"}}, []Release{stable, preview})
	if err != nil {
		t.Fatal(err)
	}
	if got := pinned.Entries[0].Release.Version; got != "2.0.0-beta.2" {
		t.Fatalf("selected %s, want exact preview", got)
	}
}

func TestResolveFiltersExactWorkerPlatform(t *testing.T) {
	worker := fixtureRelease("plugin.worker", "1.0.0")
	worker.Runtime = RuntimeWorker
	worker.Platforms = []Platform{{OS: "linux", Arch: "amd64"}}
	if _, err := Resolve(fixtureTarget, []Request{{ModuleID: worker.ModuleID}}, []Release{worker}); !errors.Is(err, ErrNoSolution) {
		t.Fatalf("wrong-platform error = %v", err)
	}
	worker.Platforms = append(worker.Platforms, Platform{OS: "linux", Arch: "arm64"})
	if _, err := Resolve(fixtureTarget, []Request{{ModuleID: worker.ModuleID}}, []Release{worker}); err != nil {
		t.Fatalf("matching platform: %v", err)
	}
}

func TestResolveRejectsCycleAndUnsatisfiedIntersection(t *testing.T) {
	a := fixtureRelease("plugin.a", "1.0.0")
	b := fixtureRelease("plugin.b", "1.0.0")
	a.Dependencies = []Dependency{{ModuleID: b.ModuleID, Range: VersionRange{Floor: "1.0.0", Ceiling: "1.0.0"}}}
	b.Dependencies = []Dependency{{ModuleID: a.ModuleID, Range: VersionRange{Floor: "1.0.0", Ceiling: "1.0.0"}}}
	if _, err := Resolve(fixtureTarget, []Request{{ModuleID: a.ModuleID}}, []Release{a, b}); !errors.Is(err, ErrCycle) {
		t.Fatalf("cycle error = %v", err)
	}

	left := fixtureRelease("plugin.left", "1.0.0")
	right := fixtureRelease("plugin.right", "1.0.0")
	shared1 := fixtureRelease("shared", "1.0.0")
	shared2 := fixtureRelease("shared", "2.0.0")
	left.Dependencies = []Dependency{{ModuleID: "shared", Range: VersionRange{Floor: "1.0.0", Ceiling: "1.9.0"}}}
	right.Dependencies = []Dependency{{ModuleID: "shared", Range: VersionRange{Floor: "2.0.0", Ceiling: "2.9.0"}}}
	_, err := Resolve(fixtureTarget, []Request{{ModuleID: left.ModuleID}, {ModuleID: right.ModuleID}}, []Release{left, right, shared1, shared2})
	if !errors.Is(err, ErrNoSolution) {
		t.Fatalf("intersection error = %v", err)
	}
}

func TestResolveBacktracksFromHigherCyclicRelease(t *testing.T) {
	high := fixtureRelease("plugin.a", "2.0.0")
	low := fixtureRelease("plugin.a", "1.0.0")
	dependency := fixtureRelease("plugin.b", "1.0.0")
	high.Dependencies = []Dependency{{ModuleID: dependency.ModuleID, Range: VersionRange{Floor: "1.0.0", Ceiling: "1.0.0"}}}
	dependency.Dependencies = []Dependency{{ModuleID: high.ModuleID, Range: VersionRange{Floor: "2.0.0", Ceiling: "2.0.0"}}}
	plan, err := Resolve(fixtureTarget, []Request{{ModuleID: high.ModuleID}}, []Release{high, low, dependency})
	if err != nil {
		t.Fatal(err)
	}
	if got := plan.Entries[0].Release.Version; got != "1.0.0" {
		t.Fatalf("selected %s, want non-cyclic 1.0.0", got)
	}
}

func TestResolveChildAuthorityAndParentOrdering(t *testing.T) {
	parent := fixtureRelease("plugin.books", "1.0.0")
	parent.ExtensionSlots = []ExtensionSlot{{
		ID: "voices", Interface: "speech.provider", APIRange: VersionRange{Floor: "1.0.0", Ceiling: "1.2.0"},
		PermissionCeiling: []string{"model-read", "status-write"},
		ResourceCeiling:   Resources{CPUUnits: 4, MemoryBytes: 4 << 30, ScratchBytes: 8 << 30, WallTimeSeconds: 3600},
	}}
	child := fixtureRelease("plugin.books.voice", "1.0.0")
	child.Parent = &ExtensionBinding{
		ParentModuleID: parent.ModuleID, SlotID: "voices", Interface: "speech.provider", InterfaceVersion: "1.1.0",
		RequiredPermissions: []string{"model-read"},
		RequiredResources:   Resources{CPUUnits: 2, MemoryBytes: 2 << 30, ScratchBytes: 4 << 30, WallTimeSeconds: 1800},
	}
	plan, err := Resolve(fixtureTarget, []Request{{ModuleID: child.ModuleID}}, []Release{child, parent})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Entries) != 2 || plan.Entries[0].Release.ModuleID != parent.ModuleID || plan.Entries[1].Release.ModuleID != child.ModuleID {
		t.Fatalf("parent/child order = %#v", plan.Entries)
	}

	for name, mutate := range map[string]func(*Release){
		"permission escalation": func(r *Release) { r.Parent.RequiredPermissions = append(r.Parent.RequiredPermissions, "network-admin") },
		"resource escalation":   func(r *Release) { r.Parent.RequiredResources.MemoryBytes = 8 << 30 },
		"scratch when denied":   func(r *Release) { r.Parent.RequiredResources.ScratchBytes = 9 << 30 },
		"wrong interface":       func(r *Release) { r.Parent.Interface = "speech.admin" },
		"wrong API":             func(r *Release) { r.Parent.InterfaceVersion = "2.0.0" },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := cloneRelease(child)
			mutate(&candidate)
			if _, err := Resolve(fixtureTarget, []Request{{ModuleID: candidate.ModuleID}}, []Release{parent, candidate}); !errors.Is(err, ErrAuthority) {
				t.Fatalf("error = %v, want ErrAuthority", err)
			}
		})
	}

	childWithSlot := cloneRelease(child)
	childWithSlot.ExtensionSlots = append([]ExtensionSlot(nil), parent.ExtensionSlots...)
	if _, err := Resolve(fixtureTarget, []Request{{ModuleID: childWithSlot.ModuleID}}, []Release{parent, childWithSlot}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nested child slot error = %v, want ErrInvalid", err)
	}
}

func TestResolveRejectsAmbiguityAndDoesNotMutateInput(t *testing.T) {
	first := fixtureRelease("plugin.a", "1.0.0")
	duplicate := first
	duplicate.ArtifactSHA256 = strings.Repeat("a", 64)
	if _, err := Resolve(fixtureTarget, []Request{{ModuleID: first.ModuleID}}, []Release{first, duplicate}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("duplicate error = %v", err)
	}
	buildVariant := first
	first.Version = "1.0.0+build.1"
	buildVariant.Version = "1.0.0+build.2"
	if _, err := Resolve(fixtureTarget, []Request{{ModuleID: first.ModuleID}}, []Release{first, buildVariant}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("SemVer-equivalent error = %v", err)
	}

	release := fixtureRelease("plugin.sorted", "1.0.0")
	release.Platforms = []Platform{{OS: "linux", Arch: "arm64"}, {OS: "darwin", Arch: "arm64"}}
	release.ExtensionSlots = []ExtensionSlot{{
		ID: "slot", Interface: "example.slot", APIRange: VersionRange{Floor: "1.0.0", Ceiling: "1.0.0"},
		PermissionCeiling: []string{"zeta", "alpha"},
		ResourceCeiling:   Resources{CPUUnits: 1, MemoryBytes: 1, ScratchBytes: 1, WallTimeSeconds: 1},
	}}
	want := cloneRelease(release)
	if _, err := Resolve(fixtureTarget, []Request{{ModuleID: release.ModuleID}}, []Release{release}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(release, want) {
		t.Fatalf("Resolve mutated caller metadata:\ngot  %#v\nwant %#v", release, want)
	}
}

func TestPlanDigestBindsArtifact(t *testing.T) {
	release := fixtureRelease("plugin.a", "1.0.0")
	first, err := Resolve(fixtureTarget, []Request{{ModuleID: release.ModuleID}}, []Release{release})
	if err != nil {
		t.Fatal(err)
	}
	release.ArtifactSHA256 = strings.Repeat("a", 64)
	second, err := Resolve(fixtureTarget, []Request{{ModuleID: release.ModuleID}}, []Release{release})
	if err != nil {
		t.Fatal(err)
	}
	if first.SHA256 == second.SHA256 {
		t.Fatal("plan digest did not bind artifact digest")
	}
}

func TestResolveBoundsHostileMetadataAndSearchSurface(t *testing.T) {
	overlong := fixtureRelease("plugin.a", "1.0.0")
	overlong.Version = strings.Repeat("1", MaxIdentifierBytes+1) + ".0.0"
	if _, err := Resolve(fixtureTarget, []Request{{ModuleID: "plugin.a"}}, []Release{overlong}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("overlong version error = %v", err)
	}

	candidates := make([]Release, 0, MaxCandidatesPerModule+1)
	for index := 0; index <= MaxCandidatesPerModule; index++ {
		candidates = append(candidates, fixtureRelease("plugin.a", "1.0."+strconv.Itoa(index)))
	}
	if _, err := Resolve(fixtureTarget, []Request{{ModuleID: "plugin.a"}}, candidates); !errors.Is(err, ErrComplexity) {
		t.Fatalf("candidate fanout error = %v", err)
	}
}

func TestResolveBacktracksFromOverbroadCandidate(t *testing.T) {
	high := fixtureRelease("plugin.root", "2.0.0")
	candidates := []Release{high}
	for index := 0; index < MaxDependencies; index++ {
		moduleID := fmt.Sprintf("fanout.%d", index)
		high.Dependencies = append(high.Dependencies, Dependency{
			ModuleID: moduleID,
			Range:    VersionRange{Floor: "1.0.0", Ceiling: "1.0.0"},
		})
		fanout := fixtureRelease(moduleID, "1.0.0")
		for leaf := 0; leaf < MaxDependencies; leaf++ {
			fanout.Dependencies = append(fanout.Dependencies, Dependency{
				ModuleID: fmt.Sprintf("leaf.%d.%d", index, leaf),
				Range:    VersionRange{Floor: "1.0.0", Ceiling: "1.0.0"},
			})
		}
		candidates = append(candidates, fanout)
	}
	candidates[0] = high
	low := fixtureRelease("plugin.root", "1.0.0")
	candidates = append(candidates, low)
	plan, err := Resolve(fixtureTarget, []Request{{ModuleID: high.ModuleID}}, candidates)
	if err != nil {
		t.Fatal(err)
	}
	if got := plan.Entries[0].Release.Version; got != low.Version {
		t.Fatalf("selected %s, want bounded fallback %s", got, low.Version)
	}
}

func TestSemVerValidationAndPrecedence(t *testing.T) {
	ordered := []string{
		"1.0.0-alpha",
		"1.0.0-alpha.1",
		"1.0.0-alpha.beta",
		"1.0.0-beta",
		"1.0.0-beta.2",
		"1.0.0-beta.11",
		"1.0.0-rc.1",
		"1.0.0",
	}
	for index := 1; index < len(ordered); index++ {
		if compareVersion(mustVersion(ordered[index-1]), mustVersion(ordered[index])) >= 0 {
			t.Fatalf("SemVer precedence %q !< %q", ordered[index-1], ordered[index])
		}
	}
	if compareVersion(mustVersion("1.0.0+build.1"), mustVersion("1.0.0+build.2")) != 0 {
		t.Fatal("build metadata affected SemVer precedence")
	}
	for _, invalid := range []string{"", "1", "1.0", "01.0.0", "1.00.0", "1.0.0-01", "1.0.0-", "1.0.0+", "1.0.0+bad_value"} {
		if validVersion(invalid) {
			t.Errorf("validVersion(%q) = true", invalid)
		}
	}
}

func entryVersions(plan Plan) map[string]string {
	out := make(map[string]string, len(plan.Entries))
	for _, entry := range plan.Entries {
		out[entry.Release.ModuleID] = entry.Release.Version
	}
	return out
}

func FuzzResolvePermutation(f *testing.F) {
	f.Add([]byte{0, 1, 2})
	f.Add([]byte{2, 2, 1, 0, 255})
	f.Fuzz(func(t *testing.T, order []byte) {
		if len(order) > 128 {
			t.Skip()
		}
		shared := fixtureRelease("shared", "1.2.0")
		left := fixtureRelease("left", "1.0.0")
		right := fixtureRelease("right", "1.0.0")
		left.Dependencies = []Dependency{{ModuleID: "shared", Range: VersionRange{Floor: "1.0.0", Ceiling: "2.0.0"}}}
		right.Dependencies = []Dependency{{ModuleID: "shared", Range: VersionRange{Floor: "1.1.0", Ceiling: "1.9.0"}}}
		base := []Release{left, right, shared}
		permuted := append([]Release(nil), base...)
		for index, value := range order {
			a, b := index%len(permuted), int(value)%len(permuted)
			permuted[a], permuted[b] = permuted[b], permuted[a]
		}
		want, err := Resolve(fixtureTarget, []Request{{ModuleID: "left"}, {ModuleID: "right"}}, base)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Resolve(fixtureTarget, []Request{{ModuleID: "right"}, {ModuleID: "left"}}, permuted)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("permutation changed plan: %#v != %#v", got, want)
		}
	})
}

func FuzzResolveMetadata(f *testing.F) {
	f.Add("plugin.seed", "1.0.0", fixtureDigest)
	f.Add("plugin.seed", "1.0.0-alpha.1+build", strings.Repeat("a", 64))
	f.Add("../plugin", "999999999999999999999999999.0.0", "not-a-digest")
	f.Fuzz(func(t *testing.T, moduleID, version, digest string) {
		if len(moduleID)+len(version)+len(digest) > 2048 {
			t.Skip()
		}
		release := fixtureRelease(moduleID, version)
		release.ArtifactSHA256 = digest
		plan, err := Resolve(fixtureTarget, []Request{{ModuleID: moduleID}}, []Release{release})
		if err == nil && len(plan.SHA256) != 64 {
			t.Fatalf("successful plan digest length = %d", len(plan.SHA256))
		}
	})
}
