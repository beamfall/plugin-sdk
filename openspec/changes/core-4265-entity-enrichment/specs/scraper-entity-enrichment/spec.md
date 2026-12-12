## ADDED Requirements

### Requirement: Scrapers may enrich Entities keyed by a declared field

`ScraperSpec.EntityEnrichment` SHALL declare an http-json lookup keyed by the value of a field
declared on a declared Entity kind of any archetype, mapping the lookup document onto that kind's
declared fields and onto any `ArtworkSlots` slot.

#### Scenario: Artist artwork from a MusicBrainz-keyed source

- **WHEN** a scraper declares `EntityEnrichment{Kind: "artist", KeyField: "musicbrainz-id"}` with a
  `LookupTemplate` of `/music/{id}` and an `ArtworkMap` for `poster`, `backdrop` and `logo`
- **THEN** the bundle validates and `sdktest` compiles one lookup and the three Entity artwork URLs

#### Scenario: Enricher that also searches

- **WHEN** an enricher declares a `SearchTemplate`
- **THEN** bundle validation returns an error

### Requirement: Entity enrichers reject unrelated templates and maps

Bundle validation SHALL reject an enricher that declares a search, lookup-by-ID, item or child
template, Media field or artwork maps, or EntityMaps.

#### Scenario: Enricher declares Media field maps

- **WHEN** an enricher declares Media field maps or EntityMaps
- **THEN** bundle validation returns an error

### Requirement: Entity enrichers reject undeclared or incomplete mappings

Bundle validation SHALL reject an enricher with an undeclared kind, key field or mapped field, an
unknown slot, a blank or list path, a map that rewrites its key field, no mapping at all, or
artwork without an `Attribution`.

#### Scenario: Artwork without attribution

- **WHEN** an enricher maps artwork and declares no `Attribution`
- **THEN** bundle validation returns an error


### Requirement: Enrichment sources declare their artwork order

`EntityEnrichmentSpec.ArtworkPrecedence` SHALL be zero or positive, and positive values SHALL be
unique per Entity kind within a bundle. Hosts SHALL rank local artwork and owner picks above every
scraper, a lower positive rank above a higher one and above identification artwork, and SHALL let
a zero rank fill only empty, inherited or generated slots.

#### Scenario: Two enrichers share a rank

- **WHEN** two enrichers for kind `artist` both declare `ArtworkPrecedence: 1`
- **THEN** bundle validation returns an error

### Requirement: Scrapers may send an optional personal key beside the project key

`ScraperSpec.ClientAuth` SHALL name a plain credential ref distinct from `AuthRef` and any login
ref, placed by a `header:<name>` or `query:<param>` style that differs from the scraper's own
placement, and SHALL require `AuthRef`. Hosts SHALL omit it while the owner has not set it.

#### Scenario: fanart.tv-style keys

- **WHEN** `AuthStyle` is `query:api_key` and `ClientAuth.AuthStyle` is `query:client_key`
- **THEN** the bundle validates and `sdktest` predicts both query placements on the lookup

#### Scenario: Personal key reuses the project key's parameter

- **WHEN** `ClientAuth.AuthStyle` is `query:api_key` beside `AuthStyle` `query:api_key`
- **THEN** bundle validation returns an error
