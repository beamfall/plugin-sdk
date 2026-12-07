# Dynamic Addon Foundation Specification

## Requirements

### Requirement: Typed ConfigFieldSpec values match declared field types

Every `ConfigFieldSpec` `Options[].Value` and non-empty `Default` SHALL validate against the
field's declared `Type` (`flag`, finite `number`, `date`, `http`/`https` `url`, or `text`). When
`Options` is non-empty and `Default` is non-empty, `Default` SHALL equal one of `Options[].Value`.

### Requirement: Local-file scrapers reject network and document-mapping fields

Local-file scrapers (`exif`) SHALL reject all remote transport, child listing, pagination,
document map, field type/transform, signature, artwork URL template, and optional-auth fields in
addition to endpoints, URL templates, auth, candidate paths, field maps, and entity maps.

### Requirement: Implied, lockable, and sensitive field constraints fail closed

`LockableMediaFields` and `ImpliedMediaFields` SHALL reject candidate-ranking signals (`popularity`,
`sequence`, `index`). A `FieldSpec` marking `Sensitive: true` SHALL NOT be marked `Searchable: true`.

### Requirement: Catalog verification defaults to first-party and supports opt-in third-party slugs

`catalogindex.ParseAndVerify` SHALL admit all 11 first-party plugin IDs (`adult`, `audiobook`,
`enrichment`, `familyarchive`, `filmtv`, `karaoke`, `livetv`, `music`, `photos`, `podcasts`,
`requests`) and reject unknown IDs by default. `ParseAndVerifyWithOptions` with
`VerifyOptions{AllowThirdParty: true}` SHALL admit valid lowercase slug plugin IDs (`^[a-z0-9][a-z0-9-]*$`,
length <= 128) while preserving signature, policy, and legal attestation verification.
