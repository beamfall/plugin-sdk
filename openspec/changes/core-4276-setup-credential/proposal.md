# Setup credentials: API keys declared on Library setup fields

Ticket CORE-4276 (`queue:core:main`), T1 of CORE-4274. SDK scope; the host side (CORE-4277,
wire 3.37.0) lands in `beamfall` after this change is tagged and pinned.

## Why

Scraper keys can be set only in Console → API credentials, never while adding a Library, and a
per-Library secret field cannot say where to get a key, what is lost without one, or that one
stored value is shared by every Library of the type and by the plugin's scrapers.

## What changes

- `LibrarySetupField.Credential` (`*SetupCredential`): `Ref`, `Scope` (`server` | `library`,
  empty = library), `SignupURL`, `SignupLabel`, `Degraded`. Only on a `secret` field with
  `Secret` set. A server `Ref` names the host's existing server credential store entry and may
  equal the same plugin's scraper `AuthRef`, `ClientAuth.AuthRef`, login secret ref, importer
  `CredentialRef` or scrobble ref.
- Bundle validation refuses a bad declaration with a `*SetupCredentialError` whose `Code` is
  `credential-scope`, `credential-ref`, `credential-signup` or `credential-degraded`.
- `CredentialHelp.SignupURL`: the same sign-up link on scraper credential help (absolute https).
- `LibrarySetupValidator` documents that a configured server field it receives blank carries the
  stored value. No new interface.
- Shared vectors: `contracts/library-setup-credential/v1/vectors.json`.

## Delivery

Additive and source-compatible: the new fields serialize with `omitempty`, so bundles without them
validate and serialize unchanged.
