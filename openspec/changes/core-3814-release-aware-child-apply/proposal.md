# Release-aware child apply fields

Ticket: CORE-3814 (`queue:core:main`).
Status: proposed.

## Why

Assigning a track to a MusicBrainz recording today walks release group, release and track, but the
apply step forgets which release the operator picked: the scraper's lookup fetches the recording
alone, so the album, its artist credit and the track's disc and position come from whichever release
the source lists first. A multi-disc release also lists its tracks per medium (`media[].tracks[]`),
which a single `ItemsPath` cannot flatten, and its release rows carry nothing that tells two editions
apart (country, format, type).

## What Changes

- `ChildListing.GroupsPath`: an optional CandidatesPath-dialect path to an array of groups; when set,
  `ItemsPath` resolves inside each group and rows flatten in group order, then item order, with
  `MaxItems` capping the total.
- `ChildListing.GroupSequence`: an optional group-relative non-list path whose scalar becomes the
  `Sequence` of every row in that group. Requires `GroupsPath`; excludes `Sequence`.
- `ChildListing.Detail`: up to `MaxChildDetails` (4) row-relative non-list paths; each resolved
  non-blank scalar becomes one detail string on the row, in declaration order.
- `ScraperSpec.LookupTemplate` and `ItemLookupTemplate` may use `{parent}`: the Key of the row the
  operator chose at the penultimate child level. Valid only on a scraper declaring at least two child
  levels, and such a scraper is manual-only: hosts never auto-identify with it and refuse a lookup
  without a parent. `{parent}` stays invalid in `SearchTemplate`, `LookupByIDTemplate` and
  `EntityMap.LookupTemplate`.
- FieldMap, ArtworkMap, ItemFieldMap and ItemArtworkMap paths may name `{sequence}`, `{index}` and
  `{parent}` inside predicates (`media[position={sequence}].tracks[position={index}].title`); a value
  the host does not know leaves the path unresolved.
- `EntityMap.Path` may be `"$"` on a non-container map: the lookup document root as one element, with
  `NamePath` required.
- `EntityMap.KindRelations` (non-container maps only): relation declared on Kind toward an Entity kind
  → the Relation of a sibling non-container map of that kind, checked exactly as
  `ContainerRelations`. Hosts link every Entity the map hydrated to every Entity the sibling hydrated
  in the same identification, keeping the sibling's order: an album map at `"$"` links its album to
  the artists a sibling map hydrated from the release's artist credit.

## Impact

Additive and source-compatible, released as a module patch on the 0.7 line (v0.7.7, `const Version`
stays `0.7.1`). Bundles that declare none of the new fields serialize and validate as under v0.7.6;
hosts that predate them ignore the fields. Core implements grouped listings, details, the `{parent}`
lookup and the new map semantics once it pins the release; the music plugin adopts them after.
