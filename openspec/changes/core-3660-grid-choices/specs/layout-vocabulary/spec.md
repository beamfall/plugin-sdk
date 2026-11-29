## MODIFIED Requirements

### Requirement: Grids can declare a playback progress filter

A grid MAY set `ProgressFilter` to `any`, `not-started`, `in-progress`, or `finished`.
`any` and an empty value SHALL leave all progress states eligible. The SDK SHALL reject
unknown progress filters and reject a nonempty progress filter on any other section kind.

#### Scenario: Grid declares a progress state

- **WHEN** a grid declares `in-progress`
- **THEN** bundle validation accepts it

## ADDED Requirements

### Requirement: Grids can declare listener-selectable progress and sort choices

A grid MAY declare a nonempty `ProgressFilterOptions` list of progress filter values and a
`DefaultProgressFilter` from that list. It MAY independently declare a nonempty `SortKeyOptions`
list and a `DefaultSortKey` from that list. Each sort choice SHALL contain a known `SortKey`
and obey the same `SortCreditRole` rules as a fixed sort. Sort choice identity and default
matching SHALL use both fields. Defaults SHALL be present exactly when their lists are nonempty.

#### Scenario: Grid declares both choice lists

- **WHEN** a grid offers `any` and `in-progress` with `any` as the default, and offers `title`
  and `person-relation` with a declared credit role as its default sort
- **THEN** bundle validation accepts the declaration

#### Scenario: Sort choices have different roles for the same key

- **WHEN** a grid offers `person-relation` with two distinct declared roles and defaults to one pair
- **THEN** bundle validation accepts both options as distinct choices

### Requirement: Grid choices are validated at bundle load

The SDK SHALL reject unknown or empty choice values, duplicate choices, missing or out-of-list
defaults, and choices or defaults on non-grid sections. A list SHALL be mutually exclusive with
the fixed setting on the same axis. The fixed sort setting includes `SortCreditRole`.

#### Scenario: Invalid listener choices

- **WHEN** a section violates a choice, default, grid-kind, or same-axis exclusivity rule
- **THEN** bundle validation rejects the declaration

### Requirement: SDK bundles preserve declared grid choices in JSON

Bundle JSON SHALL preserve `ProgressFilterOptions`, `DefaultProgressFilter`, `SortKeyOptions`,
and `DefaultSortKey` when set. Each sort choice SHALL use `SortKey` and optional `SortCreditRole`
JSON fields. Empty option lists and absent defaults SHALL be omitted.

#### Scenario: Grid choices round trip

- **WHEN** a bundle with grid choices is encoded and then decoded
- **THEN** both lists, their order, and their defaults are preserved

#### Scenario: Bundle with fixed settings round trips

- **WHEN** a bundle with fixed settings and no grid choices is decoded and encoded
- **THEN** the choice fields stay absent and the bundle still validates
