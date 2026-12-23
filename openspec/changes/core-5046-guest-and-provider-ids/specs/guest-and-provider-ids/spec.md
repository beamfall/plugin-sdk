## ADDED Requirements

### Requirement: Conditional root paths

The SDK SHALL allow a leading `$[key=value].path` to test an object before
resolving the remaining path. `$[?key=value]` SHALL remain an array filter.

#### Scenario: Conditional front cover

- **WHEN** `$[cover-art-archive.front=true].id` is evaluated
- **THEN** the trace resolves the root ID only if the condition matches

### Requirement: Aggregate plays

The SDK SHALL carry an optional `PlayCount` on scrobble records.

#### Scenario: Legacy single play

- **WHEN** a present scrobble record has zero PlayCount
- **THEN** serialization omits the count and the record represents one play

#### Scenario: Aggregate play history

- **WHEN** PlayCount is positive
- **THEN** it represents the exact number of plays and PlayedAt is the latest known play

### Requirement: Flat child-list pagination

The SDK SHALL allow `{offset}` in flat child list templates only when paired
with a `pageSize` of 1 through 100. `MaxItems` SHALL bound the total across pages.

#### Scenario: Optional pagination

- **WHEN** a listing omits `pageSize` and `{offset}`
- **THEN** validation and JSON output remain unchanged

#### Scenario: Grouped pagination

- **WHEN** a grouped listing requests pagination
- **THEN** validation rejects the listing

### Requirement: Source-compatible guest patch

The SDK SHALL retain the existing `wasmguest` Go API and runtime version
0.7.1. The canonical guest package and the existing package SHALL use
the same ABI v1 dispatch and host transport.

#### Scenario: Legacy guest with a byte body

- **WHEN** a guest calls `wasmguest.HTTPRequestCall` with a non-UTF-8 body
- **THEN** the host receives `bodyBase64` and the caller receives decoded bytes

### Requirement: ABI v1 guest envelopes

The SDK SHALL preserve ABI v1 dispatch operations and use Core's JSON fields
for guest payloads and host call results.

#### Scenario: Batch scan fallback

- **WHEN** a batch is handled by single-item handlers
- **THEN** parsing returns ordered `results` and scoring returns numeric `scores`

#### Scenario: Missing state

- **WHEN** the state host call reports `found: false`
- **THEN** the guest observes a missing entry

### Requirement: Book provider keys

Parse hints and scraper lookup templates SHALL accept the exact lowercase
provider keys `isbn` and `asin` alongside the existing vocabulary.

#### Scenario: Case-sensitive provider names

- **WHEN** a plugin uses `isbn` and `asin` as provider names
- **THEN** both pass key validation while `ISBN` and `ASIN` fail
