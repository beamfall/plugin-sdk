## ADDED Requirements

### Requirement: Player Spec types match the core contract

The SDK SHALL publish `PlayerSpec` types whose JSON field names and closed vocabularies match the
vendored `contracts/player-spec/v1/schema.json` exactly, and SHALL record the core commit and file
digests the vendored files came from.

#### Scenario: Vocabulary drift

- **WHEN** a vocabulary, bound or object field in the SDK differs from the vendored schema
- **THEN** the SDK contract tests fail

### Requirement: Bundles may declare Player Specs

`Bundle.PlayerSpecs` SHALL hold the plugin's Player Specs. `ValidateBundle` SHALL reject a bundle
with any error-severity Player Spec diagnostic, returning a `*PlayerSpecError` that wraps
`ErrInvalidPlayerSpec` and names each diagnostic's code, JSON path and spec id. A spec declaring a
newer `schemaVersion` SHALL be skipped with a warning, not rejected.

#### Scenario: Negative vector rejected

- **WHEN** a bundle declares a spec that a resolution vector marks invalid
- **THEN** `ValidateBundle` returns a `*PlayerSpecError` carrying the vector's diagnostic code and path

#### Scenario: No Player Specs

- **WHEN** a bundle declares no Player Specs
- **THEN** it validates and serializes exactly as it did before this change

### Requirement: Conformance covers Player Spec rejection

`sdktest.RunBundleConformance` SHALL require that each case in the Player Spec negative corpus is
rejected with its named diagnostic code, whether or not the bundle declares Player Specs.

#### Scenario: Validator accepts an invalid spec

- **WHEN** validation accepts a corpus case
- **THEN** the conformance run fails naming the case
