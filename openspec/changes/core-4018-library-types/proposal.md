# Plugin-declared library types

Ticket: CORE-4018 (`queue:core:main`), the plugin-sdk slice of ADR-0248.

## Why

Hosts hard-code which plugins make a Library and assume every Library is a set of server folders.
Podcasts follow feeds and Live TV connects to a provider, so neither fits a folder picker, and the
web Console carries per-plugin copy and icons. ADR-0248 moves both to plugin data: a plugin declares
the kinds of Library it offers and what the owner enters, and hosts render that generically.

## What Changes

- Add `Bundle.LibraryTypes []LibraryTypeSpec`: id, display name, a one-line description (at most
  120 characters per locale), an icon from `LibraryIcons()`, a group (`local` or `remote`), an
  optional family scope from `FamilyScopes`, and a `LibrarySetupSpec`.
- `LibrarySetupSpec` names a setup kind (`folder`, `feed`, `provider`), folder bounds (`{0,0}` means
  no folder field), optional folder copy, and ordered fields of eight types: `text`, `url`,
  `url-list`, `text-list`, `select`, `toggle`, `secret`, `header-list`. `secret` and `header-list`
  values are always secret; `text`, `url` and `url-list` may be marked secret.
- `ValidateBundle` checks the declarations fail-closed.
- `EffectiveLibraryTypes` synthesises one folder type for a plugin that declares none, so hosts
  treat every plugin the same way.
- `ValidateLibrarySetupInput` checks an owner's input against a setup and returns field-keyed
  refusals that never quote a value. `LibrarySetupInput` redacts itself under `fmt` and `slog`.
- Optional hooks discovered by type assertion: `LibrarySetupValidator` (semantic checks before
  anything is stored) and `LibrarySetupApplier` (runs once the Library exists, with non-secret input
  only, and reports partial refusals).

## Non-goals

- Core's GraphQL, storage of secret values and store filtering (CORE-4019).
- Per-plugin declarations (CORE-4020 to CORE-4027) and the web renderer (CORE-4028).
- Display fields in the signed catalog index: core lists types from compiled bundles.
