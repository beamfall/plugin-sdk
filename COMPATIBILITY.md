# Compatibility

`github.com/beamfall/plugin-sdk` is pre-1.0. The `v0.5.1` release repairs the
embedded release identity after immutable `v0.5.0` shipped the live-source
provider seam while still reporting
`const Version = "0.4.7"`. The `v0.5.0` tag is historical evidence and must
never be moved or recreated.

The `v0.4.7` line added `EntityKind.PluralDisplayName` (CORE-2820) on top of
the `v0.4.6` `Bundle.Interop`, the `v0.4.5`
container map artwork slots, display title and sibling relations, the `v0.4.4`
entity map relation attributes, element filters and sort offsets, the `v0.4.3`
`Bundle.MediaSubtitle`, the `v0.4.1` per-item lookups and container entity maps
and the `v0.4.0` catalog index schema v2 break, all described below. The
previous line, `v0.3.x`, lives on the `release/v0.3` branch (last release
`v0.3.7`). The compatibility matrix records the first-party plugins re-released
against `v0.4.7` (CORE-2820); coordinated consumers of the live-source seam pin
the immutable `v0.5.0` artifact.

`const Version` in `bundle.go` is the source of truth for the SDK artifact's
runtime compatibility identity. For minor releases and matrix-bumping patch
releases (such as `v0.5.1` and `v0.7.1`), released source MUST match the release
tag it ships under, and a release tag is never moved or recreated; each such
release sets `Version` to the next unused semver before it is tagged.

**Additive module patches (`v0.7.2`–`v0.7.14`):** Because `compatibility/matrix.json`
and `sdktest.RunBundleConformance` evaluate every plugin's `SDKFloor`/`SDKCeiling`
against `bundle.go` `const Version`, bumping `const Version` on strictly additive
patches would force every first-party plugin to raise its `SDKCeiling` and
re-record its matrix row even when its bundle behavior is unchanged. Releases
`v0.7.2` through `v0.7.14` therefore ship as tagged Go module patches while
intentionally leaving `const Version = "0.7.1"` frozen. Consumers adopt those
additive APIs by pinning the module tag in `go.mod`, while `Bundle` compatibility
checks continue to evaluate against `0.7.1`.

## Versioning policy

- Patch releases (`v0.1.x`) must be source-compatible for existing exported
  APIs and conformance helpers.
- Minor releases (`v0.x.0`) may break exported APIs while the SDK is pre-1.0,
  but the breaking change must land with coordinated first-party plugin updates.
- Every first-party plugin must require a tagged SDK version in `go.mod`.
  Committed plugin modules must not use `replace github.com/beamfall/plugin-sdk`
  to stand in for versioning.
- Local development may use an uncommitted `go.work` or temporary `replace` to
  test SDK and plugin changes together.
- The SDK keeps the Core/plugin boundary generic: no plugin domain vocabulary,
  Core store types, rendering code, entitlement/account code, or plugin-specific
  schema enters the SDK.
- Context-aware filename parsing is additive: `FilenameParser` and `ParseProbe`
  remain unchanged, while parsers that need scan-owned directory evidence may
  additionally implement `ContextFilenameParser`. `ParseContext` exposes only
  a bounded directory media-file count class (`single` or saturated `multiple`),
  never sibling names or exact unbounded counts. Its zero value is absent/
  unknown; unknown or future values must preserve the legacy `Parse` result.
- Any change that adds exported contract surface, such as that optional seam,
  ships in a coordinated release. Minor releases and matrix-bumping patch
  releases set `bundle.go` `Version` to match the next unused release tag
  exactly before publication. Strictly additive module patches on the current
  `major.minor` line (such as `v0.7.2`–`v0.7.14`) may leave `bundle.go`
  `const Version` frozen on the line's base version provided their `## vX.Y.Z`
  section in `CHANGELOG.md` includes the `"Module patch"` marker that
  `releaseTagMatches` requires. Core
  and first-party plugins may adopt a release only by pinning that module
  version and passing their conformance gates; floating HEAD and committed
  local `replace` pins do not count as release adoption.
- `CompatibleWithSDK` compares versions per SemVer §11 precedence: a pre-release
  (e.g. `0.1.6-rc1`) sorts **below** its release triple (`0.1.6`), so an rc does
  not satisfy a floor set to that release; build metadata (`+…`) is ignored.

## v0.7.14: ABI v1 guest support and scraper pagination

Pin the module at `v0.7.14` and keep runtime compatibility checks at `0.7.1`.
Existing guests can rebuild with the same `wasmguest` handlers. Its `Run`,
`Dispatch` and host helpers adapt the original Go types to ABI v1. For
direct JSON encoding or access to all fields, import
`github.com/beamfall/plugin-sdk/wasmguest/abiv1`. The [guest reference](docs/reference/wasmguest.md)
lists its aliases and the underlying wire types. When opting into that API:

- Return `Results` for batch parsing and `Scores` (`[]float64`) for batch scoring.
- Use single-value HTTP `Headers`, text `Body` or encoded `BodyBase64`.
  External ID lookups send `Queries`. Pass the interface and input to
  `InvokeExtension`; it returns the nested output or an error.
- Use `SubtitleSearchResult.Rating` and download `Content` or `ContentBase64`.
  Replace `ScheduledTaskRequest` and `ScheduledTaskResponse` with
  `RunScheduledTaskRequest` and `RunScheduledTaskResponse`. Read event details
  from `EventRequest.Event` and `Payload`.
- Use `MetadataCandidate.Score`, `ImageURL` and typed metadata fetch fields
  (`[]CatalogMetadataField`) in place of confidence, artwork lists and field maps.

Parsers can now supply `isbn` and `asin` in `ParsedMedia.ProviderIDs`.
Scrapers can use those same lowercase keys in `LookupByIDTemplate`.

The adapter accepts one value per HTTP header and returns an error for
repeated values. Extension `Operation` maps to `interface`. Legacy callbacks
see `playback.watched` as `media.watched`. The adapter sends one poster (or
`primary` or unslotted) artwork URL, and metadata fields of type `string`,
`bool`, `int`, `float64` or `time.Time`; `url` values travel as text. Metadata
search requests never carry `Sequence`, `Index` or `Locale`, fetch requests
never carry `MediaClass`, and returned candidates drop `MediaClass` and
`ExternalIDs`. Repeated response headers arrive joined as one value. Subtitle
results drop `Format`, and downloads drop `ContentType` and
`Language`. ABI v1 has no slots for legacy task
`Outputs`, subtitle uploader or secondary artwork. New wire-only fields
such as candidate origin countries require the canonical API.

`ChildListing.PageSize` and `ScrobbleRecord.PlayCount` are optional fields.
Use keyed Go literals for SDK structs. Only enable pagination, root-object
predicates or aggregate play imports with a Core that supports them. Older
importers can omit `PlayCount` and each present record still counts once.

## v0.7.13: declarative file management and naming templates

The `v0.7.13` patch (a module patch that leaves `const Version` at `0.7.1`,
as `v0.7.8`–`v0.7.12` did) adds `Bundle.FileManagement` (`FileManagementSpec`,
`NamingPresetSpec`, `CompanionSidecarSpec`, `TagWritebackSpec`,
`TagFieldMappingSpec`, `DiskHygieneSpec`), the `filetemplate` AST parser,
renderer, and cross-platform SMB/Windows/NFC sanitizer package,
`ValidateBundle` checks for all closed vocabularies and template/field-mapping
token bindings, and `sdktest.RunFileManagementConformance`. It is additive: a
bundle that leaves `FileManagement` nil serializes and validates unchanged, so
no plugin ceiling moves.

## v0.7.10: scraper notice, file-keyed favourites, candidate origin and seasons

The `v0.7.10` patch (CORE-4053, CORE-2895, CORE-1447, CORE-1314) is a module
patch that leaves `const Version` at `0.7.1`. It adds `Attribution.Notice` and
`MaxAttributionNoticeBytes`, `ForeignItem.Favorite`, `Candidate.OriginCountries`
and `Candidate.SeasonCount`, and makes `sdktest` traces render every login
secret key as `<secret>`. Every addition is optional with a zero value that
behaves as under `v0.7.9`, so bundles serialize and validate as before and no
plugin ceiling moves.

## v0.7.9: signed library type listings in the catalog index

The `v0.7.9` patch (CORE-4273) is a module patch that leaves `const Version`
at `0.7.1`. It adds `catalogindex.Entry.LibraryTypes`, `LibraryTypeEntry`,
`LibraryTypesFromBundle` and `ValidateLibraryTypeListings`, and moves
`catalogindex.SchemaVersion` to 3 while `ParseAndVerify` still accepts schema
version 2. Bundles serialize and validate exactly as under `v0.7.8`, so no
plugin ceiling moves. Verifiers from `v0.7.8` and earlier reject a schema 3
document, so a catalog producer keeps signing schema 2 until every consumer it
serves pins `v0.7.9`; core pins `v0.7.9` first.

## v0.7.8: entity enrichment, client auth and setup credentials

The `v0.7.8` patch (CORE-3243, CORE-4191, CORE-4265, CORE-4276) is a module
patch that leaves `const Version` at `0.7.1`. It adds `ScraperSpec.EntityEnrichment`
and `ArtworkPrecedence`, `ScraperSpec.ClientAuth`, `LibrarySetupField.Credential`
with `CredentialHelp.SignupURL`, `Bundle.HomeRows` and the `subscription-new`
Source kind. A bundle that uses none of them serializes and validates exactly
as under `v0.7.7`, so no plugin ceiling moves; core pins `v0.7.8` first, then
a plugin that adopts any of them pins `v0.7.8`.

## v0.7.7: release-aware child apply

The `v0.7.7` patch (CORE-3814) is a module patch that leaves `const Version`
at `0.7.1`. It adds `ChildListing.GroupsPath`, `GroupSequence` and `Detail`,
`MaxChildDetails` and `EntityMap.KindRelations`, lets lookup templates and
Media map predicates name `{parent}`, and accepts `"$"` as a non-container
`EntityMap.Path`. A bundle that uses none of them serializes and validates
exactly as under `v0.7.6`, so no plugin ceiling moves; a plugin that adopts
them pins `v0.7.7`, after core pins it.

## v0.7.6: plugin-named Media sorts

The `v0.7.6` patch (CORE-3812) is a module patch that leaves `const Version`
at `0.7.1`, as `v0.7.4` did. It adds `Bundle.MediaSorts`, `MediaSortSpec` and
`MaxMediaSortFields`. A bundle that declares no media sorts serializes and
validates exactly as under `v0.7.5`, so no plugin ceiling moves; a plugin that
adopts the field pins `v0.7.6`, after core pins it.

## v0.7.4: plugin-declared library types

The `v0.7.4` patch (CORE-4018, ADR-0248) is a module patch that leaves `const
Version` at `0.7.1`, as `v0.7.3` did. It adds `Bundle.LibraryTypes`, the
`LibrarySetupSpec` vocabulary, `EffectiveLibraryTypes`,
`ValidateLibrarySetupInput` and the optional `LibrarySetupValidator` and
`LibrarySetupApplier` hooks. A bundle that declares no library types
serializes and validates exactly as under `v0.7.3`, so no plugin ceiling moves;
a plugin that adopts the field pins `v0.7.4` and its row is re-recorded at the
release tag that pins it, as after `v0.7.3`.

## v0.7.0: plugin-declared Player Spec

The `v0.7.0` minor release (`const Version = "0.7.0"`, CORE-3869, ADR-0246)
adds `Bundle.PlayerSpecs` and the `PlayerSpec` contract. It is additive: a
bundle that declares no Player Specs serializes and validates exactly as under
`v0.6.0`, and no existing exported API changes. `v0.6.1` was tagged while
`bundle.go` still reported `0.6.0`; that tag is never moved, and `v0.7.0` is
the next unused identity.

- The types and closed vocabularies match core's
  `contracts/player-spec/v1/schema.json`, vendored with `presets.json` and
  `vectors-resolution.json` from core commit `76c9c3dc1`
  (`contracts/player-spec/v1/PROVENANCE.md`). A schema change in core is a
  new vendored copy and a new SDK release, never a silent drift.
- `ValidateBundle` reports invalid specs as `*PlayerSpecError` diagnostics with
  the same codes and paths core reports; a spec with a newer `schemaVersion`
  is skipped with a warning so older SDKs stay forward-compatible.
- `RunBundleConformance` adds the Player Spec negative corpus. A plugin whose
  bundle declares no Player Specs passes it unchanged.

`v0.7.0` itself carries no matrix rows for `0.7.0`, so no first-party plugin
can pass `RunBundleConformance` against it. `v0.7.1` carries those rows.

## v0.7.1: Player Spec compatibility rows

The `v0.7.1` patch (`const Version = "0.7.1"`, CORE-3894) changes no exported
API. It records the seven first-party plugins that declare Player Specs
(archive, audiobook, filmtv, karaoke, livetv, music, podcasts) at
`sdkVersion` `0.7.1` with the exact declared range `[0.7.1, 0.7.1]`: a
floor of `0.7.0` would claim an SDK that has no rows for it. adult, photos
and requests kept their `0.6.0` rows until `v0.7.2` (CORE-3903), a module
patch that leaves `const Version` at `0.7.1` and records them at `0.7.1` with
the same two-commit procedure below; they pin `v0.7.2`.

The `v0.7.3` patch (CORE-3904) is also a module patch that leaves `const Version`
at `0.7.1`. It adds two Player Spec vocabulary values and needs no matrix change
for the other nine plugins; podcasts adopts `skip-interval-scrubber` and pins `v0.7.3`.

Conformance verifies a bundle against the running SDK's `const Version`, so a
row must name the SDK that carries it, and the plugin must declare a ceiling
that admits it. A row also binds the plugin's exact revision and `git archive`
digest, and a plugin's `go.sum` must name the SDK's module hash, so the row
cannot point at the commit that pins `v0.7.1`. Each plugin therefore lands two
commits before `go.mod` moves: the first raises `SDKCeiling` to `0.7.1`, the
second raises `SDKFloor` to `0.7.1` and is the revision the row records. `go.mod` moves to `v0.7.1` once the tag exists, and `main`
then re-records each row at that pinned commit, as after earlier releases.
`TestCanonicalMatrixMatchesRecordedConsumerHistory` accepts a recorded
revision that the plugin's `main` has moved past, and the
bundle identity and declared range are the same at both commits.

## v0.6.0: dynamic addon foundation and runtime contracts

The `v0.6.0` minor release (`const Version = "0.6.0"`) adds the additive
contracts for modular Core-plus-addons support while keeping existing Bundle JSON
serialization compatible:
- Hardened `ValidateBundle` checks for local-file scrapers, `ConfigFieldSpec`
  default/option typing, `ActionSpec.Icon`, `AuthRef`/`CredentialRef`, and
  candidate-signal lock/implied invariants.
- Unified SemVer handling in `updateplan` via `internal/semver` and
  `catalogindex.VerifyOptions` / `ParseAndVerifyWithOptions` for explicit
  operator-admitted third-party catalogs.
- Rich scoped `ConfigFieldSpec` metadata (`ConfigScopes()`, `ConfigCondition`,
  `ValidateConfigFieldValue`), additive `SectionSpec` hints (`Subtitle`,
  `CardStyle`, `Limit`, `HideWhenEmpty`), declarative `Bundle.Surfaces`
  (`SurfaceSpec`), and composable `ExtensionPoints` / `Extends` declarations.

## v0.5.1: opaque provider fetch client

An additive, source-compatible interface for CORE-249. `ProviderFetchClient`
lets a plugin select a host-declared purpose with bounded non-secret
parameters while Core retains the capability bearer, provider origin, request
shape, credentials, secret references, transport policy and receipt. Reviewed
consumers pin immutable `v0.5.1` exactly; no consumer may use a floating module
revision or move or recreate `v0.5.0`.

## v0.5.1: `square` artwork slot

An additive, source-compatible change (CORE-0468). `ArtworkSlots()` gains `square`, a 1:1 slot
for album and podcast cover art. ADR-0003 clients skip slots they do not know, so bundles that
map `square` stay valid for older clients. It ships in `v0.5.1`; adopting plugins pin that
version.

## v0.5.1: offline plugin update planning

An additive package (CORE-202). `updateplan` resolves already-authenticated,
digest-bound release metadata into a deterministic dependency-before-dependent
plan for an exact Core, SDK and platform target. It also validates typed child
extension bindings against the parent's interface, permission and resource
ceilings. The package performs no network, signature, filesystem, staging or
activation work and does not change existing Bundle or catalogindex behavior.
It ships in `v0.5.1`; host activation remains a separate coordinated change.

## v0.5.1: asynchronous producer contracts

An additive, source-compatible change (CORE-199). `ActionSpec.Producer`
describes bounded staged-file inputs, provider resources and generated outputs;
the runtime types carry opaque capabilities, resumable checkpoints, causation,
digests and provenance. `publish-artifact` joins the closed permission
vocabulary as high risk. Bundles that leave `Producer` nil validate unchanged.
The contract ships in `v0.5.1`. Bundles that use it require a coordinated Core
release implementing the staging and server-retained publication support;
older hosts reject the unknown permission and descriptor rather than granting
a broader fallback. Duplicate entries in the existing
`ActionSpec.RequiredPermissions` slice remain accepted for source and
validation compatibility; permission checks treat them idempotently.

## v0.4.7: EntityKind.PluralDisplayName

An additive, source-compatible patch (CORE-2820). `EntityKind.PluralDisplayName`
is an optional locale map holding the plural of a kind's `DisplayName`, for
headings over several entities of the kind ("Albums" rather than "Album"). It
follows the same locale rules as `DisplayName` and requires one. Clients fall
back to `DisplayName`, then the kind name, when it is absent. `v0.4.7`
re-records all ten first-party plugins at `[0.4.7, 0.4.7]`.

## v0.4.6: Bundle.Interop

An additive, source-compatible patch (CORE-2810). `Bundle.Interop` lets a plugin
declare how its catalog presents to external automation tools through Core's
read-only compatibility surfaces:
- values of one declared text Media field, and container Entity kinds, map to
  item types;
- declared family scopes map to collection tokens.

Tokens are opaque plugin data of 1-32 ASCII letters, and the SDK holds no
vocabulary of them. A bundle without `Interop` validates unchanged. `v0.4.6`
re-records all ten first-party plugins at `[0.4.6, 0.4.6]`.

## v0.4.5: container map artwork, title and relations

An additive, source-compatible patch (CORE-2514, CORE-2513). A `Container`
`EntityMap` gains `ArtworkMap` (artwork slots such as `backdrop` and `logo`,
composed like the scraper's Media `ArtworkMap`), `TitlePath` (the matched
container's display title, so a show takes the provider's title over its folder
name) and `ContainerRelations` (container relation → a sibling map's
`Relation`, linking the container to the Entities those maps hydrate, such as
its genres and cast). The three fields are rejected on non-container maps.
`sdktest` scraper traces grade containers through `Want.Containers`, reading
sibling maps' referenced documents from `TraceInput.EntityDocs`. `v0.4.5`
re-records all eight first-party plugins at `[0.4.5, 0.4.5]`.

## v0.4.4: entity map relation attributes

An additive, source-compatible patch (CORE-2503, CORE-2432). `EntityMap` gains
`RelationAttributeMap` (relation attributes such as a credit's `character`,
`job`, `department` and `billing`, read from the mapped element),
`ElementFilter` (hydrate only matching array elements) and `OrdinalOffset`
(lay out rows of maps sharing a relation one after another); `OrdinalField`
may name a relation attribute, and elements past `MaxLookups` still hydrate
from the element itself. `v0.4.4` re-records all eight first-party plugins at
`[0.4.4, 0.4.4]`.

## v0.4.3: Bundle.MediaSubtitle

An additive, source-compatible patch (CORE-1226). `Bundle` gains
`MediaSubtitle`, a plugin-declared subtitle template that hosts render per
Media item. `v0.4.3` re-records all eight first-party plugins at
`[0.4.3, 0.4.3]`.

## v0.4.2: exact SDK range for every first-party plugin

No API change. `v0.4.1` recorded seven plugins at range `[0.4.0, 0.4.1]`, but a
plugin's conformance at its declared floor resolves that floor's matrix, and
the `v0.4.0` matrix has no evidence for a `[0.4.0, 0.4.1]` range, so the
workspace contract check (which runs conformance at the floor and at the pin)
could not pass. `v0.4.2` re-records all eight first-party plugins at
`[0.4.2, 0.4.2]`. Keep a plugin's floor equal to its ceiling unless the floor
release's own matrix records that exact range.

## v0.4.1: per-item lookups and container entity maps

An additive, source-compatible patch (CORE-2335). `ScraperSpec` gains
`ItemLookupTemplate`, `ItemFieldMap` and `ItemArtworkMap` for a second lookup
per matched item, with the `{sequence}` and `{index}` placeholders, and
`EntityMap` gains `Container` so a scraper can hydrate the container Entities
that hold an item (a show and its season). `CompatibleWithSDK` compares the
exact SDK version against each bundle's ceiling, so the first-party plugins are
re-released with ceiling `0.4.1`; filmtv uses the new fields and also raises its
floor to `0.4.1`.

## v0.4.0: catalog index schema v2

`catalogindex` moves from schema version 1 to version 2 (CORE-0523). This is an
API and wire break, so it ships as a minor release.

- Every `Entry` carries a signed `Legal` record: a canonical SPDX licence
  expression, notice files with SHA-256 digests, the source repository, source
  commit and source-archive digest, an optional source offer, a
  build-provenance digest, and a rights attestation signed by a reviewer named
  in the policy keyring.
- `SignedIndex` embeds the operator's signed licence `Policy` (allowed SPDX
  expressions and their source-offer rules, the reviewer keyring, the maximum
  attestation age), and `Index.PolicySHA256` binds the index to it.
  `ParseAndVerify` checks the registry signature, the policy signature and
  binding, and every entry's legal metadata, failing closed on any gap.
- `ParseAndVerify` rejects a version 1 document with `ErrLegacySchema`.
  `MigrateV1` verifies a v1 document's signature and turns its entries into v2
  entries given one legal record per plugin; the operator then attests each
  entry (`SignRightsAttestation`) and signs a new v2 index at a higher sequence
  (`SignIndex`).
- New exported surface: `Legal`, `Notice`, `RightsAttestation`, `Policy`,
  `PolicyLicense`, `PolicyReviewer`, `SignedPolicy`, `EntryBytes`,
  `PolicyDigest`, `AttestationStatement`, `VerifyEntry`, `VerifyEntryBytes`,
  `SignPolicy`, `SignRightsAttestation`, `SignIndex`, `MigrateV1` and the
  legal error sentinels.

Consumers of `catalogindex` (core and beamfall-cloud) must publish and read v2
catalogs when they adopt `v0.4.0`; a v1 catalog no longer verifies. The
first-party plugins are re-released against `v0.4.0` in the same coordinated
step, and the compatibility matrix is re-recorded from those releases.

## Compatibility check

Before checking an SDK release candidate, either set `bundle.go` `Version` to
the next unused release semver (for minor releases and matrix-bumping patch
releases) or, for an additive module patch on the current `major.minor` line,
keep `bundle.go` `const Version` at the line's base version and add a
`## vX.Y.Z` section to `CHANGELOG.md` containing `"Module patch"`. Then run the
gate in candidate mode with the matching tag (for example, for a `0.3.3`
release):

```sh
git fetch --tags origin
BEAMFALL_SDK_CANDIDATE_TAG=v0.3.3 script/gate.sh
test -z "$(git ls-remote --tags origin refs/tags/v0.3.3)"
```

Candidate mode checks only the fetched local tag refs and rejects a proposed
tag that is already present. The gate also inspects every local `v*` tag
pointing at `HEAD` and requires each to satisfy `releaseTagMatches` (equal to
`v${Version}`, or a `CHANGELOG.md` `"Module patch"` on the same `major.minor`
line). The publisher performs the final `ls-remote` check immediately before
publication; remote inspection is deliberately not part of normal development or
CI gates. On a GitHub tag event, the same Go test reads `GITHUB_REF_TYPE=tag`
and `GITHUB_REF_NAME` and enforces the same rule. With no candidate, tag event,
or `v*` tag at `HEAD`, an ordinary untagged build remains valid.

For each first-party plugin:

```sh
go list -m github.com/beamfall/plugin-sdk
go test ./...
```
