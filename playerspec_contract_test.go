package sdk

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type playerSpecSchemaNode struct {
	Type                 string                          `json:"type"`
	Properties           map[string]playerSpecSchemaNode `json:"properties"`
	AdditionalProperties *bool                           `json:"additionalProperties"`
	Required             []string                        `json:"required"`
	Items                *playerSpecSchemaNode           `json:"items"`
	AnyOf                []playerSpecSchemaNode          `json:"anyOf"`
	Enum                 []any                           `json:"enum"`
	Pattern              string                          `json:"pattern"`
	Minimum              *float64                        `json:"minimum"`
	Maximum              *float64                        `json:"maximum"`
	MinItems             *int                            `json:"minItems"`
	MaxItems             *int                            `json:"maxItems"`
	Contains             *struct {
		Const float64 `json:"const"`
	} `json:"contains"`
}

func loadPlayerSpecSchema(t *testing.T) playerSpecSchemaNode {
	t.Helper()
	data, err := os.ReadFile("contracts/player-spec/v1/schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var root playerSpecSchemaNode
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatal(err)
	}
	return root
}

func (n playerSpecSchemaNode) at(t *testing.T, path ...string) playerSpecSchemaNode {
	t.Helper()
	for _, key := range path {
		switch key {
		case "[]":
			if n.Items == nil {
				t.Fatalf("schema %v: no items", path)
			}
			n = *n.Items
		default:
			child, ok := n.Properties[key]
			if !ok {
				t.Fatalf("schema %v: no property %q", path, key)
			}
			n = child
		}
	}
	return n
}

func (n playerSpecSchemaNode) strings(t *testing.T) []string {
	t.Helper()
	out := make([]string, 0, len(n.Enum))
	for _, v := range n.Enum {
		s, ok := v.(string)
		if !ok {
			t.Fatalf("non-string enum value %v", v)
		}
		out = append(out, s)
	}
	return out
}

// TestPlayerSpecVocabulariesMatchSchema pins every closed vocabulary to the
// vendored contract schema, in schema order.
func TestPlayerSpecVocabulariesMatchSchema(t *testing.T) {
	root := loadPlayerSpecSchema(t)
	cases := []struct {
		path []string
		got  []string
	}{
		{[]string{"stage"}, PlayerSpecStages()},
		{[]string{"extends"}, PlayerSpecPresets()},
		{[]string{"audioStage", "artworkSlot"}, PlayerSpecArtworkSlots()},
		{[]string{"audioStage", "subtitleLine"}, PlayerSpecSubtitleLines()},
		{[]string{"transport", "primary", "[]"}, PlayerSpecControls()},
		{[]string{"transport", "secondary", "[]"}, PlayerSpecControls()},
		{[]string{"inputs", "horizontal"}, PlayerSpecHorizontalInputs()},
		{[]string{"inputs", "nextPrevious"}, PlayerSpecNextPreviousInputs()},
		{[]string{"inputs", "vertical"}, PlayerSpecVerticalInputs()},
		{[]string{"inputs", "systemSkip"}, PlayerSpecSystemSkipInputs()},
		{[]string{"sheet", "tabs", "[]", "tab"}, PlayerSpecTabs()},
		{[]string{"sheet", "tabs", "[]", "when"}, PlayerSpecTabConditions()},
		{[]string{"playbackOptions", "speed", "remember"}, PlayerSpecSpeedRemember()},
		{[]string{"queue", "upNext"}, PlayerSpecUpNextModes()},
		{[]string{"queue", "postPlay"}, PlayerSpecPostPlayModes()},
		{[]string{"requiredCapabilities", "[]"}, PlayerSpecCapabilityIDs()},
	}
	for _, kind := range PlayerSpecSegmentKinds() {
		cases = append(cases, struct {
			path []string
			got  []string
		}{[]string{"markers", kind}, PlayerSpecMarkerBehaviours()})
	}
	for _, tc := range cases {
		if want := root.at(t, tc.path...).strings(t); !slices.Equal(tc.got, want) {
			t.Errorf("%s = %q, schema %q", strings.Join(tc.path, "."), tc.got, want)
		}
	}
	more := root.at(t, "more", "[]")
	if len(more.AnyOf) != 2 || !slices.Equal(more.AnyOf[0].strings(t), PlayerSpecHostMoreActions()) ||
		!strings.HasPrefix(more.AnyOf[1].Pattern, "^"+playerSpecActionPrefix) {
		t.Errorf("more items = %+v, want host actions then %q pattern", more.AnyOf, playerSpecActionPrefix)
	}
	if got := slices.Sorted(maps.Keys(root.at(t, "markers").Properties)); !slices.Equal(got, slices.Sorted(slices.Values(PlayerSpecSegmentKinds()))) {
		t.Errorf("markers keys = %q", got)
	}
	if got := slices.Sorted(maps.Keys(root.at(t, "playbackOptions").Properties)); !slices.Equal(got, slices.Sorted(slices.Values(PlayerSpecOptions()))) {
		t.Errorf("playbackOptions keys = %q", got)
	}
	if want := []any{string(PlayerSpecOfferWhenVideo), false}; !reflect.DeepEqual(root.at(t, "playbackOptions", "quality", "offered").Enum, want) {
		t.Errorf("quality offer = %v", root.at(t, "playbackOptions", "quality", "offered").Enum)
	}
	if want := []any{string(PlayerSpecOfferWhenMultiple), false}; !reflect.DeepEqual(root.at(t, "playbackOptions", "version", "offered").Enum, want) {
		t.Errorf("version offer = %v", root.at(t, "playbackOptions", "version", "offered").Enum)
	}
	if root.at(t, "id").Pattern != playerSpecIDPattern.String() {
		t.Errorf("id pattern = %q, want %q", root.at(t, "id").Pattern, playerSpecIDPattern)
	}
	if !slices.Equal(root.Required, []string{"schemaVersion", "id"}) {
		t.Errorf("required = %q", root.Required)
	}
}

// TestPlayerSpecBoundsMatchSchema pins every numeric and length bound.
func TestPlayerSpecBoundsMatchSchema(t *testing.T) {
	root := loadPlayerSpecSchema(t)
	rangeCases := []struct {
		path   []string
		lo, hi float64
	}{
		{[]string{"skip", "back"}, playerSpecMinSkip, playerSpecMaxSkip},
		{[]string{"skip", "forward"}, playerSpecMinSkip, playerSpecMaxSkip},
		{[]string{"playbackOptions", "speed", "steps", "[]"}, playerSpecMinSpeedStep, playerSpecMaxSpeedStp},
		{[]string{"playbackOptions", "speed", "default"}, playerSpecMinSpeedDefault, playerSpecMaxSpeedDefault},
		{[]string{"playbackOptions", "sleep-timer", "presetsMinutes", "[]"}, playerSpecMinSleep, playerSpecMaxSleep},
		{[]string{"queue", "countdownSeconds"}, playerSpecMinCountdown, playerSpecMaxCountdwn},
	}
	for _, tc := range rangeCases {
		n := root.at(t, tc.path...)
		if n.Minimum == nil || n.Maximum == nil || *n.Minimum != tc.lo || *n.Maximum != tc.hi {
			t.Errorf("%s bounds = %v..%v, want %v..%v", strings.Join(tc.path, "."), n.Minimum, n.Maximum, tc.lo, tc.hi)
		}
	}
	lengthCases := []struct {
		path []string
		max  int
	}{
		{[]string{"transport", "primary"}, playerSpecMaxPrimary},
		{[]string{"transport", "secondary"}, playerSpecMaxSecondary},
		{[]string{"sheet", "tabs"}, playerSpecMaxTabs},
		{[]string{"playbackOptions", "speed", "steps"}, playerSpecMaxSpeedSteps},
		{[]string{"playbackOptions", "sleep-timer", "presetsMinutes"}, playerSpecMaxSleepPresets},
		{[]string{"more"}, playerSpecMaxMore},
	}
	for _, tc := range lengthCases {
		if n := root.at(t, tc.path...); n.MaxItems == nil || *n.MaxItems != tc.max {
			t.Errorf("%s maxItems = %v, want %d", strings.Join(tc.path, "."), n.MaxItems, tc.max)
		}
	}
	steps := root.at(t, "playbackOptions", "speed", "steps")
	if steps.MinItems == nil || *steps.MinItems != 1 || steps.Contains == nil || steps.Contains.Const != 1 {
		t.Errorf("speed.steps must require at least one item and contain 1: %+v", steps)
	}
	if v := root.at(t, "schemaVersion"); v.Minimum == nil || *v.Minimum != 1 {
		t.Errorf("schemaVersion minimum = %v", v.Minimum)
	}
}

// TestPlayerSpecTypesMatchSchema requires every schema object to be closed
// and the Go types to declare exactly its properties, recursively.
func TestPlayerSpecTypesMatchSchema(t *testing.T) {
	checkPlayerSpecType(t, "", loadPlayerSpecSchema(t), reflect.TypeFor[PlayerSpec]())
}

func checkPlayerSpecType(t *testing.T, path string, n playerSpecSchemaNode, typ reflect.Type) {
	t.Helper()
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
		typ = typ.Elem()
		if n.Type == "array" && n.Items != nil {
			n = *n.Items
		}
	}
	if n.Type != "object" {
		return
	}
	if n.AdditionalProperties == nil || *n.AdditionalProperties {
		t.Errorf("schema %q is not closed", path)
	}
	fields := map[string]reflect.Type{}
	for f := range typ.Fields() {
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		fields[name] = f.Type
	}
	if got, want := slices.Sorted(maps.Keys(fields)), slices.Sorted(maps.Keys(n.Properties)); !slices.Equal(got, want) {
		t.Errorf("%s fields %q, schema %q", typ.Name(), got, want)
	}
	for name, child := range n.Properties {
		if ft, ok := fields[name]; ok {
			checkPlayerSpecType(t, playerSpecJoin(path, name), child, ft)
		}
	}
}

// TestEmbeddedPlayerSpecPresetsAreVendoredFile requires the validator's
// embedded presets to be the vendored contract file, byte for byte.
func TestEmbeddedPlayerSpecPresetsAreVendoredFile(t *testing.T) {
	data, err := os.ReadFile("contracts/player-spec/v1/presets.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, playerSpecPresetsJSON) {
		t.Fatal("embedded presets differ from contracts/player-spec/v1/presets.json")
	}
	if got := slices.Sorted(maps.Keys(playerSpecPresetLayers)); !slices.Equal(got, slices.Sorted(slices.Values(PlayerSpecPresets()))) {
		t.Fatalf("presets = %q, want %q", got, PlayerSpecPresets())
	}
}

// TestPlayerSpecVocabularyAccessorsReturnCopies guards the package
// vocabularies against caller mutation.
func TestPlayerSpecVocabularyAccessorsReturnCopies(t *testing.T) {
	controls := PlayerSpecControls()
	controls[0] = "mutated"
	if PlayerSpecControls()[0] == "mutated" {
		t.Fatal("PlayerSpecControls exposes the package slice")
	}
	ids := PlayerSpecCapabilityIDs()
	if !slices.IsSorted(ids) || len(ids) != 54 {
		t.Fatalf("capability ids: sorted=%v len=%d", slices.IsSorted(ids), len(ids))
	}
}
