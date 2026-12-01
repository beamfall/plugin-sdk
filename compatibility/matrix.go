// Package compatibility records producer-owned SDK compatibility evidence for
// the canonical first-party plugin set.
package compatibility

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"

	sdk "github.com/beamfall/plugin-sdk"
)

// Entry binds one exact plugin artifact and declared SDK range to the SDK
// versions against which its conformance test passed.
//
// The matrix is evidence, not a lockstep pin: rows may prove different SDK
// releases at once, so an SDK bump rolls out one consumer at a time. A
// consumer that has not migrated keeps its row on the older SDK; once its
// conformance test passes against a newer SDK, that version is appended to
// SupportedSDKVersions (same artifact) or a new row records the new artifact.
type Entry struct {
	ConsumerID       sdk.ID `json:"consumerID"`
	ConsumerVersion  string `json:"consumerVersion"`
	ConsumerRevision string `json:"consumerRevision"`
	ConsumerDigest   string `json:"consumerDigest"`
	SDKVersion       string `json:"sdkVersion"`
	// SupportedSDKVersions lists further SDK releases the same artifact's
	// conformance test passed against, beyond SDKVersion.
	SupportedSDKVersions []string `json:"supportedSDKVersions,omitempty"`
	SDKFloor             string   `json:"sdkFloor"`
	SDKCeiling           string   `json:"sdkCeiling"`
	ConformanceTest      string   `json:"conformanceTest"`
}

//go:embed matrix.json
var matrixJSON []byte

var entries = mustLoadEntries()

func mustLoadEntries() []Entry {
	var loaded []Entry
	if err := json.Unmarshal(matrixJSON, &loaded); err != nil {
		panic(fmt.Sprintf("compatibility matrix: %v", err))
	}
	return loaded
}

// Entries returns a copy of the canonical compatibility matrix.
func Entries() []Entry { return slices.Clone(entries) }

// ProvenSDKVersions returns every SDK release the entry's conformance test
// passed against: SDKVersion first, then SupportedSDKVersions.
func (e Entry) ProvenSDKVersions() []string {
	return append([]string{e.SDKVersion}, e.SupportedSDKVersions...)
}

// Verify rejects a bundle unless the producer matrix proves its identity and
// version against the requested SDK version, and the bundle's declared SDK
// range is contained in the range the recorded artifact declares. Rows on
// other SDK versions do not block it, so consumers migrate one at a time.
func Verify(bundle sdk.Bundle, sdkVersion string) error {
	return verifyAgainst(entries, bundle, sdkVersion)
}

func verifyAgainst(rows []Entry, bundle sdk.Bundle, sdkVersion string) error {
	if !sdk.CompatibleWithSDK(bundle, sdkVersion) {
		return fmt.Errorf("plugin %s: SDK range [%s, %s] does not support SDK %s", bundle.ID, bundle.SDKFloor, bundle.SDKCeiling, sdkVersion)
	}
	for _, entry := range rows {
		if entry.ConsumerID != bundle.ID || entry.ConsumerVersion != bundle.Version {
			continue
		}
		if !slices.Contains(entry.ProvenSDKVersions(), sdkVersion) {
			continue
		}
		if !rangeContains(entry, bundle.SDKFloor) || !rangeContains(entry, bundle.SDKCeiling) {
			return fmt.Errorf("plugin %s version %s: declared SDK range [%s, %s] exceeds producer evidence range [%s, %s]", bundle.ID, bundle.Version, bundle.SDKFloor, bundle.SDKCeiling, entry.SDKFloor, entry.SDKCeiling)
		}
		if entry.ConformanceTest == "" {
			return fmt.Errorf("plugin %s version %s: compatibility evidence has no conformance test", bundle.ID, bundle.Version)
		}
		return nil
	}
	return fmt.Errorf("plugin %s version %s: no producer compatibility evidence for SDK %s", bundle.ID, bundle.Version, sdkVersion)
}

// rangeContains reports whether version lies in the entry's recorded range.
func rangeContains(entry Entry, version string) bool {
	return sdk.CompatibleWithSDK(sdk.Bundle{ID: entry.ConsumerID, SDKFloor: entry.SDKFloor, SDKCeiling: entry.SDKCeiling}, version)
}
