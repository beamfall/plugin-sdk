package sdktest

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
)

// RequirePlayerSpecNegativeCorpus proves the SDK rejects, each with its
// named sdk.PlayerSpecError code, the invalid Player Spec declarations
// ADR-0246 forbids: unknown fields and vocabulary values, out-of-bounds
// skip, speed, sleep and overflow values, speed steps without 1.0, duplicate
// tabs, a control whose option is not offered, an undeclared or host-named
// plugin Action in the overflow menu, and a required capability the spec
// does not use. Each case replaces b's own PlayerSpecs, so a bundle that
// declares none is checked the same way.
func RequirePlayerSpecNegativeCorpus(t testing.TB, b sdk.Bundle) {
	t.Helper()
	if err := playerSpecNegativeCorpusError(b); err != nil {
		t.Fatal(err)
	}
}

type playerSpecNegativeCase struct {
	name, spec, code string
}

func playerSpecNegativeCorpus(b sdk.Bundle) []playerSpecNegativeCase {
	undeclared := "sdktest-undeclared"
	for slices.ContainsFunc(b.Actions, func(a sdk.ActionSpec) bool { return a.ID == undeclared }) {
		undeclared += "-x"
	}
	spec := func(body string) string { return `{"schemaVersion":1,"id":"sdktest"` + body + `}` }
	return []playerSpecNegativeCase{
		{"unknown field", spec(`,"transport":{"tertiary":["info"]}`), sdk.PlayerSpecCodeUnknownField},
		{"unknown stage", spec(`,"stage":"cinema"`), sdk.PlayerSpecCodeUnknownValue},
		{"unknown control", spec(`,"transport":{"primary":["play-pause","eject"]}`), sdk.PlayerSpecCodeUnknownValue},
		{"quality offered unconditionally", spec(`,"playbackOptions":{"quality":{"offered":true}}`), sdk.PlayerSpecCodeUnknownValue},
		{"skip above 300", spec(`,"skip":{"back":301}`), sdk.PlayerSpecCodeOutOfBounds},
		{"skip below 5", spec(`,"skip":{"forward":4}`), sdk.PlayerSpecCodeOutOfBounds},
		{"speed default out of bounds", spec(`,"playbackOptions":{"speed":{"default":2}}`), sdk.PlayerSpecCodeOutOfBounds},
		{"speed step out of bounds", spec(`,"playbackOptions":{"speed":{"steps":[1,3.5]}}`), sdk.PlayerSpecCodeOutOfBounds},
		{"sleep preset out of bounds", spec(`,"playbackOptions":{"sleep-timer":{"presetsMinutes":[721]}}`), sdk.PlayerSpecCodeOutOfBounds},
		{"more over eight entries", spec(`,"more":["mark-played","go-to-container","share","add-to-playlist","download","action:a","action:b","action:c","action:d"]`), sdk.PlayerSpecCodeOutOfBounds},
		{"speed steps without 1.0", spec(`,"playbackOptions":{"speed":{"steps":[0.5,2]}}`), sdk.PlayerSpecCodeSpeedStepsMissingOne},
		{"duplicate tab", spec(`,"sheet":{"tabs":[{"tab":"info"},{"tab":"tech"},{"tab":"tech"}]}`), sdk.PlayerSpecCodeDuplicate},
		{"control without its option", spec(`,"transport":{"primary":["play-pause","speed"]},"playbackOptions":{"speed":{"offered":false}}`), sdk.PlayerSpecCodeContradiction},
		{"empty transport", spec(`,"transport":{"primary":[]}`), sdk.PlayerSpecCodeEmptyTransport},
		{"no navigation", spec(`,"inputs":{"horizontal":"none","vertical":"none"}`), sdk.PlayerSpecCodeNoNavigation},
		{"undeclared action", spec(`,"more":["action:` + undeclared + `"]`), sdk.PlayerSpecCodeInvalidAction},
		{"action named like a host action", spec(`,"more":["action:share"]`), sdk.PlayerSpecCodeHostileMore},
		{"required capability not used", spec(`,"requiredCapabilities":["playerspec-control-live-edge"]`), sdk.PlayerSpecCodeRequiredCapabilityNotUsed},
		{"unknown required capability", spec(`,"requiredCapabilities":["playerspec-control-teleport"]`), sdk.PlayerSpecCodeUnknownValue},
		{"unknown extends", spec(`,"extends":"cinema"`), sdk.PlayerSpecCodeUnknownExtends},
		{"invalid id", `{"schemaVersion":1,"id":"Not_An_Id"}`, sdk.PlayerSpecCodeInvalidID},
	}
}

func playerSpecNegativeCorpusError(b sdk.Bundle) error {
	for _, c := range playerSpecNegativeCorpus(b) {
		var spec sdk.PlayerSpec
		if err := json.Unmarshal([]byte(c.spec), &spec); err != nil {
			return fmt.Errorf("sdktest: player spec case %q: %w", c.name, err)
		}
		candidate := b
		candidate.PlayerSpecs = []sdk.PlayerSpec{spec}
		err := sdk.ValidateBundle(candidate)
		var specErr *sdk.PlayerSpecError
		if !errors.As(err, &specErr) || !errors.Is(err, sdk.ErrInvalidPlayerSpec) {
			return fmt.Errorf("sdktest: sdk.ValidateBundle did not reject player spec case %q with a PlayerSpecError: %v", c.name, err)
		}
		if !specErr.HasCode(c.code) {
			return fmt.Errorf("sdktest: player spec case %q rejected without %s: %v", c.name, c.code, err)
		}
	}
	return nil
}
