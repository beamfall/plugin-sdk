# package compatibility

`import "github.com/beamfall/plugin-sdk/compatibility"`

Package compatibility records producer-owned SDK compatibility evidence for the canonical first-party plugin set.

## func Verify

```go
func Verify(bundle sdk.Bundle, sdkVersion string) error
```

Verify rejects a bundle unless the producer matrix proves its identity and version against the requested SDK version, and the bundle's declared SDK range is contained in the range the recorded artifact declares. Rows on other SDK versions do not block it, so consumers migrate one at a time.

## type Entry

```go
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
```

Entry binds one exact plugin artifact and declared SDK range to the SDK versions against which its conformance test passed.

The matrix is evidence, not a lockstep pin: rows may prove different SDK releases at once, so an SDK bump rolls out one consumer at a time. A consumer that has not migrated keeps its row on the older SDK; once its conformance test passes against a newer SDK, that version is appended to SupportedSDKVersions (same artifact) or a new row records the new artifact.

### func Entries

```go
func Entries() []Entry
```

Entries returns a copy of the canonical compatibility matrix.

### func (Entry) ProvenSDKVersions

```go
func (e Entry) ProvenSDKVersions() []string
```

ProvenSDKVersions returns every SDK release the entry's conformance test passed against: SDKVersion first, then SupportedSDKVersions.

