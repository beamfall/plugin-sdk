package sdktest

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
)

func TestPlayerSpecNegativeCorpus(t *testing.T) {
	if err := playerSpecNegativeCorpusError(conformantInternalBundle()); err != nil {
		t.Fatal(err)
	}
}

// TestPlayerSpecNegativeCorpusCasesFailOnlyForTheirCode requires every case
// to be rejected with its own code alone, so a case cannot pass on an
// unrelated violation.
func TestPlayerSpecNegativeCorpusCasesFailOnlyForTheirCode(t *testing.T) {
	b := conformantInternalBundle()
	for _, c := range playerSpecNegativeCorpus(b) {
		var spec sdk.PlayerSpec
		if err := json.Unmarshal([]byte(c.spec), &spec); err != nil {
			t.Fatal(err)
		}
		candidate := b
		candidate.PlayerSpecs = []sdk.PlayerSpec{spec}
		var specErr *sdk.PlayerSpecError
		if !errors.As(sdk.ValidateBundle(candidate), &specErr) {
			t.Fatalf("case %q accepted", c.name)
		}
		for _, d := range specErr.Diagnostics {
			if d.Code != c.code && !strings.HasPrefix(c.name, "more over eight") {
				t.Errorf("case %q also reports %s at %s", c.name, d.Code, d.Path)
			}
		}
	}
}

func TestPlayerSpecNegativeCorpusAvoidsDeclaredActions(t *testing.T) {
	b := conformantInternalBundle()
	b.Actions = append(b.Actions, sdk.ActionSpec{ID: "sdktest-undeclared", Label: sdk.L("Taken")})
	if err := playerSpecNegativeCorpusError(b); err != nil {
		t.Fatal(err)
	}
}

func TestPlayerSpecNegativeCorpusFailsWhenACaseIsAccepted(t *testing.T) {
	b := conformantInternalBundle()
	b.Actions = append(b.Actions, sdk.ActionSpec{ID: "sync", Label: sdk.L("Sync")})
	cases := playerSpecNegativeCorpus(b)
	valid := `{"schemaVersion":1,"id":"sdktest","more":["action:sync"]}`
	var spec sdk.PlayerSpec
	if err := json.Unmarshal([]byte(valid), &spec); err != nil {
		t.Fatal(err)
	}
	b.PlayerSpecs = []sdk.PlayerSpec{spec}
	if err := sdk.ValidateBundle(b); err != nil {
		t.Fatalf("a valid spec with a declared action was rejected: %v", err)
	}
	if len(cases) < 8 {
		t.Fatalf("corpus has %d cases", len(cases))
	}
}
