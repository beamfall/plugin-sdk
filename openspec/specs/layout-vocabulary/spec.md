# layout-vocabulary Specification

## Purpose

Lets a plugin declare its own credit roles and use generic grid filters and sorts (progress state,
person relation, position in an ordered container), so hosts can filter and order a Library
without knowing any domain's terms.

## Requirements

### Requirement: Bundles can declare credit roles

A bundle MAY declare up to 16 `CreditRoles`. Each role SHALL have a unique `ID` within the
bundle using the SDK lowercase slug syntax and a required localized `Label` with an English
fallback. A bundle MAY omit the declarations.

#### Scenario: Plugin declares a credit role

- **WHEN** a bundle declares a role with ID `translator` and a valid localized label
- **THEN** bundle validation accepts the declaration

#### Scenario: Invalid role declarations

- **WHEN** a bundle declares more than 16 roles, a duplicate or malformed ID, or a missing or invalid label
- **THEN** bundle validation rejects it

### Requirement: Person sources can select one credit role

An `entity-items` source targeting a declared `person`-archetype kind MAY set `CreditRole`
to an ID from the same bundle's `CreditRoles`. The setting SHALL select people with a
matching credit. An empty role SHALL retain the unfiltered behavior. The SDK SHALL reject
undeclared roles and reject a nonempty role on any other source or entity archetype.

#### Scenario: Distinct shelves can use the same person kind

- **WHEN** two `entity-items` sources for the same `person`-archetype kind specify different
  roles declared by the bundle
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
`audience-score`, `plays`) or to `person-relation`, `ordered-container-position`, `recently-added`,
or `recently-played`. An empty value SHALL retain the source's default order. The SDK SHALL
reject unknown sort keys and reject a nonempty sort key on any other section kind.

#### Scenario: Grid declares both options

- **WHEN** a grid declares `in-progress` and `recently-played`
- **THEN** bundle validation accepts it

#### Scenario: Sort keys are fixed

- **WHEN** a grid declares a sort expression such as `field:name` or a domain-specific sort alias
- **THEN** bundle validation rejects it

### Requirement: Grids can sort by a person relation

`person-relation` SHALL require `SortCreditRole` to name a role from the same bundle's
`CreditRoles`. The host uses the name of a related person whose credit matches that role.
The SDK SHALL reject `SortCreditRole` on any other sort key or section kind.

#### Scenario: Grid sorts by a related person

- **WHEN** a grid uses `person-relation` with a declared `SortCreditRole`
- **THEN** bundle validation accepts the setting

#### Scenario: Invalid sort role reference

- **WHEN** a grid uses `person-relation` with an absent or undeclared `SortCreditRole`, or
  supplies `SortCreditRole` with another sort key
- **THEN** bundle validation rejects it

### Requirement: Grids can sort by ordered-container position

`ordered-container-position` SHALL use the item's resolved child position in a container
whose kind declares `OrderedChildren`.

#### Scenario: Grid sorts by child position

- **WHEN** a grid uses `ordered-container-position` with no role parameter
- **THEN** bundle validation accepts the setting

### Requirement: SDK bundles preserve optional layout settings in JSON

The SDK bundle JSON SHALL preserve nonempty `CreditRoles`, `CreditRole`, `ProgressFilter`,
`SortKey`, and `SortCreditRole` fields and SHALL omit each when empty. Decoding a bundle
without these fields SHALL leave them empty.

#### Scenario: Legacy bundle round trip

- **WHEN** a bundle without any of the new layout settings is decoded and encoded
- **THEN** the fields remain absent and the bundle still validates
