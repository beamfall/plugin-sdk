package compatibility

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
)

// validateMatrix enforces the matrix invariants that replace the old lockstep
// pin: every proven SDK version must be semver, lie in the row's declared range
// and be no newer than the current SDK, and each consumer artifact
// (ID, version) has at most one row. Rows may prove different SDK versions.
func validateMatrix(rows []Entry, currentSDK string) error {
	seen := map[string]bool{}
	for _, entry := range rows {
		key := string(entry.ConsumerID) + "@" + entry.ConsumerVersion
		if seen[key] {
			return fmt.Errorf("duplicate matrix row for %s", key)
		}
		seen[key] = true
		proven := entry.ProvenSDKVersions()
		for i, version := range proven {
			if !isSemver(version) {
				return fmt.Errorf("%s proves SDK %q, want semver", key, version)
			}
			if slices.Contains(proven[:i], version) {
				return fmt.Errorf("%s proves SDK %s twice", key, version)
			}
			if !rangeContains(entry, version) {
				return fmt.Errorf("%s proves SDK %s outside its declared range [%s, %s]", key, version, entry.SDKFloor, entry.SDKCeiling)
			}
			if !notNewer(version, currentSDK) {
				return fmt.Errorf("%s proves SDK %s, newer than current SDK %s", key, version, currentSDK)
			}
		}
	}
	return nil
}

func isSemver(version string) bool {
	return sdk.CompatibleWithSDK(sdk.Bundle{SDKFloor: version, SDKCeiling: version}, version)
}

// notNewer reports whether version <= current by semver precedence.
func notNewer(version, current string) bool {
	if !isSemver(version) || !isSemver(current) {
		return false
	}
	if sdk.CompatibleWithSDK(sdk.Bundle{SDKFloor: version, SDKCeiling: current}, version) {
		return true
	}
	return major(version) < major(current)
}

func major(version string) int {
	head, _, _ := strings.Cut(version, ".")
	n, err := strconv.Atoi(head)
	if err != nil {
		return -1
	}
	return n
}

// stagedRows models an SDK bump to 0.5.0 mid-rollout: adult has not migrated
// and stays proven on 0.4.7; music has migrated, widened its ceiling and passed
// conformance on both releases.
func stagedRows() []Entry {
	adult := Entry{ConsumerID: "adult", ConsumerVersion: "0.1.4", SDKVersion: "0.4.7", SDKFloor: "0.4.7", SDKCeiling: "0.4.7", ConformanceTest: "beamfall-plugin-adult/conformance_test.go"}
	music := Entry{ConsumerID: "music", ConsumerVersion: "0.2.0", SDKVersion: "0.4.7", SupportedSDKVersions: []string{"0.5.0"}, SDKFloor: "0.4.7", SDKCeiling: "0.5.0", ConformanceTest: "beamfall-plugin-music/conformance_test.go"}
	return []Entry{adult, music}
}

func TestStagedRolloutTwoConsumersOnDifferentSDKVersions(t *testing.T) {
	rows := stagedRows()
	if err := validateMatrix(rows, "0.5.0"); err != nil {
		t.Fatalf("mixed-SDK matrix rejected: %v", err)
	}
	adult, music := matrixBundle(rows[0]), matrixBundle(rows[1])
	if err := verifyAgainst(rows, adult, "0.4.7"); err != nil {
		t.Errorf("unmigrated adult on SDK 0.4.7: %v", err)
	}
	for _, version := range []string{"0.4.7", "0.5.0"} {
		if err := verifyAgainst(rows, music, version); err != nil {
			t.Errorf("migrated music on SDK %s: %v", version, err)
		}
	}
}

func TestStagedRolloutStillRejectsIncompatibleConsumers(t *testing.T) {
	rows := stagedRows()
	adult, music := matrixBundle(rows[0]), matrixBundle(rows[1])
	widened := adult
	widened.SDKCeiling = "0.5.0"
	lowered := music
	lowered.SDKFloor = "0.4.0"
	tests := []struct {
		name    string
		bundle  sdk.Bundle
		version string
		want    string
	}{
		{"unmigrated consumer on new SDK", adult, "0.5.0", "does not support"},
		{"ceiling widened without new evidence", widened, "0.5.0", "no producer compatibility evidence"},
		{"floor lowered beyond recorded artifact", lowered, "0.5.0", "exceeds producer evidence range"},
		{"next major", music, "1.0.0", "does not support"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := verifyAgainst(rows, test.bundle, test.version)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("verify error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestValidateMatrixRejectsUnprovableRows(t *testing.T) {
	tests := []struct {
		name string
		edit func([]Entry) []Entry
		want string
	}{
		{"proof newer than current SDK", func(rows []Entry) []Entry {
			rows[1].SupportedSDKVersions = []string{"0.5.0", "0.5.1"}
			rows[1].SDKCeiling = "0.5.1"
			return rows
		}, "newer than current SDK"},
		{"proof outside declared range", func(rows []Entry) []Entry {
			rows[0].SupportedSDKVersions = []string{"0.5.0"}
			return rows
		}, "outside its declared range"},
		{"duplicate consumer artifact", func(rows []Entry) []Entry {
			return append(rows, rows[0])
		}, "duplicate matrix row"},
		{"repeated proof", func(rows []Entry) []Entry {
			rows[1].SupportedSDKVersions = []string{"0.4.7"}
			return rows
		}, "twice"},
		{"malformed proof", func(rows []Entry) []Entry {
			rows[0].SDKVersion = "latest"
			return rows
		}, "want semver"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateMatrix(test.edit(stagedRows()), "0.5.0")
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("validateMatrix error = %v, want %q", err, test.want)
			}
		})
	}
	if !notNewer("0.9.0", "1.0.0") || notNewer("1.0.0", "0.9.0") {
		t.Error("notNewer must order across majors")
	}
}
