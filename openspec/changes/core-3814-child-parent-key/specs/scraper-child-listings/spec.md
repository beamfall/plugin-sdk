## ADDED Requirements

### Requirement: Grouped child rows

The SDK SHALL accept a child `ItemsPath` holding exactly one `[*].` marker. The path before the
marker SHALL be a non-list JSON path (or `$`) naming an array of group elements, and the path
after it SHALL be an ItemsPath-dialect path relative to each group element. An optional
`GroupSequence` path, relative to the group element, SHALL require the marker and SHALL NOT be
combined with `Sequence`.

#### Scenario: Tracks are flattened across media

- **WHEN** a level declares `ItemsPath` `media[*].tracks` and `GroupSequence` `position`
- **THEN** bundle validation accepts the declaration

#### Scenario: Malformed groups are rejected

- **WHEN** a level declares two markers, a marker with no following path, a group path with list syntax, or `GroupSequence` without a marker or together with `Sequence`
- **THEN** bundle validation fails naming the child level

### Requirement: Parent key placeholder

The SDK SHALL allow `{parent}` in `ItemLookupTemplate`, `ArtworkMap`, `ItemArtworkMap` and
`EntityMaps` paths and lookup templates only when the scraper declares two or more Children
levels, and SHALL reject `{parent}` in `LookupTemplate`, `SearchTemplate` and
`LookupByIDTemplate`.

#### Scenario: A two-level scraper names the picked parent

- **WHEN** a scraper with release and track levels uses `{parent}` in its item lookup and maps
- **THEN** bundle validation accepts the scraper

#### Scenario: Parent outside a nested listing

- **WHEN** a scraper with fewer than two Children levels uses `{parent}`, or any scraper uses it in a lookup, search or lookup-by-ID template
- **THEN** bundle validation fails
