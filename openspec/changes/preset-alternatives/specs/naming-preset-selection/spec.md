# naming-preset-selection Specification

## ADDED Requirements

### Requirement: A preset may list alternatives

A preset MAY list alternative preset IDs of the same spec. Selection SHALL try
each alternative in order, its own alternatives first, and the preset itself
last. Bundle validation SHALL reject an unknown ID, a repeated ID, a
self-reference and a cycle.

#### Scenario: An alternative fits

- **WHEN** an alternative applies to an item and renders with nothing missing
- **THEN** selection returns that alternative's path

#### Scenario: A cycle

- **WHEN** two presets list each other as alternatives
- **THEN** bundle validation rejects the bundle

### Requirement: A preset may state what it applies to

A preset MAY require declared media field values. Selection SHALL pass over a
preset whose required values the item does not hold exactly; an empty required
value SHALL match only an absent or empty field.

#### Scenario: Nothing applies

- **WHEN** no candidate both applies to an item and renders with nothing missing
- **THEN** selection reports that the item has no name
