# Entity-keyed enrichment scrapers, multi-slot Entity artwork and source precedence

Ticket CORE-4265 (`queue:core:main`). SDK scope; the host side lands in `beamfall` after this
change is tagged and pinned.

## Why

Core runs one search scraper per Media class. A secondary source keyed by an identifier the
primary match already produced (an artist's MusicBrainz ID, a show's TVDB ID) cannot be
declared: an EntityMap lookup only reaches its own scraper, a person-archetype Entity takes only
a poster, and nothing orders sources, so the first writer wins. Sources such as fanart.tv also
take a project key and an optional per-user personal key on the same request.

## What changes

- `ScraperSpec.EntityEnrichment` (`*EntityEnrichmentSpec`): the scraper enriches Entities of one
  declared kind, of any archetype (a person "artist", a container "show"), looked up by the value
  of a declared `KeyField` through the scraper's own `LookupTemplate`, `Endpoint`, `AuthRef`,
  `ClientAuth` and `MinRequestIntervalMS`. `FieldMap` fills the kind's declared fields and
  `ArtworkMap` fills any `ArtworkSlots` slot. An enricher identifies no Media.
- `EntityEnrichmentSpec.ArtworkPrecedence`: declared source order per kind. Local artwork and the
  owner's picks outrank every scraper; a ranked enricher (1 outranks 2) replaces worse-ranked or
  identification artwork slot by slot; zero fills only empty, inherited or generated slots.
- `ScraperSpec.ClientAuth` (`*ClientAuthSpec`): an optional personal credential sent beside
  `AuthRef` as its own header or query parameter, omitted while unset.
- `sdktest`: `TraceRequest.ClientAuth`, and `ScraperTrace.EntityFields` / `EntityArtwork`.

## Delivery

Additive and source-compatible: both fields are pointers serialized with `omitempty`, so bundles
without them validate and serialize unchanged. Media items are not an enrichment target in this
change; a Media-keyed target is a follow-up.
