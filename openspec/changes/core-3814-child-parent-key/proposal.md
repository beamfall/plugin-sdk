# CORE-3814: child parent key, grouped rows and month years

## Why

CORE-3132 assigns a music file to a track under an artist's release. The track lookup needs the
picked release, a release lists its tracks under each medium, and many releases carry a
"YYYY-MM" date. The SDK could express none of these.

## What Changes

- `ChildListing.ItemsPath` may hold one `[*]` marker that flattens the row array of every group
  element (`media[*].tracks`).
- New optional `ChildListing.GroupSequence` reads each row's ordinal sequence from its group
  element (the disc number). It requires the marker and excludes `Sequence`.
- `ItemLookupTemplate`, `ArtworkMap`, `ItemArtworkMap` and `EntityMaps` may name `{parent}`, the
  key of the row that listed the picked last-level row, when a scraper declares two or more
  Children levels. Lookup, search and lookup-by-ID templates may not.
- `ChildListing.Year` documents "YYYY-MM" values.

All changes are additive (ADR-0068 amendment H): hosts that predate them ignore `GroupSequence`
and leave `{parent}` unsubstituted, and existing bundles stay valid.

## Impact

`scraper.go`, `bundle_validate.go`, generated reference docs. Core implements the host side.
