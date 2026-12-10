## ADDED Requirements

### Requirement: Grouped child listings

A `ChildListing` SHALL be able to declare `GroupsPath`, a CandidatesPath-dialect JSON path to an
array of groups, inside each of which `ItemsPath` resolves; rows flatten in group order, then item
order, and `MaxItems` caps the total. `ValidateBundle` SHALL reject a malformed `GroupsPath`.

#### Scenario: A multi-medium release lists its tracks

- **WHEN** a track level declares `GroupsPath` `media` and `ItemsPath` `tracks`
- **THEN** bundle validation accepts it

#### Scenario: A malformed groups path is rejected

- **WHEN** a level declares a `GroupsPath` the CandidatesPath dialect does not parse
- **THEN** bundle validation rejects the bundle and names the level

### Requirement: Group sequences

A grouped `ChildListing` SHALL be able to declare `GroupSequence`, a group-relative non-list path
whose scalar is the `Sequence` of every row in the group. `ValidateBundle` SHALL reject a
`GroupSequence` without `GroupsPath`, together with `Sequence`, or malformed or using list syntax.

#### Scenario: Tracks carry their medium position

- **WHEN** a track level declares `GroupsPath` `media` and `GroupSequence` `position`
- **THEN** bundle validation accepts it

#### Scenario: An orphaned or conflicting group sequence is rejected

- **WHEN** a level declares `GroupSequence` without `GroupsPath`, or together with `Sequence`
- **THEN** bundle validation rejects the bundle and names the level

### Requirement: Child row details

A `ChildListing` SHALL be able to declare `Detail`, at most `MaxChildDetails` row-relative paths, each
non-blank, valid and free of list syntax; each resolved non-blank scalar becomes one detail string in
declaration order. `ValidateBundle` SHALL reject any other shape.

#### Scenario: Release rows carry distinguishing details

- **WHEN** a release level declares `Detail` `country`, `media.0.format` and
  `release-group.primary-type`
- **THEN** bundle validation accepts it

#### Scenario: Too many or malformed details are rejected

- **WHEN** a level declares more than `MaxChildDetails` details, or a blank, malformed or list-syntax
  detail path
- **THEN** bundle validation rejects the bundle

### Requirement: Lookups may name the chosen parent row

`ScraperSpec.LookupTemplate` and `ItemLookupTemplate` SHALL accept `{parent}`, the Key of the row the
operator chose at the penultimate child level, only when the scraper declares at least two child
levels. Such a scraper is manual-only: a host never auto-identifies with it and refuses a lookup that
has no parent. `ValidateBundle` SHALL reject `{parent}` in those templates on a scraper with fewer
levels, and in `SearchTemplate`, any `LookupByIDTemplate` entry and `EntityMap.LookupTemplate`.

#### Scenario: A recording lookup names the chosen release

- **WHEN** a scraper with release-group, release and track levels declares
  `LookupTemplate` `/recording/{id}?release={parent}`
- **THEN** bundle validation accepts it

#### Scenario: A parent the scraper cannot supply is rejected

- **WHEN** `{parent}` appears in a lookup template of a scraper with fewer than two child levels, or
  in a search, lookup-by-ID or entity-map lookup template
- **THEN** bundle validation rejects the bundle

### Requirement: Map paths may name child ordinals

FieldMap, ArtworkMap, ItemFieldMap and ItemArtworkMap paths SHALL accept `{sequence}`, `{index}` and
`{parent}` inside predicates; a value the host does not know leaves the path unresolved, never an
error.

#### Scenario: A track title selects its medium and position

- **WHEN** a FieldMap maps title to `media[position={sequence}].tracks[position={index}].title`
- **THEN** bundle validation accepts it

### Requirement: Root-element entity maps

A non-container `EntityMap` SHALL accept `Path` `"$"`, the lookup document root as one element, and
SHALL then require `NamePath`. A Container map's `Path` SHALL still reject `"$"`.

#### Scenario: An album map hydrates the looked-up release

- **WHEN** a non-container map declares `Path` `"$"` and `NamePath` `title`
- **THEN** bundle validation accepts it, and rejects the same map without `NamePath`

### Requirement: Entity maps link sibling-hydrated entities

A non-container `EntityMap` SHALL be able to declare `KindRelations`: a relation declared on its Kind
toward an Entity kind → the Relation of a sibling non-container map of that kind in the same scraper,
under exactly the checks that apply to `ContainerRelations`. A Container map SHALL NOT declare it.
The host links every Entity the map hydrated to every Entity that sibling hydrated in the same
identification, under the `KindRelations` key, keeping the sibling's sort order.

#### Scenario: An album links to its credited artists

- **WHEN** an album map declares `KindRelations` `album-artist` → `artist-credit` and an artist map
  declares Relation `artist-credit`
- **THEN** bundle validation accepts it

#### Scenario: Unresolvable or misplaced kind relations are rejected

- **WHEN** a kind relation is undeclared or Media-targeted, names a Relation no map of its ToKind
  declares or that a map of another kind also declares, or appears on a Container map
- **THEN** bundle validation rejects the bundle
