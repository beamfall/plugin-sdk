# Changelog

## Unreleased

The next release is a minor, v0.6.0, for the named Media sort below; v0.5.0 shipped the live source
seam. `Version` stays at the 0.4.7 compatibility identity.

- CORE-3812 adds `Bundle.MediaSorts`: a plugin names a multi-field order over its own Media fields
  (`MediaSortSpec`: a slug `Name` that names no Media field, an English-anchored `Label`, and 1 to
  `MaxMediaSortFields` (4) distinct declared Sortable text `MediaFields` in key order), so karaoke
  can declare "Disc order" as label, disc, then track. Hosts sort by each field in turn, ignoring
  case, then by title, with a blank value trailing its key. Additive; hosts that predate it ignore
  the list.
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
