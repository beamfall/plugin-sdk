## ADDED Requirements

### Requirement: Rich Scoped Config Schema and Validation

`ConfigFieldSpec` SHALL support optional `Description`, `Group`, `Scopes` (closed vocabulary: `server`, `library`, `profile`; default `["server"]`), `Advanced`, `Min`, `Max`, `Pattern` (RE2, `len <= 256`), `MaxLength` (`1..4096`), and `VisibleWhen` (`ConfigCondition`).

#### Scenario: Invalid config constraint or visibility cycle is rejected

- **WHEN** a bundle declares `Min > Max`, `Pattern` on a non-text field, unknown `Scopes`, or a self/cyclic `VisibleWhen` reference
- **THEN** `ValidateBundle` rejects the bundle

#### Scenario: ValidateConfigFieldValue enforces runtime constraints

- **WHEN** `ValidateConfigFieldValue` validates a candidate value against a `ConfigFieldSpec`
- **THEN** it checks type syntax, required non-empty constraint, `Options` membership, inclusive `Min`/`Max` bounds, UTF-8 rune `MaxLength`, and RE2 `Pattern`

### Requirement: Declarative Surface Templates and Section Presentation Hints

`SectionSpec` SHALL support optional `Subtitle`, `CardStyle` (`CardStyles()`), `Limit` (`0..100`), and `HideWhenEmpty`. `Bundle` SHALL support optional `Surfaces []SurfaceSpec` referencing fixed versioned templates in `SurfaceTemplateDefinitions()`, bounded slots, and closed presentation vocabularies.

#### Scenario: Markup or unknown template is rejected

- **WHEN** a surface references an unknown template, violates placement cardinality, exceeds slot bounds, or includes HTML/script markup in localized copy
- **THEN** `ValidateBundle` rejects the bundle
