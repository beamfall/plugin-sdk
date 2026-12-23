## ADDED Requirements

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
