## MODIFIED Requirements

### Requirement: Signed legal metadata on every catalog entry

The catalog index verifier SHALL accept only schema version 3 documents, and schema version 2
documents whose entries carry no library type listings, in which every entry carries an SPDX licence
expression, at least one notice file reference with its SHA-256, the source repository, commit and
source-archive SHA-256, a build-provenance SHA-256 and a rights attestation, and SHALL reject any
document in which one of these is missing or malformed.

#### Scenario: Missing licence or notice

- **WHEN** an entry has no SPDX expression, an expression that does not parse, a non-canonical
  expression, `NONE` or `NOASSERTION`, or no notice reference
- **THEN** `ParseAndVerify` returns an error and no index

#### Scenario: Legacy document

- **WHEN** a schema version 1 document is verified
- **THEN** `ParseAndVerify` returns `ErrLegacySchema` and no index

#### Scenario: Version 2 document

- **WHEN** a schema version 2 document signed before listings existed is verified
- **THEN** `ParseAndVerify` accepts it unchanged

## ADDED Requirements

### Requirement: Signed library type listings

A schema version 3 entry SHALL be able to list the library types its release declares, each with
its id, display name, description, icon, group, optional family scope and setup kind, and no setup
fields, defaults or secrets. The registry signature SHALL cover the listings, and the verifier SHALL
refuse any listing that bundle validation would refuse for the same fields.

#### Scenario: Listing verified

- **WHEN** a v3 document lists a release's library types with known groups, icons and setup kinds
- **THEN** `ParseAndVerify` returns them as signed

#### Scenario: Bad or tampered listing

- **WHEN** a listing names an unknown group or setup kind, repeats an id, or is altered after signing
- **THEN** `ParseAndVerify` returns an error and no index

#### Scenario: Listing in a version 2 document

- **WHEN** a schema version 2 document carries a listing
- **THEN** `ParseAndVerify` returns an error and no index
