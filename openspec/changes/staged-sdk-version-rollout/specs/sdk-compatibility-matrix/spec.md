## ADDED Requirements

### Requirement: Matrix rows may prove different SDK versions

The compatibility matrix SHALL accept rows that prove different SDK releases at the same time.
Each proven version (`sdkVersion` and every `supportedSDKVersions` entry) SHALL be semver, lie
inside the row's declared `[sdkFloor, sdkCeiling]` and be no newer than `sdk.Version`. The matrix
SHALL hold at most one row per consumer ID and version.

#### Scenario: Staged SDK bump

- **WHEN** the current SDK is `0.5.0`, one consumer's row proves only `0.4.7` and another's proves
  `0.4.7` and `0.5.0`
- **THEN** the matrix is valid and each consumer verifies against each SDK version its row proves

#### Scenario: Proof of an unreleased SDK

- **WHEN** a row proves an SDK version newer than `sdk.Version`
- **THEN** the matrix is rejected

### Requirement: Verify checks containment, not equality

`Verify` SHALL accept a bundle only when its declared range admits the requested SDK version, a
row for its ID and version proves that SDK version, and the bundle's declared range is contained
in the row's recorded range.

#### Scenario: Unmigrated consumer on a newer SDK

- **WHEN** a bundle whose ceiling is `0.4.7` is verified against SDK `0.5.0`
- **THEN** `Verify` rejects it because its range does not support the SDK

#### Scenario: Range beyond the recorded artifact

- **WHEN** a bundle declares a floor below its row's recorded floor
- **THEN** `Verify` rejects it as exceeding the producer evidence range

### Requirement: SDK version consumers are enumerable

`script/sdk-version-consumers.sh` SHALL list the SDK's `Version` constant, every compatibility
matrix row, and in each sibling repository that requires the SDK module its go.mod pin, every read
of the root package's `Version` under any import alias and every bundle `SDKFloor` or
`SDKCeiling` literal.

#### Scenario: Aliased import

- **WHEN** a sibling imports the SDK as `pluginsdk` and reads `pluginsdk.Version`
- **THEN** the listing reports that line as a reference
