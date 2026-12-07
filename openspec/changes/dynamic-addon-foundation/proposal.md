# Harden SDK bundle validation, unify semver, and parameterize catalog verification

Status: in-progress.

## Why

Beamfall is moving to a modular core-plus-addons architecture where declarative bundles, WASM hooks,
and signed external integration packages install cleanly from official or self-hosted catalogs. That
transition depends on three foundational fixes in `plugin-sdk`:

1. **Bundle validation gaps** allow invalid local-file scrapers, mis-typed `ConfigFieldSpec`
   defaults or option values, candidate signals marked lockable, and blank/malformed auth references
   or duplicate importer/playback declarations to pass `ValidateBundle`.
2. **Duplicated SemVer parser/comparator** logic in `updateplan` should delegate to
   `internal/semver` so version precedence and validation rules never drift across packages.
3. **Catalog verification** currently hardcodes a partial 7-ID subset of first-party plugins and
   provides no opt-in option for operator-configured registries that explicitly allow third-party
   addons while preserving default first-party-only admission for `ParseAndVerify`.

## What Changes

- Expand `ValidateBundle` in `bundle_validate.go` to fail closed on:
  - extra remote/mapping fields on local-file scrapers (`exif`),
  - invalid `ConfigFieldSpec` `Default` / `Options[].Value` against `FieldTypes()`, and
    `Default` values absent from non-empty `Options`,
  - malformed `ActionSpec.Icon` slugs, invalid `AuthRef`/`CredentialRef` paths,
    `OptionalAuth` without `AuthRef`, duplicate `ImporterSpec.Categories`, duplicate
    `SectionSpec.PlaybackAffordances`, `Sensitive && Searchable` fields, and `CandidateSignal`
    keys in `LockableMediaFields` / `ImpliedMediaFields`.
- Replace `updateplan`'s private SemVer parser/comparator with `internal/semver`.
- Expand `catalogindex`'s `firstPartyPluginIDs` to all 11 first-party Beamfall plugins and add
  `VerifyOptions` + `ParseAndVerifyWithOptions` (leaving `ParseAndVerify` strictly backward
  compatible).

## Non-goals

- Breaking JSON wire compatibility for `ExtensionPointSpec` / `ExtensionBindingSpec` or bumping
  `compatibility/matrix.json` ahead of downstream plugin updates.
- Weakening `ActionSpec.RequiredPermissions` duplicate preservation (`COMPATIBILITY.md`).
- Admitting unsigned or un-attested catalog documents.

## Acceptance evidence

- Unit tests cover every closed validation gap, SemVer equivalence in `updateplan`, all 11
  first-party IDs in `catalogindex`, and third-party catalog admission via `VerifyOptions`.
- `gofmt -l .`, `go vet ./...`, and `go test -race ./...` pass.

## Rollback

Revert the commits on `feat/dynamic-addon-system` in `plugin-sdk`.
