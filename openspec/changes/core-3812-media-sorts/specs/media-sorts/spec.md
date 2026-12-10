## ADDED Requirements

### Requirement: Bundles may declare named multi-field Media sorts

A bundle SHALL be able to declare `MediaSorts`, each a `MediaSortSpec` with a lowercase slug `Name`
unique among the bundle's media sorts and Media fields, a `Label` locale map carrying an `en` entry,
and 1 to `MaxMediaSortFields` distinct `Fields`, each naming a declared Media field that is Sortable
and of type text. `ValidateBundle` SHALL reject any other shape.

#### Scenario: Disc order is accepted

- **WHEN** a bundle declares Sortable text Media fields brand, disc-id and track and a media sort
  `disc-order` labelled "Disc order" over brand, disc-id, track
- **THEN** bundle validation accepts it

#### Scenario: A key that is not Sortable text is rejected

- **WHEN** a media sort lists a field that is undeclared, not Sortable, or not text
- **THEN** bundle validation rejects the bundle

#### Scenario: Malformed sort declarations are rejected

- **WHEN** a media sort has a non-slug or duplicate name, a name equal to a Media field's, no label,
  no fields, more than `MaxMediaSortFields` fields, or a field listed twice
- **THEN** bundle validation rejects the bundle
