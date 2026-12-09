package sdk

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Player Spec diagnostic codes. Each names one way a declared spec breaks the
// contract; ValidateBundle reports them in a *PlayerSpecError. The codes and
// paths match core's validator and the vendored validation vectors.
const (
	PlayerSpecCodeUnknownField              = "unknown-field"
	PlayerSpecCodeUnknownValue              = "unknown-value"
	PlayerSpecCodeInvalidType               = "invalid-type"
	PlayerSpecCodeOutOfBounds               = "out-of-bounds"
	PlayerSpecCodeMissingRequired           = "missing-required"
	PlayerSpecCodeDuplicate                 = "duplicate"
	PlayerSpecCodeSpeedStepsMissingOne      = "speed-steps-missing-one"
	PlayerSpecCodeContradiction             = "contradiction"
	PlayerSpecCodeEmptyTransport            = "empty-transport"
	PlayerSpecCodeNoNavigation              = "no-navigation"
	PlayerSpecCodeInvalidAction             = "invalid-action"
	PlayerSpecCodeHostileMore               = "hostile-more"
	PlayerSpecCodeAppliesToKind             = "applies-to-kind"
	PlayerSpecCodeAppliesToClass            = "applies-to-class"
	PlayerSpecCodeAmbiguousAppliesTo        = "ambiguous-applies-to"
	PlayerSpecCodeUnknownExtends            = "unknown-extends"
	PlayerSpecCodeInvalidID                 = "invalid-id"
	PlayerSpecCodeRequiredCapabilityNotUsed = "required-capability-not-used"
	// PlayerSpecCodeNewerSchemaVersion is a warning: the spec is ignored, the
	// bundle is not rejected.
	PlayerSpecCodeNewerSchemaVersion = "newer-schema-version"
)

// Player Spec diagnostic severities.
const (
	PlayerSpecSeverityError   = "error"
	PlayerSpecSeverityWarning = "warning"
)

const (
	playerSpecMaxPrimary, playerSpecMaxSecondary  = 5, 8
	playerSpecMaxMore, playerSpecMaxMoreActions   = 8, 4
	playerSpecMaxTabs, playerSpecMaxSpeedSteps    = 8, 10
	playerSpecMaxSleepPresets                     = 8
	playerSpecMinSkip, playerSpecMaxSkip          = 5, 300
	playerSpecMinSpeedStep, playerSpecMaxSpeedStp = 0.5, 3.0
	playerSpecMinSpeedDefault                     = 0.75
	playerSpecMaxSpeedDefault                     = 1.5
	playerSpecMinSleep, playerSpecMaxSleep        = 1, 720
	playerSpecMinCountdown, playerSpecMaxCountdwn = 5, 60
	playerSpecCapabilityPrefix                    = "playerspec-"
)

// ErrInvalidPlayerSpec is the sentinel every *PlayerSpecError wraps.
var ErrInvalidPlayerSpec = errors.New("invalid player spec")

// PlayerSpecDiagnostic is one validation finding: a code, its severity, the
// JSON path inside the spec (or "playerSpecs[i]..." for bundle rules) and the
// declaring spec's id when it has one.
type PlayerSpecDiagnostic struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Path     string `json:"path"`
	SpecID   string `json:"specId,omitempty"`
}

// PlayerSpecContext is what specs are validated against: the declaring
// bundle's own EntityKinds names, MediaClasses and Action IDs.
type PlayerSpecContext struct {
	EntityKinds  []string `json:"entityKinds,omitempty"`
	MediaClasses []string `json:"mediaClasses,omitempty"`
	Actions      []string `json:"actions,omitempty"`
}

// PlayerSpecError reports the error-severity diagnostics that reject a
// bundle's Player Specs. errors.Is(err, ErrInvalidPlayerSpec) holds for it.
type PlayerSpecError struct {
	Diagnostics []PlayerSpecDiagnostic
}

func (e *PlayerSpecError) Error() string {
	parts := make([]string, 0, len(e.Diagnostics))
	for _, d := range e.Diagnostics {
		part := d.Code
		if d.Path != "" {
			part += " at " + d.Path
		}
		if d.SpecID != "" {
			part = "spec " + d.SpecID + ": " + part
		}
		parts = append(parts, part)
	}
	return ErrInvalidPlayerSpec.Error() + ": " + strings.Join(parts, "; ")
}

// Unwrap returns ErrInvalidPlayerSpec.
func (e *PlayerSpecError) Unwrap() error { return ErrInvalidPlayerSpec }

// HasCode reports whether any diagnostic carries code.
func (e *PlayerSpecError) HasCode(code string) bool {
	return slices.ContainsFunc(e.Diagnostics, func(d PlayerSpecDiagnostic) bool { return d.Code == code })
}

//go:embed contracts/player-spec/v1/presets.json
var playerSpecPresetsJSON []byte

var playerSpecPresetLayers = mustLoadPlayerSpecPresets()

func mustLoadPlayerSpecPresets() map[string]map[string]any {
	var doc struct {
		SchemaVersion  int                       `json:"schemaVersion"`
		PresetsVersion string                    `json:"presetsVersion"`
		Presets        map[string]map[string]any `json:"presets"`
	}
	dec := json.NewDecoder(bytes.NewReader(playerSpecPresetsJSON))
	dec.UseNumber()
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		panic(fmt.Sprintf("sdk: embedded player spec presets: %v", err))
	}
	if len(doc.Presets) != len(playerSpecPresets) {
		panic("sdk: embedded player spec presets do not match PlayerSpecPresets")
	}
	for _, name := range playerSpecPresets {
		if _, ok := doc.Presets[name]; !ok {
			panic("sdk: embedded player spec presets: missing " + name)
		}
	}
	return doc.Presets
}

// PlayerSpecCapabilityIDs returns the sorted rendering capability IDs a spec
// may list in RequiredCapabilities: playerspec-<field>-<value> for every
// vocabulary value except "none" and the surfaces every client guarantees
// (play-pause, audio-subtitles and the info, audio and subtitles tabs).
func PlayerSpecCapabilityIDs() []string {
	var out []string
	for _, field := range playerSpecCapabilityFields() {
		for _, value := range field.values {
			if !slices.Contains(field.skip, value) {
				out = append(out, playerSpecCapabilityPrefix+field.name+"-"+value)
			}
		}
	}
	slices.Sort(out)
	return out
}

type playerSpecCapabilityField struct {
	name   string
	values []string
	skip   []string
}

func playerSpecCapabilityFields() []playerSpecCapabilityField {
	none := []string{playerSpecNone}
	return []playerSpecCapabilityField{
		{"control", playerSpecControls, playerSpecGuaranteedControls},
		{"tab", playerSpecTabs, playerSpecGuaranteedTabs},
		{"option", playerSpecOptions, nil},
		{"horizontal", playerSpecHorizontal, none},
		{"next-previous", playerSpecNextPrevious, nil},
		{"vertical", playerSpecVertical, none},
		{"system-skip", playerSpecSystemSkip, nil},
		{"up-next", playerSpecUpNext, none},
		{"post-play", playerSpecPostPlay, none},
		{"marker", playerSpecMarkerBehaviours, none},
		{"more", append(copySlice(playerSpecHostMore), "action"), nil},
	}
}

func playerSpecCapabilityFor(field, value string) string {
	if field == "more" && strings.HasPrefix(value, playerSpecActionPrefix) {
		value = "action"
	}
	for _, f := range playerSpecCapabilityFields() {
		if f.name == field && slices.Contains(f.values, value) && !slices.Contains(f.skip, value) {
			return playerSpecCapabilityPrefix + field + "-" + value
		}
	}
	return ""
}

var playerSpecIDPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var playerSpecDeclaredOnlyKeys = []string{"schemaVersion", "id", "appliesTo", "extends", "requiredCapabilities"}

var playerSpecTopLevelKeys = append(copySlice(playerSpecDeclaredOnlyKeys),
	"stage", "audioStage", "transport", "skip", "inputs", "sheet", "playbackOptions", "queue", "markers", "more")

// validatedPlayerSpec is an accepted spec's bundle-rule inputs.
type validatedPlayerSpec struct {
	id        string
	appliesTo PlayerSpecAppliesTo
}

// ValidatePlayerSpecs validates every declared spec, then the bundle rules:
// unique ids, and no two specs selecting the same plays at the same
// specificity. It returns the ids of the specs a host may use, in declared
// order, and every diagnostic. Any error-severity diagnostic rejects all of
// them (accepted is nil); a spec with a newer schemaVersion only warns and is
// left out.
func ValidatePlayerSpecs(specs []json.RawMessage, ctx PlayerSpecContext) ([]string, []PlayerSpecDiagnostic) {
	var accepted []validatedPlayerSpec
	var diags []PlayerSpecDiagnostic
	ids := map[string]bool{}
	for i, raw := range specs {
		spec, d, ok := validatePlayerSpec(raw, ctx)
		diags = append(diags, d...)
		if !ok {
			continue
		}
		if ids[spec.id] {
			diags = append(diags, PlayerSpecDiagnostic{Code: PlayerSpecCodeDuplicate, Severity: PlayerSpecSeverityError, Path: fmt.Sprintf("playerSpecs[%d].id", i), SpecID: spec.id})
			continue
		}
		ids[spec.id] = true
		for _, other := range accepted {
			if playerSpecSelectorsOverlap(spec.appliesTo, other.appliesTo) {
				diags = append(diags, PlayerSpecDiagnostic{Code: PlayerSpecCodeAmbiguousAppliesTo, Severity: PlayerSpecSeverityError, Path: fmt.Sprintf("playerSpecs[%d].appliesTo", i), SpecID: spec.id})
			}
		}
		accepted = append(accepted, spec)
	}
	if playerSpecFailed(diags) {
		return nil, diags
	}
	var out []string
	for _, spec := range accepted {
		out = append(out, spec.id)
	}
	return out, diags
}

// validatePlayerSpecs is ValidateBundle's Player Spec step.
func validatePlayerSpecs(bundle Bundle) error {
	if len(bundle.PlayerSpecs) == 0 {
		return nil
	}
	ctx := PlayerSpecContext{MediaClasses: bundle.MediaClasses}
	for _, kind := range bundle.EntityKinds {
		ctx.EntityKinds = append(ctx.EntityKinds, kind.Name)
	}
	for _, action := range bundle.Actions {
		ctx.Actions = append(ctx.Actions, action.ID)
	}
	raws := make([]json.RawMessage, len(bundle.PlayerSpecs))
	for i, spec := range bundle.PlayerSpecs {
		raw, err := json.Marshal(spec)
		if err != nil {
			return fmt.Errorf("plugin %s: player spec %d: %w", bundle.ID, i, err)
		}
		raws[i] = raw
	}
	_, diags := ValidatePlayerSpecs(raws, ctx)
	var errs []PlayerSpecDiagnostic
	for _, d := range diags {
		if d.Severity == PlayerSpecSeverityError {
			errs = append(errs, d)
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("plugin %s: %w", bundle.ID, &PlayerSpecError{Diagnostics: errs})
	}
	return nil
}

func playerSpecFailed(diags []PlayerSpecDiagnostic) bool {
	return slices.ContainsFunc(diags, func(d PlayerSpecDiagnostic) bool { return d.Severity == PlayerSpecSeverityError })
}

func playerSpecSelectorsOverlap(a, b PlayerSpecAppliesTo) bool {
	if playerSpecSpecificity(a) != playerSpecSpecificity(b) {
		return false
	}
	kinds := len(a.EntityKinds) == 0 || playerSpecIntersects(a.EntityKinds, b.EntityKinds)
	classes := len(a.MediaClasses) == 0 || playerSpecIntersects(a.MediaClasses, b.MediaClasses)
	return kinds && classes
}

func playerSpecIntersects(a, b []string) bool {
	return slices.ContainsFunc(a, func(s string) bool { return slices.Contains(b, s) })
}

// playerSpecSpecificity ranks a selector: kind and class (3) > kind (2) >
// class (1) > catch-all (0).
func playerSpecSpecificity(a PlayerSpecAppliesTo) int {
	switch {
	case len(a.EntityKinds) > 0 && len(a.MediaClasses) > 0:
		return 3
	case len(a.EntityKinds) > 0:
		return 2
	case len(a.MediaClasses) > 0:
		return 1
	}
	return 0
}

type playerSpecValidator struct {
	ctx    PlayerSpecContext
	specID string
	diags  []PlayerSpecDiagnostic
}

func (v *playerSpecValidator) add(code, path string) {
	severity := PlayerSpecSeverityError
	if code == PlayerSpecCodeNewerSchemaVersion {
		severity = PlayerSpecSeverityWarning
	}
	v.diags = append(v.diags, PlayerSpecDiagnostic{Code: code, Severity: severity, Path: path, SpecID: v.specID})
}

func (v *playerSpecValidator) failed() bool { return playerSpecFailed(v.diags) }

// validatePlayerSpec validates one declared spec fail-closed. ok is false
// when the spec must not be used.
func validatePlayerSpec(raw []byte, ctx PlayerSpecContext) (validatedPlayerSpec, []PlayerSpecDiagnostic, bool) {
	v := &playerSpecValidator{ctx: ctx}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil || dec.More() {
		v.add(PlayerSpecCodeInvalidType, "")
		return validatedPlayerSpec{}, v.diags, false
	}
	m, ok := doc.(map[string]any)
	if !ok {
		v.add(PlayerSpecCodeInvalidType, "")
		return validatedPlayerSpec{}, v.diags, false
	}
	if id, ok := m["id"].(string); ok {
		v.specID = id
	}
	version, present := m["schemaVersion"]
	if !present {
		v.add(PlayerSpecCodeMissingRequired, "schemaVersion")
		return validatedPlayerSpec{}, v.diags, false
	}
	n, isInt := playerSpecInt(version)
	if !isInt || n < 1 {
		v.add(PlayerSpecCodeInvalidType, "schemaVersion")
		return validatedPlayerSpec{}, v.diags, false
	}
	if n > PlayerSpecSchemaVersion {
		v.add(PlayerSpecCodeNewerSchemaVersion, "schemaVersion")
		return validatedPlayerSpec{}, v.diags, false
	}
	out, extends, required := v.walk(m)
	if v.failed() {
		return validatedPlayerSpec{}, v.diags, false
	}
	v.checkMerged(m, extends, required)
	if v.failed() {
		return validatedPlayerSpec{}, v.diags, false
	}
	return out, v.diags, true
}

func (v *playerSpecValidator) walk(m map[string]any) (out validatedPlayerSpec, extends string, required []string) {
	v.keys(m, "", playerSpecTopLevelKeys)
	id, ok := m["id"]
	switch s, isString := id.(string); {
	case !ok:
		v.add(PlayerSpecCodeMissingRequired, "id")
	case !isString:
		v.add(PlayerSpecCodeInvalidType, "id")
	case !playerSpecIDPattern.MatchString(s):
		v.add(PlayerSpecCodeInvalidID, "id")
	default:
		out.id = s
	}
	if raw, ok := m["appliesTo"]; ok {
		out.appliesTo = v.appliesTo(raw)
	}
	if raw, ok := m["extends"]; ok {
		s, isString := raw.(string)
		switch {
		case !isString:
			v.add(PlayerSpecCodeInvalidType, "extends")
		case !slices.Contains(playerSpecPresets, s):
			v.add(PlayerSpecCodeUnknownExtends, "extends")
		default:
			extends = s
		}
	}
	if raw, ok := m["requiredCapabilities"]; ok {
		required = v.enumList(raw, "requiredCapabilities", PlayerSpecCapabilityIDs(), 0)
	}
	v.enum(m, "stage", "stage", playerSpecStages)
	if sub, ok := v.object(m, "audioStage", "audioStage", []string{"artworkSlot", "subtitleLine"}); ok {
		v.enum(sub, "artworkSlot", "audioStage.artworkSlot", PlayerSpecArtworkSlots())
		v.enum(sub, "subtitleLine", "audioStage.subtitleLine", playerSpecSubtitleLines)
	}
	if sub, ok := v.object(m, "transport", "transport", []string{"primary", "secondary"}); ok {
		if raw, ok := sub["primary"]; ok {
			v.enumList(raw, "transport.primary", playerSpecControls, playerSpecMaxPrimary)
		}
		if raw, ok := sub["secondary"]; ok {
			v.enumList(raw, "transport.secondary", playerSpecControls, playerSpecMaxSecondary)
		}
	}
	if sub, ok := v.object(m, "skip", "skip", []string{"back", "forward"}); ok {
		v.intRange(sub, "back", "skip.back", playerSpecMinSkip, playerSpecMaxSkip)
		v.intRange(sub, "forward", "skip.forward", playerSpecMinSkip, playerSpecMaxSkip)
	}
	if sub, ok := v.object(m, "inputs", "inputs", []string{"horizontal", "nextPrevious", "vertical", "systemSkip"}); ok {
		v.enum(sub, "horizontal", "inputs.horizontal", playerSpecHorizontal)
		v.enum(sub, "nextPrevious", "inputs.nextPrevious", playerSpecNextPrevious)
		v.enum(sub, "vertical", "inputs.vertical", playerSpecVertical)
		v.enum(sub, "systemSkip", "inputs.systemSkip", playerSpecSystemSkip)
	}
	if sub, ok := v.object(m, "sheet", "sheet", []string{"tabs"}); ok {
		v.sheetTabs(sub)
	}
	if sub, ok := v.object(m, "playbackOptions", "playbackOptions", playerSpecOptions); ok {
		v.playbackOptions(sub)
	}
	if sub, ok := v.object(m, "queue", "queue", []string{"upNext", "autoplayNext", "postPlay", "countdownSeconds"}); ok {
		v.enum(sub, "upNext", "queue.upNext", playerSpecUpNext)
		v.boolean(sub, "autoplayNext", "queue.autoplayNext")
		v.enum(sub, "postPlay", "queue.postPlay", playerSpecPostPlay)
		v.intRange(sub, "countdownSeconds", "queue.countdownSeconds", playerSpecMinCountdown, playerSpecMaxCountdwn)
	}
	if sub, ok := v.object(m, "markers", "markers", playerSpecSegmentKinds); ok {
		for _, kind := range playerSpecSegmentKinds {
			v.enum(sub, kind, "markers."+kind, playerSpecMarkerBehaviours)
		}
	}
	if raw, ok := m["more"]; ok {
		v.more(raw)
	}
	return out, extends, required
}

func (v *playerSpecValidator) keys(m map[string]any, path string, allowed []string) {
	var unknown []string
	for k := range m {
		if !slices.Contains(allowed, k) {
			unknown = append(unknown, k)
		}
	}
	slices.Sort(unknown)
	for _, k := range unknown {
		v.add(PlayerSpecCodeUnknownField, playerSpecJoin(path, k))
	}
}

func playerSpecJoin(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func (v *playerSpecValidator) object(m map[string]any, key, path string, allowed []string) (map[string]any, bool) {
	raw, ok := m[key]
	if !ok {
		return nil, false
	}
	sub, ok := raw.(map[string]any)
	if !ok {
		v.add(PlayerSpecCodeInvalidType, path)
		return nil, false
	}
	v.keys(sub, path, allowed)
	return sub, true
}

func (v *playerSpecValidator) enum(m map[string]any, key, path string, values []string) {
	raw, ok := m[key]
	if !ok {
		return
	}
	s, isString := raw.(string)
	if !isString {
		v.add(PlayerSpecCodeInvalidType, path)
		return
	}
	if !slices.Contains(values, s) {
		v.add(PlayerSpecCodeUnknownValue, path)
	}
}

func (v *playerSpecValidator) boolean(m map[string]any, key, path string) {
	if raw, ok := m[key]; ok {
		if _, isBool := raw.(bool); !isBool {
			v.add(PlayerSpecCodeInvalidType, path)
		}
	}
}

func (v *playerSpecValidator) intRange(m map[string]any, key, path string, lo, hi int64) {
	raw, ok := m[key]
	if !ok {
		return
	}
	n, isInt := playerSpecInt(raw)
	if !isInt {
		v.add(PlayerSpecCodeInvalidType, path)
		return
	}
	if n < lo || n > hi {
		v.add(PlayerSpecCodeOutOfBounds, path)
	}
}

// enumList checks a list of closed values with no duplicates and an
// optional maximum length, returning the accepted values.
func (v *playerSpecValidator) enumList(raw any, path string, values []string, limit int) []string {
	list, ok := raw.([]any)
	if !ok {
		v.add(PlayerSpecCodeInvalidType, path)
		return nil
	}
	if limit > 0 && len(list) > limit {
		v.add(PlayerSpecCodeOutOfBounds, path)
	}
	seen := map[string]bool{}
	var out []string
	for i, item := range list {
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		s, isString := item.(string)
		switch {
		case !isString:
			v.add(PlayerSpecCodeInvalidType, itemPath)
		case !slices.Contains(values, s):
			v.add(PlayerSpecCodeUnknownValue, itemPath)
		case seen[s]:
			v.add(PlayerSpecCodeDuplicate, itemPath)
		default:
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func (v *playerSpecValidator) appliesTo(raw any) PlayerSpecAppliesTo {
	var out PlayerSpecAppliesTo
	m, ok := raw.(map[string]any)
	if !ok {
		v.add(PlayerSpecCodeInvalidType, "appliesTo")
		return out
	}
	v.keys(m, "appliesTo", []string{"entityKinds", "mediaClasses"})
	out.EntityKinds = v.selectorList(m, "entityKinds", v.ctx.EntityKinds, PlayerSpecCodeAppliesToKind)
	out.MediaClasses = v.selectorList(m, "mediaClasses", v.ctx.MediaClasses, PlayerSpecCodeAppliesToClass)
	return out
}

func (v *playerSpecValidator) selectorList(m map[string]any, key string, declared []string, code string) []string {
	raw, ok := m[key]
	if !ok {
		return nil
	}
	path := "appliesTo." + key
	list, ok := raw.([]any)
	if !ok {
		v.add(PlayerSpecCodeInvalidType, path)
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for i, item := range list {
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		s, isString := item.(string)
		switch {
		case !isString:
			v.add(PlayerSpecCodeInvalidType, itemPath)
		case !slices.Contains(declared, s):
			v.add(code, itemPath)
		case seen[s]:
			v.add(PlayerSpecCodeDuplicate, itemPath)
		default:
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func (v *playerSpecValidator) sheetTabs(sheet map[string]any) {
	raw, ok := sheet["tabs"]
	if !ok {
		return
	}
	list, ok := raw.([]any)
	if !ok {
		v.add(PlayerSpecCodeInvalidType, "sheet.tabs")
		return
	}
	if len(list) > playerSpecMaxTabs {
		v.add(PlayerSpecCodeOutOfBounds, "sheet.tabs")
	}
	seen := map[string]bool{}
	for i, item := range list {
		path := fmt.Sprintf("sheet.tabs[%d]", i)
		tab, ok := item.(map[string]any)
		if !ok {
			v.add(PlayerSpecCodeInvalidType, path)
			continue
		}
		v.keys(tab, path, []string{"tab", "when"})
		name, present := tab["tab"]
		s, isString := name.(string)
		switch {
		case !present:
			v.add(PlayerSpecCodeMissingRequired, path+".tab")
		case !isString:
			v.add(PlayerSpecCodeInvalidType, path+".tab")
		case !slices.Contains(playerSpecTabs, s):
			v.add(PlayerSpecCodeUnknownValue, path+".tab")
		case seen[s]:
			v.add(PlayerSpecCodeDuplicate, path+".tab")
		default:
			seen[s] = true
		}
		v.enum(tab, "when", path+".when", playerSpecWhens)
	}
}

func (v *playerSpecValidator) playbackOptions(options map[string]any) {
	if speed, ok := v.object(options, "speed", "playbackOptions.speed", []string{"offered", "steps", "default", "remember"}); ok {
		v.boolean(speed, "offered", "playbackOptions.speed.offered")
		v.speedSteps(speed)
		if raw, ok := speed["default"]; ok {
			f, isNumber := playerSpecFloat(raw)
			switch {
			case !isNumber:
				v.add(PlayerSpecCodeInvalidType, "playbackOptions.speed.default")
			case f < playerSpecMinSpeedDefault || f > playerSpecMaxSpeedDefault:
				v.add(PlayerSpecCodeOutOfBounds, "playbackOptions.speed.default")
			}
		}
		v.enum(speed, "remember", "playbackOptions.speed.remember", playerSpecSpeedRemember)
	}
	sleepKeys := []string{"offered", "presetsMinutes", "endOfItem", "endOfChapter"}
	if sleep, ok := v.object(options, "sleep-timer", "playbackOptions.sleep-timer", sleepKeys); ok {
		v.boolean(sleep, "offered", "playbackOptions.sleep-timer.offered")
		v.boolean(sleep, "endOfItem", "playbackOptions.sleep-timer.endOfItem")
		v.boolean(sleep, "endOfChapter", "playbackOptions.sleep-timer.endOfChapter")
		v.sleepPresets(sleep)
	}
	for _, key := range []string{"trim-silence", "key-tempo"} {
		if option, ok := v.object(options, key, "playbackOptions."+key, []string{"offered"}); ok {
			v.boolean(option, "offered", "playbackOptions."+key+".offered")
		}
	}
	conditional := map[string]PlayerSpecOfferCondition{"quality": PlayerSpecOfferWhenVideo, "version": PlayerSpecOfferWhenMultiple}
	for _, key := range []string{"quality", "version"} {
		option, ok := v.object(options, key, "playbackOptions."+key, []string{"offered"})
		if !ok {
			continue
		}
		raw, ok := option["offered"]
		if !ok {
			continue
		}
		path := "playbackOptions." + key + ".offered"
		switch t := raw.(type) {
		case bool:
			if t {
				v.add(PlayerSpecCodeUnknownValue, path)
			}
		case string:
			if PlayerSpecOfferCondition(t) != conditional[key] {
				v.add(PlayerSpecCodeUnknownValue, path)
			}
		default:
			v.add(PlayerSpecCodeInvalidType, path)
		}
	}
}

func (v *playerSpecValidator) speedSteps(speed map[string]any) {
	raw, ok := speed["steps"]
	if !ok {
		return
	}
	path := "playbackOptions.speed.steps"
	list, ok := raw.([]any)
	if !ok {
		v.add(PlayerSpecCodeInvalidType, path)
		return
	}
	if len(list) > playerSpecMaxSpeedSteps || len(list) == 0 {
		v.add(PlayerSpecCodeOutOfBounds, path)
	}
	hasOne := false
	seen := map[float64]bool{}
	for i, item := range list {
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		f, isNumber := playerSpecFloat(item)
		switch {
		case !isNumber:
			v.add(PlayerSpecCodeInvalidType, itemPath)
		case f < playerSpecMinSpeedStep || f > playerSpecMaxSpeedStp:
			v.add(PlayerSpecCodeOutOfBounds, itemPath)
		case seen[f]:
			v.add(PlayerSpecCodeDuplicate, itemPath)
		default:
			seen[f] = true
			hasOne = hasOne || f == 1
		}
	}
	if len(list) > 0 && !hasOne {
		v.add(PlayerSpecCodeSpeedStepsMissingOne, path)
	}
}

func (v *playerSpecValidator) sleepPresets(sleep map[string]any) {
	raw, ok := sleep["presetsMinutes"]
	if !ok {
		return
	}
	path := "playbackOptions.sleep-timer.presetsMinutes"
	list, ok := raw.([]any)
	if !ok {
		v.add(PlayerSpecCodeInvalidType, path)
		return
	}
	if len(list) > playerSpecMaxSleepPresets {
		v.add(PlayerSpecCodeOutOfBounds, path)
	}
	seen := map[int64]bool{}
	for i, item := range list {
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		n, isInt := playerSpecInt(item)
		switch {
		case !isInt:
			v.add(PlayerSpecCodeInvalidType, itemPath)
		case n < playerSpecMinSleep || n > playerSpecMaxSleep:
			v.add(PlayerSpecCodeOutOfBounds, itemPath)
		case seen[n]:
			v.add(PlayerSpecCodeDuplicate, itemPath)
		default:
			seen[n] = true
		}
	}
}

func (v *playerSpecValidator) more(raw any) {
	list, ok := raw.([]any)
	if !ok {
		v.add(PlayerSpecCodeInvalidType, "more")
		return
	}
	if len(list) > playerSpecMaxMore {
		v.add(PlayerSpecCodeOutOfBounds, "more")
	}
	seen := map[string]bool{}
	actions := 0
	for i, item := range list {
		path := fmt.Sprintf("more[%d]", i)
		s, isString := item.(string)
		if !isString {
			v.add(PlayerSpecCodeInvalidType, path)
			continue
		}
		if seen[s] {
			v.add(PlayerSpecCodeDuplicate, path)
			continue
		}
		seen[s] = true
		id, isAction := strings.CutPrefix(s, playerSpecActionPrefix)
		switch {
		case !isAction:
			if !slices.Contains(playerSpecHostMore, s) {
				v.add(PlayerSpecCodeUnknownValue, path)
			}
		case slices.Contains(playerSpecHostMore, id) || slices.Contains(playerSpecControls, id):
			// A plugin Action may not pass itself off as a host action.
			v.add(PlayerSpecCodeHostileMore, path)
		case !slices.Contains(v.ctx.Actions, id):
			v.add(PlayerSpecCodeInvalidAction, path)
		default:
			actions++
		}
	}
	if actions > playerSpecMaxMoreActions {
		v.add(PlayerSpecCodeOutOfBounds, "more")
	}
}

// checkMerged runs the rules that need the inherited preset (transport and
// navigation sanity, one home per option, requiredCapabilities used) under
// every base the spec may resolve over: its Extends preset, or both
// stream-shape presets when it names none.
func (v *playerSpecValidator) checkMerged(spec map[string]any, extends string, required []string) {
	bases := []string{"video", "audio-track"}
	if extends != "" {
		bases = []string{extends}
	}
	layer := map[string]any{}
	for k, val := range spec {
		if !slices.Contains(playerSpecDeclaredOnlyKeys, k) {
			layer[k] = val
		}
	}
	reported := map[PlayerSpecDiagnostic]bool{}
	used := map[string]int{}
	for _, base := range bases {
		merged := playerSpecDeepMerge(playerSpecDeepCopy(playerSpecPresetLayers[base]).(map[string]any), layer)
		for _, id := range playerSpecUsedCapabilities(merged) {
			used[id]++
		}
		before := len(v.diags)
		v.mergedRules(merged)
		fresh := v.diags[before:]
		v.diags = v.diags[:before]
		for _, d := range fresh {
			if !reported[d] {
				reported[d] = true
				v.diags = append(v.diags, d)
			}
		}
	}
	for i, id := range required {
		if used[id] != len(bases) {
			v.add(PlayerSpecCodeRequiredCapabilityNotUsed, fmt.Sprintf("requiredCapabilities[%d]", i))
		}
	}
}

func (v *playerSpecValidator) mergedRules(spec map[string]any) {
	primary := playerSpecStrings(spec, "transport", "primary")
	secondary := playerSpecStrings(spec, "transport", "secondary")
	if len(primary) == 0 {
		v.add(PlayerSpecCodeEmptyTransport, "transport.primary")
	}
	withPlayPause := primary
	if !slices.Contains(withPlayPause, playerSpecPlayPause) {
		withPlayPause = append(copySlice(primary), playerSpecPlayPause)
	}
	if len(withPlayPause) > playerSpecMaxPrimary {
		v.add(PlayerSpecCodeOutOfBounds, "transport.primary")
	}
	for i, c := range secondary {
		if slices.Contains(primary, c) {
			v.add(PlayerSpecCodeDuplicate, fmt.Sprintf("transport.secondary[%d]", i))
		}
	}
	all := append(copySlice(primary), secondary...)
	for _, control := range []string{"speed", "sleep-timer", "key-tempo"} {
		// Each of these controls has its option of the same name as its home.
		if slices.Contains(all, control) && !playerSpecOptionOffered(spec, control) {
			v.add(PlayerSpecCodeContradiction, "playbackOptions."+control+".offered")
		}
	}
	if playerSpecString(spec, "inputs", "horizontal") == playerSpecNone && playerSpecString(spec, "inputs", "vertical") == playerSpecNone {
		v.add(PlayerSpecCodeNoNavigation, "inputs")
	}
}

// playerSpecUsedCapabilities derives the capabilities a merged spec uses.
func playerSpecUsedCapabilities(spec map[string]any) []string {
	used := map[string]bool{}
	add := func(field, value string) {
		if id := playerSpecCapabilityFor(field, value); id != "" {
			used[id] = true
		}
	}
	for _, c := range playerSpecStrings(spec, "transport", "primary") {
		add("control", c)
	}
	for _, c := range playerSpecStrings(spec, "transport", "secondary") {
		add("control", c)
	}
	if sheet, ok := spec["sheet"].(map[string]any); ok {
		tabs, _ := sheet["tabs"].([]any)
		for _, item := range tabs {
			if tab, ok := item.(map[string]any); ok {
				name, _ := tab["tab"].(string)
				add("tab", name)
			}
		}
	}
	for _, key := range playerSpecOptions {
		if playerSpecOptionOffered(spec, key) {
			add("option", key)
		}
	}
	add("horizontal", playerSpecString(spec, "inputs", "horizontal"))
	add("next-previous", playerSpecString(spec, "inputs", "nextPrevious"))
	add("vertical", playerSpecString(spec, "inputs", "vertical"))
	add("system-skip", playerSpecString(spec, "inputs", "systemSkip"))
	add("up-next", playerSpecString(spec, "queue", "upNext"))
	add("post-play", playerSpecString(spec, "queue", "postPlay"))
	for _, kind := range playerSpecSegmentKinds {
		add("marker", playerSpecString(spec, "markers", kind))
	}
	more, _ := spec["more"].([]any)
	for _, item := range more {
		s, _ := item.(string)
		add("more", s)
	}
	out := make([]string, 0, len(used))
	for id := range used {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// playerSpecOptionOffered reports a merged option's offer. A conditional
// offer (quality, version) counts as offered.
func playerSpecOptionOffered(spec map[string]any, key string) bool {
	options, _ := spec["playbackOptions"].(map[string]any)
	option, _ := options[key].(map[string]any)
	switch offered := option["offered"].(type) {
	case bool:
		return offered
	case string:
		return offered != ""
	}
	return false
}

func playerSpecString(spec map[string]any, object, key string) string {
	sub, _ := spec[object].(map[string]any)
	s, _ := sub[key].(string)
	return s
}

func playerSpecStrings(spec map[string]any, object, key string) []string {
	sub, _ := spec[object].(map[string]any)
	list, _ := sub[key].([]any)
	out := make([]string, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func playerSpecDeepCopy(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = playerSpecDeepCopy(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = playerSpecDeepCopy(val)
		}
		return out
	default:
		return v
	}
}

// playerSpecDeepMerge overlays src onto dst: objects merge by key; arrays
// and scalars replace.
func playerSpecDeepMerge(dst, src map[string]any) map[string]any {
	for k, sv := range src {
		if sm, ok := sv.(map[string]any); ok {
			if dm, ok := dst[k].(map[string]any); ok {
				dst[k] = playerSpecDeepMerge(dm, sm)
				continue
			}
		}
		dst[k] = playerSpecDeepCopy(sv)
	}
	return dst
}

func playerSpecInt(v any) (int64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	i, err := n.Int64()
	return i, err == nil
}

func playerSpecFloat(v any) (float64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	f, err := n.Float64()
	return f, err == nil
}
