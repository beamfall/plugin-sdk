package sdk

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
)

type playerSpecVector struct {
	Name    string            `json:"name"`
	ADR     string            `json:"adr"`
	Context PlayerSpecContext `json:"context"`
	Specs   []json.RawMessage `json:"specs"`
	Expect  struct {
		Accepted    []string               `json:"accepted"`
		Diagnostics []PlayerSpecDiagnostic `json:"diagnostics"`
	} `json:"expect"`
}

func loadPlayerSpecVectors(t *testing.T) []playerSpecVector {
	t.Helper()
	data, err := os.ReadFile("contracts/player-spec/v1/vectors-resolution.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		SchemaVersion  int                `json:"schemaVersion"`
		PresetsVersion string             `json:"presetsVersion"`
		Validation     []playerSpecVector `json:"validation"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.SchemaVersion != PlayerSpecSchemaVersion {
		t.Fatalf("vectors schemaVersion = %d, want %d", doc.SchemaVersion, PlayerSpecSchemaVersion)
	}
	if len(doc.Validation) == 0 {
		t.Fatal("no validation vectors")
	}
	return doc.Validation
}

// TestPlayerSpecValidationVectors runs every vendored validation vector
// through ValidatePlayerSpecs and requires the exact accepted ids and
// diagnostics core's validator produces.
func TestPlayerSpecValidationVectors(t *testing.T) {
	for _, v := range loadPlayerSpecVectors(t) {
		t.Run(v.Name, func(t *testing.T) {
			accepted, diags := ValidatePlayerSpecs(v.Specs, v.Context)
			if !slices.Equal(accepted, v.Expect.Accepted) && (len(accepted) != 0 || len(v.Expect.Accepted) != 0) {
				t.Errorf("accepted = %q, want %q", accepted, v.Expect.Accepted)
			}
			if !slices.Equal(diags, v.Expect.Diagnostics) && (len(diags) != 0 || len(v.Expect.Diagnostics) != 0) {
				t.Errorf("diagnostics = %+v, want %+v", diags, v.Expect.Diagnostics)
			}
		})
	}
}

// vectorMediaClass maps the vectors' illustrative media classes onto the
// classes a bundle may declare: the contract vectors use "spoken" and
// "music", which ValidateBundle's MediaClasses vocabulary does not include.
var vectorMediaClass = map[string]string{"spoken": "audio", "music": "video"}

func remapVectorClasses(raw json.RawMessage) json.RawMessage {
	var doc map[string]any
	if json.Unmarshal(raw, &doc) != nil {
		return raw
	}
	applies, _ := doc["appliesTo"].(map[string]any)
	classes, _ := applies["mediaClasses"].([]any)
	for i, c := range classes {
		if s, ok := c.(string); ok && vectorMediaClass[s] != "" {
			classes[i] = vectorMediaClass[s]
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return raw
	}
	return out
}

// TestPlayerSpecVectorsThroughValidateBundle declares every vector's specs
// on a bundle and requires ValidateBundle to reject exactly the vectors with
// error diagnostics, each with a *PlayerSpecError naming those diagnostics.
func TestPlayerSpecVectorsThroughValidateBundle(t *testing.T) {
	for _, v := range loadPlayerSpecVectors(t) {
		t.Run(v.Name, func(t *testing.T) {
			b := validBundle()
			b.MediaClasses = nil
			for _, c := range v.Context.MediaClasses {
				b.MediaClasses = append(b.MediaClasses, vectorMediaClass[c])
			}
			for _, kind := range v.Context.EntityKinds {
				b.EntityKinds = append(b.EntityKinds, EntityKind{Name: kind, Archetype: "container"})
			}
			for _, id := range v.Context.Actions {
				b.Actions = append(b.Actions, ActionSpec{ID: id, Label: L(id)})
			}
			for _, raw := range v.Specs {
				var spec PlayerSpec
				if err := json.Unmarshal(remapVectorClasses(raw), &spec); err != nil {
					t.Fatalf("decode spec: %v", err)
				}
				b.PlayerSpecs = append(b.PlayerSpecs, spec)
			}
			var want []PlayerSpecDiagnostic
			for _, d := range v.Expect.Diagnostics {
				if d.Severity == PlayerSpecSeverityError {
					want = append(want, d)
				}
			}
			err := ValidateBundle(b)
			if len(want) == 0 {
				if err != nil {
					t.Fatalf("ValidateBundle rejected an accepted vector: %v", err)
				}
				return
			}
			var specErr *PlayerSpecError
			if !errors.As(err, &specErr) || !errors.Is(err, ErrInvalidPlayerSpec) {
				t.Fatalf("ValidateBundle error = %v, want *PlayerSpecError", err)
			}
			if !slices.Equal(specErr.Diagnostics, want) {
				t.Fatalf("diagnostics = %+v, want %+v", specErr.Diagnostics, want)
			}
		})
	}
}

func TestBundleWithoutPlayerSpecsIsUnchanged(t *testing.T) {
	b := validBundle()
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["PlayerSpecs"]; ok {
		t.Fatalf("a bundle without PlayerSpecs serializes the field: %s", data)
	}
}

func TestPlayerSpecTypedRoundTrip(t *testing.T) {
	back, forward, countdown := 10, 30, 10
	offered, def := true, 1.0
	quality := PlayerSpecOfferWhenVideo
	spec := PlayerSpec{
		SchemaVersion:        1,
		ID:                   "episode",
		AppliesTo:            &PlayerSpecAppliesTo{EntityKinds: []string{"episode"}},
		Extends:              "audio-long-form",
		RequiredCapabilities: []string{"playerspec-option-speed"},
		Transport:            &PlayerSpecTransport{Primary: []string{"skip-back", "play-pause", "skip-forward"}, Secondary: []string{}},
		Skip:                 &PlayerSpecSkip{Back: &back, Forward: &forward},
		Sheet:                &PlayerSpecSheet{Tabs: []PlayerSpecSheetTab{{Tab: "chapters", When: "has-chapters"}}},
		PlaybackOptions: &PlayerSpecPlaybackOptions{
			Speed:   &PlayerSpecSpeedOption{Offered: &offered, Steps: []float64{0.75, 1, 1.5}, Default: &def},
			Quality: &PlayerSpecConditionalOffer{Offered: &quality},
			Version: &PlayerSpecConditionalOffer{Offered: new(PlayerSpecOfferCondition)},
		},
		Queue:   &PlayerSpecQueue{UpNext: "container-order", CountdownSeconds: &countdown},
		Markers: &PlayerSpecMarkers{Intro: "offer-skip"},
		More:    []string{"mark-played", "action:sync"},
	}
	data, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"schemaVersion":1,"id":"episode","appliesTo":{"entityKinds":["episode"]},"extends":"audio-long-form",` +
		`"requiredCapabilities":["playerspec-option-speed"],"transport":{"primary":["skip-back","play-pause","skip-forward"],"secondary":[]},` +
		`"skip":{"back":10,"forward":30},"sheet":{"tabs":[{"tab":"chapters","when":"has-chapters"}]},` +
		`"playbackOptions":{"speed":{"offered":true,"steps":[0.75,1,1.5],"default":1},"quality":{"offered":"when-video"},"version":{"offered":false}},` +
		`"queue":{"upNext":"container-order","countdownSeconds":10},"markers":{"intro":"offer-skip"},"more":["mark-played","action:sync"]}`
	if string(data) != want {
		t.Fatalf("marshal =\n%s\nwant\n%s", data, want)
	}
	var back2 PlayerSpec
	if err := json.Unmarshal(data, &back2); err != nil {
		t.Fatal(err)
	}
	if back2.declared != nil {
		t.Fatalf("an exactly representable spec kept its declared bytes")
	}
	again, err := json.Marshal(back2)
	if err != nil || string(again) != want {
		t.Fatalf("round trip = %s, %v", again, err)
	}

	b := validBundle()
	b.MediaClasses = []string{"audio"}
	b.EntityKinds = []EntityKind{{Name: "episode", Archetype: "container"}}
	b.Actions = []ActionSpec{{ID: "sync", Label: L("Sync")}}
	b.PlayerSpecs = []PlayerSpec{spec}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle rejected a valid spec: %v", err)
	}
}

// TestPlayerSpecKeepsUnrepresentableDeclarations proves a spec the typed
// fields cannot represent reaches validation as declared, and a newer
// schemaVersion round-trips unchanged and only warns.
func TestPlayerSpecKeepsUnrepresentableDeclarations(t *testing.T) {
	cases := []struct {
		name, raw, code string
	}{
		{"unknown field", `{"schemaVersion":1,"id":"e","transport":{"tertiary":["info"]}}`, PlayerSpecCodeUnknownField},
		{"mistyped value", `{"schemaVersion":1,"id":"e","skip":{"back":"ten"}}`, PlayerSpecCodeInvalidType},
		{"fractional skip", `{"schemaVersion":1,"id":"e","skip":{"back":10.5}}`, PlayerSpecCodeInvalidType},
		{"missing tab", `{"schemaVersion":1,"id":"e","sheet":{"tabs":[{"when":"always"}]}}`, PlayerSpecCodeMissingRequired},
		{"empty stage", `{"schemaVersion":1,"id":"e","stage":""}`, PlayerSpecCodeUnknownValue},
		{"quality true", `{"schemaVersion":1,"id":"e","playbackOptions":{"quality":{"offered":true}}}`, PlayerSpecCodeUnknownValue},
		{"missing schemaVersion", `{"id":"e"}`, PlayerSpecCodeMissingRequired},
		{"not an object", `["e"]`, PlayerSpecCodeInvalidType},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var spec PlayerSpec
			if err := json.Unmarshal([]byte(tc.raw), &spec); err != nil {
				t.Fatalf("decode: %v", err)
			}
			b := validBundle()
			b.PlayerSpecs = []PlayerSpec{spec}
			var specErr *PlayerSpecError
			if err := ValidateBundle(b); !errors.As(err, &specErr) || !specErr.HasCode(tc.code) {
				t.Fatalf("ValidateBundle = %v, want %s", err, tc.code)
			}
		})
	}

	const future = `{"schemaVersion":2,"id":"future","hologram":{"depth":3}}`
	var spec PlayerSpec
	if err := json.Unmarshal([]byte(future), &spec); err != nil {
		t.Fatal(err)
	}
	if spec.SchemaVersion != 2 || spec.ID != "future" {
		t.Fatalf("decoded identity = %d %q", spec.SchemaVersion, spec.ID)
	}
	data, err := json.Marshal(spec)
	if err != nil || string(data) != future {
		t.Fatalf("newer spec round trip = %s, %v", data, err)
	}
	b := validBundle()
	b.PlayerSpecs = []PlayerSpec{spec}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("a newer schemaVersion must warn, not reject: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"schemaVersion":`), &spec); err == nil {
		t.Fatal("malformed JSON decoded")
	}
}

func TestPlayerSpecOfferConditionCodec(t *testing.T) {
	var c PlayerSpecOfferCondition
	if err := json.Unmarshal([]byte(`false`), &c); err != nil || c != PlayerSpecOfferNever {
		t.Fatalf("false = %q, %v", c, err)
	}
	if err := json.Unmarshal([]byte(`"when-multiple"`), &c); err != nil || c != PlayerSpecOfferWhenMultiple {
		t.Fatalf("string = %q, %v", c, err)
	}
	for _, bad := range []string{`true`, `1`, `{}`} {
		if err := json.Unmarshal([]byte(bad), &c); err == nil {
			t.Fatalf("%s decoded", bad)
		}
	}
}

func TestPlayerSpecErrorMessage(t *testing.T) {
	err := &PlayerSpecError{Diagnostics: []PlayerSpecDiagnostic{
		{Code: PlayerSpecCodeInvalidAction, Severity: PlayerSpecSeverityError, Path: "more[0]", SpecID: "entry"},
		{Code: PlayerSpecCodeInvalidType, Severity: PlayerSpecSeverityError, Path: ""},
	}}
	const want = "invalid player spec: spec entry: invalid-action at more[0]; invalid-type"
	if err.Error() != want {
		t.Fatalf("Error() = %q, want %q", err.Error(), want)
	}
	if err.HasCode(PlayerSpecCodeDuplicate) {
		t.Fatal("HasCode reported an absent code")
	}
}

// TestPlayerSpecAcceptsScrubberSkipAndQueueInputs covers the Player Spec 1.2.0
// vocabulary: inputs.horizontal skip-interval-scrubber and inputs.vertical
// queue validate, and an unknown value still does not.
func TestPlayerSpecAcceptsScrubberSkipAndQueueInputs(t *testing.T) {
	ctx := PlayerSpecContext{MediaClasses: []string{"audio"}, EntityKinds: []string{"episode"}}
	spec := func(inputs string) json.RawMessage {
		return json.RawMessage(`{"schemaVersion":1,"id":"episode","appliesTo":{"entityKinds":["episode"]},"extends":"audio-long-form","inputs":` + inputs + `}`)
	}
	accepted, diags := ValidatePlayerSpecs([]json.RawMessage{spec(`{"horizontal":"skip-interval-scrubber","vertical":"queue"}`)}, ctx)
	if !slices.Equal(accepted, []string{"episode"}) || len(diags) != 0 {
		t.Fatalf("accepted=%v diags=%v", accepted, diags)
	}
	accepted, diags = ValidatePlayerSpecs([]json.RawMessage{spec(`{"horizontal":"scrubber","vertical":"queues"}`)}, ctx)
	if accepted != nil || len(diags) != 2 {
		t.Fatalf("unknown values: accepted=%v diags=%v", accepted, diags)
	}
	for _, v := range []string{"skip-interval-scrubber"} {
		if !slices.Contains(PlayerSpecHorizontalInputs(), v) {
			t.Fatalf("horizontal vocabulary lacks %q", v)
		}
	}
	if !slices.Contains(PlayerSpecVerticalInputs(), "queue") {
		t.Fatal("vertical vocabulary lacks queue")
	}
}
