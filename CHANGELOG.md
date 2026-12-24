# Changelog

## v0.7.15

- Module patch: `const Version` stays `"0.7.1"`; additive and
  source-compatible (CORE-5042).
- `NamingPresetSpec.Alternatives` lists preset IDs tried before the preset
  itself, and `NamingPresetSpec.AppliesWhen` limits a preset to Media holding the
  given field values (empty: the field is absent).
  `FileManagementSpec.PresetRenderer` is the selection rule hosts share, and
  `RunFileManagementConformance` uses it. Its `Tokens` and `ConditionFields`
  together name every field a host must load.
- A host built on an earlier SDK refuses a serialized bundle that sets either
  field.

## v0.7.14

- Module patch: `const Version` stays `"0.7.1"`. Existing `wasmguest`
  callbacks and helpers translate to Core's ABI v1 envelopes. New guests
  can import `wasmguest/abiv1` for canonical wire types (CORE-5046).
- Flat child listings support bounded pagination using `PageSize` and `{offset}`.
- Scraper paths can test the root object before selecting artwork. Importers
  can carry an exact aggregate `ScrobbleRecord.PlayCount`; zero means one play.
- Parse hints and scraper lookup templates accept `isbn` and `asin`.
- Includes the additional guest operations, parser context, media classes
  and field types from #37.

## v0.7.10

- Module patch: `const Version` stays `"0.7.1"`; the changes are additive and
  source-compatible (CORE-4053, CORE-2895, CORE-1447, CORE-1314). Plugin
  ceilings do not move.
- `Attribution.Notice` (`LocaleString`, optional, each value at most
  `MaxAttributionNoticeBytes` = 512 bytes) carries a provider-mandated sentence
  shown with the credit (CORE-1447). Empty means none.
- `ForeignItem.Favorite` marks a file-keyed item as a source favorite
  (Jellyfin/Emby `IsFavorite`); `ItemState.Starred` stays feed-keyed (CORE-2895).
- `Candidate.OriginCountries` and `Candidate.SeasonCount` are tie-breaker
  inputs for identification scorers (CORE-4053).
- `sdktest` traces every login `SecretFields` key as `<secret>` in the login
  body (CORE-1314).

## v0.7.9

- Module patch: `const Version` stays `"0.7.1"`; the changes are additive and
  source-compatible (CORE-4273). Plugin ceilings do not move.
- `catalogindex` schema version 3 (CORE-4273, ADR-0248 D3): `Entry.LibraryTypes`
  (`[]LibraryTypeEntry`, JSON `library_types`, omitted when empty) lists each
  library type a release declares: `id`, `display_name`, `description`,
  `icon`, `group`, `family_scope` and `setup_kind`, with no setup fields,
  defaults or secrets. The registry signature covers it, and verification
  applies the same rules `ValidateBundle` applies to `Bundle.LibraryTypes`.
  `LibraryTypesFromBundle` builds the listings from a bundle.
- `SchemaVersion` is now 3. `ParseAndVerify` still accepts schema version 2
  (`SchemaVersionV2`) documents, whose entries must carry no library types;
  existing v2 documents verify byte-for-byte unchanged. Verifiers from
  `v0.7.8` and earlier reject a v3 document (unknown field `library_types`),
  so a producer serving them keeps signing v2.
- Adds `ValidateLibraryTypeListings`: the bundle-independent library type
  checks (count, unique slug IDs, display name and description, icon, group,
  family scope slug, setup kind). `ValidateBundle` and `catalogindex` both use
  it; bundle validation is unchanged.

## v0.7.8

- Module patch: `const Version` stays `"0.7.1"`; the changes are additive and
  source-compatible (CORE-3243, CORE-4191, CORE-4265, CORE-4276). Plugin
  ceilings do not move.
- Adds `LibrarySetupField.Credential` (`*SetupCredential`): a secret setup
  field declared as an API credential (CORE-4276, CORE-4274 T1). `Ref` names
  the host's server credential store entry, `Scope` is `server` (one value
  shared by every Library of the type and by the plugin's scrapers naming the
  same ref) or `library` (the default), `SignupURL`/`SignupLabel` link to
  where the owner gets a key and `Degraded` says what an optional one costs.
  Bad declarations are refused with a `*SetupCredentialError` coded
  `credential-scope`, `credential-ref`, `credential-signup` or
  `credential-degraded`; shared vectors live in
  `contracts/library-setup-credential/v1/vectors.json`.
- Adds `CredentialHelp.SignupURL`: the same absolute https sign-up link on
  scraper and client-auth credential help.
- Both fields serialize with `omitempty`: existing bundles validate and
  serialize unchanged.

- Adds `ScraperSpec.EntityEnrichment` (`*EntityEnrichmentSpec`): an
  entity-keyed enricher (CORE-4265). The host looks up each Entity of the
  declared kind, any archetype, by its `KeyField` value through the scraper's
  own `LookupTemplate`, endpoint, keys and rate limit, after identification and
  on refresh, and fills the kind's fields and any artwork slot, so a person
  "artist" or a container "show" carries poster, backdrop, logo, banner,
  clearart and disc. `ArtworkPrecedence` declares source order per kind (local
  and owner picks first, then 1, 2, ..., then unranked fallback) in place of
  first-writer-wins. Enricher artwork requires an `Attribution`.
- Adds `ScraperSpec.ClientAuth` (`*ClientAuthSpec`): an optional per-owner
  personal key sent beside `AuthRef` as its own header or query parameter
  (fanart.tv's `client_key` beside `api_key`), omitted while unset.
- `sdktest`: `TraceRequest.ClientAuth`, `ScraperTrace.EntityFields` and
  `ScraperTrace.EntityArtwork`. Existing vectors grade unchanged.

- Adds `Bundle.HomeRows` (`[]HomeRowSpec`): Home row candidates from the
  existing Section and Source vocabularies (ADR-0251 §3.4, CORE-4191). A
  `HomeRowSpec` is a `SectionSpec` of kind `shelf`, `grid` or `list` plus
  `Suggested`. At most 8 rows (`MaxHomeRows`), at most 2 Suggested
  (`MaxSuggestedHomeRows`), slug IDs unique within the plugin, a required
  locale-map title, Section rules unchanged, and no `entity-media` Source
  (Home has no entity context). The host scopes each row to the plugin's own
  Library kind. Bundles without `HomeRows` validate and serialize unchanged.
- Adds the `subscription-new` Source kind: new entries of the
  Subscriptions the Profile follows, Profile-scoped, no parameters. Core
  already evaluates it (CORE-2958); this lets plugins declare it (CORE-3243).

## v0.7.7

- Module patch: `const Version` stays `"0.7.1"`; the change is additive and
  source-compatible (CORE-3814). Plugin ceilings do not move.
- Adds `ChildListing.GroupsPath`: a CandidatesPath-dialect path to an array of
  groups; `ItemsPath` then resolves inside each group and rows flatten in group
  order, then item order, with `MaxItems` capping the total (a release's tracks
  across its media).
- Adds `ChildListing.GroupSequence`: a group-relative path whose scalar becomes
  the `Sequence` of every row in the group. Requires `GroupsPath`; excludes
  `Sequence`.
- Adds `ChildListing.Detail` and `MaxChildDetails` (4): row-relative paths whose
  resolved non-blank scalars become the row's detail strings in declaration
  order ("country", "media.0.format", "release-group.primary-type").
- `ScraperSpec.LookupTemplate` and `ItemLookupTemplate` may use `{parent}`, the
  Key of the row chosen at the penultimate child level, on a scraper with at
  least two `Children` levels; such a scraper is manual-only. `{parent}` is
  rejected in `SearchTemplate`, `LookupByIDTemplate` and
  `EntityMap.LookupTemplate`.
- FieldMap, ArtworkMap, ItemFieldMap and ItemArtworkMap paths may name
  `{sequence}`, `{index}` and `{parent}` inside predicates
  (`media[position={sequence}].tracks[position={index}].title`); an unknown
  value leaves the path unresolved.
- `EntityMap.Path` may be `"$"` on a non-container map: the lookup document
  root as one element, with `NamePath` required.
- Adds `EntityMap.KindRelations` (non-container maps only): links the Entities
  a map hydrates to those a sibling non-container map hydrates, checked exactly
  as `ContainerRelations`, so an album map links its album to the release's
  credited artists. Hosts that predate these fields ignore them.

## v0.7.6

- Module patch: `const Version` stays `"0.7.1"`; the change is additive and
  source-compatible (CORE-3812). Plugin ceilings do not move.
- Adds `Bundle.MediaSorts`: a plugin names a multi-field order over its own
  Media fields (`MediaSortSpec`: a slug `Name` that names no Media field, an
  English-anchored `Label`, and 1 to `MaxMediaSortFields` (4) distinct
  declared Sortable text `MediaFields` in key order), so karaoke can declare
  "Disc order" as brand, disc-id, then track. Hosts sort by each field in
  turn, ignoring case, then by title, with a blank value trailing its key.
  Hosts that predate it ignore the list.

## v0.7.5

- Module patch: `const Version` stays `"0.7.1"`; the change is additive and
  source-compatible (CORE-4039). A Library setup `Search` may name a `Scraper`
  with a `SearchTemplate`. The release-identity check accepts this tag because
  it is a module patch on the `0.7` line (CORE-4066).

## v0.7.4

- Module patch: `const Version` stays `"0.7.1"`; the change is additive and
  source-compatible (CORE-4018, ADR-0248). Plugin ceilings do not move.
- Adds `Bundle.LibraryTypes`: a plugin declares the kinds of Library it offers
  (id, display name, one-line description, icon, `local` or `remote` group,
  optional family scope) and a `LibrarySetupSpec` (`folder`, `feed` or
  `provider` kind, folder bounds, ordered fields of eight types). `secret` and
  `header-list` values are always secret. `ValidateBundle` checks them.
- Adds `EffectiveLibraryTypes` and `LibraryTypeByID`: a plugin that declares
  none gets one synthesised folder type with id `library`.
- Adds `ValidateLibrarySetupInput`, whose `*LibrarySetupError` refusals name a
  declared field (or `unknown` by position), item index and closed code, with
  no free text and never a value. `LibrarySetupInput`, `LibrarySetupValue` and
  `LibrarySetupHeader` (name and value) redact themselves under `fmt`, `slog`
  and JSON (fmt cannot redact an unexported field of an enclosing struct), and
  `NonSecret` drops secret field values. Visibility conditions resolve in
  declaration order.
- Adds the optional hooks `LibrarySetupValidator` and `LibrarySetupApplier`,
  and `SanitizeLibrarySetupRefusals`, which hosts run on every hook result.

## v0.7.3

- Module patch: `const Version` stays `"0.7.1"` and no exported function or type
  changes (CORE-3904, CORE-3872). Plugins declare an SDK ceiling of `0.7.1`, and
  core refuses a plugin whose ceiling is below the SDK, so the ABI number cannot move.
- Adds `skip-interval-scrubber` to the `inputs.horizontal` vocabulary and `queue` to
  `inputs.vertical` (`PlayerSpecHorizontalInputs`, `PlayerSpecVerticalInputs`), and with
  them the capability IDs `playerspec-horizontal-skip-interval-scrubber` and
  `playerspec-vertical-queue` (`PlayerSpecCapabilityIDs` now returns 56). Refreshes the
  vendored `contracts/player-spec/v1` files from core `7ba7e7085` (presets 1.2.0).
  Only podcasts declares the new horizontal value; its row is recorded as before.

## v0.7.2

- Module patch: `const Version` stays `"0.7.1"`, as for `v0.6.1`, and no
  exported API changes. It publishes the compatibility rows adult, photos and
  requests need to pin a release (CORE-3903). `v0.7.1` stays as tagged.
- Records adult, photos and requests at `sdkVersion` `0.7.1` with the exact
  declared range `[0.7.1, 0.7.1]`, each bound to the plugin revision and
  `git archive` digest that raised its floor. All ten first-party plugins are
  now recorded at one `sdkVersion`, so the per-consumer legacy version in the
  matrix test is gone.

## v0.7.1

- Sets `Version = "0.7.1"`. This patch changes no exported API; it publishes
  the compatibility rows the first-party plugins need to adopt the Player Spec
  release (CORE-3894). `v0.7.0` stays as tagged.
- Re-records `compatibility/matrix.json` for audiobook, familyarchive, filmtv,
  karaoke, livetv, music and podcasts at `sdkVersion` `0.7.1` with the
  exact declared range `[0.7.1, 0.7.1]`, each bound to the plugin revision
  and `git archive` digest that raised its floor and ceiling (CORE-3871). adult, photos and
  requests declare no Player Specs and keep their `0.6.0` rows.

## v0.7.0

- Sets `Version = "0.7.0"` for the plugin-declared Player Spec release
  (CORE-3869, ADR-0246). `v0.6.1` was tagged while still reporting `0.6.0`;
  both tags stay as they are and `v0.7.0` is the next unused identity.
- Adds `PlayerSpec` and its nested types, `Bundle.PlayerSpecs`, and the closed
  Player Spec vocabularies (`PlayerSpecControls()`, `PlayerSpecTabs()`,
  `PlayerSpecPresets()`, ...) matching core's
  `contracts/player-spec/v1/schema.json`.
- Vendors `schema.json`, `presets.json` and `vectors-resolution.json` from core
  commit `76c9c3dc1` under `contracts/player-spec/v1/` with a provenance note;
  contract tests check every vocabulary, bound and field set against the schema
  and every resolution vector against the validator.
- `ValidateBundle` rejects an invalid Player Spec with a `*PlayerSpecError`
  (wrapping `ErrInvalidPlayerSpec`) whose diagnostics carry a named code and
  JSON path; `ValidatePlayerSpecs` runs the same rules on raw JSON. A spec with
  a newer `schemaVersion` is skipped with a warning. Bundles without
  `PlayerSpecs` validate and serialize exactly as before.
- `sdktest.RunBundleConformance` now runs
  `sdktest.RequirePlayerSpecNegativeCorpus`, which requires each invalid spec
  to be rejected with its named code.

## v0.6.0

- Sets `Version = "0.6.0"` for the dynamic addon release.
- Adds rich scoped `ConfigFieldSpec` schema (`server`, `library`, `profile`),
  numeric/text bounds, `VisibleWhen` conditions, and `ValidateConfigFieldValue`.
- Adds additive `SectionSpec` presentation hints and declarative `Bundle.Surfaces`
  with closed template vocabularies and an anti-markup firewall.
- Adds composable `ExtensionPoints` / `Extends` bindings on `Bundle`.
- Hardens `ValidateBundle`, unifies `updateplan` SemVer validation onto
  `internal/semver`, and adds `catalogindex.VerifyOptions` /
  `ParseAndVerifyWithOptions`.

## v0.5.1

This patch repairs the embedded SDK identity after immutable `v0.5.0` shipped
the live-source seam while still reporting `0.4.7`; `v0.5.0` is never moved or
recreated. It also publishes the additive contracts already merged on `main`
and the provider-fetch seam below under the next unused immutable tag.

- CORE-249 adds the minimal `ProviderFetchClient` interface. A plugin selects
  only a host-declared purpose and bounded non-secret parameters; the host
  retains the capability bearer, origin, URL construction, credentials,
  transport policy, successful-response authority-reflection checks, receipts
  and revocation. The interface supplies no raw transport and activates no
  provider.

- CORE-202 adds `updateplan`, a pure offline resolver for already-authenticated,
  digest-bound plugin releases. It deterministically closes dependency ranges
  for an exact Core, SDK and platform target, hashes the semantic plan, and
  rejects child extensions that exceed their parent's typed interface,
  permission or resource ceilings. It performs no download, staging or
  activation.
- CORE-199 adds generic, capability-safe asynchronous producer contracts for
  operator-invoked plugin actions: bounded staged-file inputs, versioned opaque
  checkpoints and causation-bound jobs, explicit provider resource ceilings,
  and digest/media/provenance-bound generated artifacts. The new high-risk
  `publish-artifact` permission authorizes only an audited request for Core to
  validate and atomically publish against a server-retained destination; it
  grants no raw filesystem or Library access. Workers receive only job-scoped
  input-read and artifact-staging capabilities, never publication bearer
  authority. The SDK types do not activate Core's dormant worker seams.

- CORE-3771 adds the live source seam (ADR-0244). A plugin that lists the new `live-source`
  capability (`FeatureLiveSource`) in `FeatureEligibility` supplies a `LiveSourceProvider`, a
  compiled hook whose `Lineup` returns `LiveSource` values (key, display number, title, artwork
  address, opaque locator, concurrent-tune limit), whose `Schedule` returns `ScheduleSlot` values
  for a `ScheduleWindow`, and whose `Resolve` turns a locator into a `LiveOrigin` (http or https URL
  plus up to 16 `OriginHeader` request headers; request-framing and Proxy- headers are refused) at
  tune time. `ValidLiveSourceKey`, `ValidLiveSourceLocator`, `LiveSource.Validate`, `ScheduleWindow.Validate`,
  `LiveOrigin.Validate` and the `MaxLiveSourceKeyBytes`, `MaxLocatorBytes` (1024),
  `MaxLineupSources`, `MaxSlotsPerLiveSource`, `MaxScheduleWindow` (6h back plus 14d ahead) and
  `MaxOriginHeaders` bounds publish the host's limits. Every header value is secret: a `LiveOrigin`
  redacts its URL and header values under every `fmt` verb, `json.Marshal` and `slog`, and its
  validation errors never contain them.
  Additive; a bundle that lists `live-source` needs a core on this release, and older cores reject
  the unknown capability.
- CORE-2965 adds `ScraperSpec.DocumentMap`: an `rss` scraper names the item elements that link a
  `chapters` document or a `transcript`, and may route the transcript's plain text into a declared
  text MediaField so it is searchable. Hosts fetch the documents within their own egress limits;
  hosts that predate it ignore the map.
- CORE-3660 lets grid sections declare listener-selectable progress filters and sort keys with
  defaults. `any` leaves progress unfiltered, and each `person-relation` sort choice carries its
  own credit role. Hosts need to support the new settings to render the controls.
- v0.4.19 restores `Version` to the 0.4.7 compatibility identity; v0.4.18 bumped it by mistake,
  which made every first-party plugin's declared SDK range fail conformance.
- CORE-3651 adds bundle-declared credit roles, person credit-role filters for `entity-items`
  sources, and grid options for playback progress, person-relation sorting, and ordered-container
  positions. Core support is required for these settings to affect rendered layouts.
- `ScraperSpec.SearchTemplate` supports `{query.lucene}`, which escapes the free-text search query
  for Apache Lucene query parser syntax before transport escaping.
- `ParseContext.FamilyScope` carries the Library's plugin-declared family scope (`""` when absent or
  unknown, preserving legacy `Parse` fallback).
- `FeatureParty` (`"party"`) joins `FeatureEligibilityCapabilities()`: a plugin that lists it lets
  core run a party session over its Libraries (ADR-0237). Optional `Bundle.PartyTerms` names the
  party's parts as locale maps (party, participant and participants, request and requests, stage);
  unset terms mean the host's neutral words. Declaring `PartyTerms` requires `FeatureParty`, and a
  plural needs its singular. Additive; a bundle that declares either needs a core on this release.
- A `next-up` Source may set `Value` to `video` or `audio` to list only that media class; empty
  still lists every class. `OptionalValueSourceKinds()` publishes kinds whose Value is optional.
  This is additive for bundles that leave the Value empty. A bundle that sets one needs a core on
  this SDK release with CORE-3331's class filter: an older core's validation rejects it.
- `LibraryDefaults.Icon` lets a plugin name its default Library icon from the new closed
  `LibraryIcons()` vocabulary. Hosts also draw it as the placeholder for the plugin's Media without
  artwork. This is additive, and older cores ignore it.
- Search candidates and child listings support bare JSON arrays with `$` and terminal
  `[?key=value,...]` filters, including on the root array. Both predicate forms can
  read nested condition fields. This is additive and the SDK version stays at 0.4.7.
  Older cores can ignore the new path shapes only because no released plugin uses them yet.
  `sdktest.TraceInput` gains `SearchArray` for bare-array search responses; `SearchDoc` is unchanged.
- Scrapers can declare up to three child listing levels below a search candidate
  (ADR-0068 amendment H). This is additive, and older cores ignore the field.
- Plugins can supply named identification hints in parse results or map embedded tags to hint keys.
  Scraper search templates can reference those hints in URL queries and require them before searching.
  The SDK rejects malformed hint placeholders and hints in lookup templates or GraphQL search
  bodies. Literal braces are allowed in URL templates.
  The SDK validates the declarations and the conformance harness can check the rendered requests.
