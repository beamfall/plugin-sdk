## ADDED Requirements

### Requirement: Person sources can select one credit role

An `entity-items` source targeting a declared `person`-archetype kind MAY set `CreditRole`
to `author` or `narrator`. The setting SHALL select people with a matching credit. An empty
role SHALL retain the unfiltered behavior. The SDK SHALL reject unknown roles and reject a
nonempty role on any other source or entity archetype.

#### Scenario: Distinct shelves can use the same person kind

- **WHEN** two `entity-items` sources for the same `person`-archetype kind specify `author`
  and `narrator` respectively
- **THEN** bundle validation accepts both, and only credits with the requested role qualify
  for each source

#### Scenario: Invalid credit role declaration

- **WHEN** a source specifies an unknown role or specifies a role outside a person `entity-items` source
- **THEN** bundle validation rejects it

### Requirement: Grids can declare a playback progress filter

A grid MAY set `ProgressFilter` to `not-started`, `in-progress`, or `finished`. An empty value
SHALL leave all progress states eligible. The SDK SHALL reject unknown progress filters and
reject a nonempty progress filter on any other section kind.

#### Scenario: Grid declares a progress state

- **WHEN** a grid declares `in-progress`
- **THEN** bundle validation accepts it

### Requirement: Grids can declare a sort key

A grid MAY set `SortKey` to a fixed browse sort key
(`title`, `year`, `added`, `duration`, `last-watched`, `random`, `rating`, `release-date`,
`audience-score`, `plays`) or to `author`, `series-order`, `recently-added`, or `recently-played`.
An empty value SHALL retain the source's default order. The SDK SHALL reject unknown sort keys
and reject a nonempty sort key on any other section kind.

#### Scenario: Grid declares both options

- **WHEN** a grid declares `in-progress` and `recently-played`
- **THEN** bundle validation accepts it

#### Scenario: Sort keys are fixed

- **WHEN** a grid declares a sort expression such as `field:author`
- **THEN** bundle validation rejects it

### Requirement: SDK bundles preserve optional layout settings in JSON

The SDK bundle JSON SHALL preserve a nonempty `CreditRole`, `ProgressFilter`, or `SortKey`
and SHALL omit each when empty. Decoding a bundle without these fields SHALL leave them empty.

#### Scenario: Legacy bundle round trip

- **WHEN** a bundle without any of the new layout settings is decoded and encoded
- **THEN** the fields remain absent and the bundle still validates
