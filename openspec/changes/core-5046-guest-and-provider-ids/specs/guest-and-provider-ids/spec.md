## ADDED Requirements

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
