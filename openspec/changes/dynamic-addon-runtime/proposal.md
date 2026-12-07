# Rich Scoped Config Schema & Declarative Surface Templates

Status: in-progress.

## Why

Moving Beamfall toward a modular core-plus-addons architecture requires plugins to declare:
1. Rich, scoped configuration schemas (`server`, `library`, `profile`) with numeric/text bounds (`Min`, `Max`, `Pattern`, `MaxLength`), conditional visibility (`VisibleWhen`), descriptions, groups, and an explicit host-side value validator (`ValidateConfigFieldValue`).
2. Bounded, versioned declarative `SurfaceSpec` template bindings (aligned with `core-204-surface-template-contract`) and additive `SectionSpec` presentation hints (`Subtitle`, `CardStyle`, `Limit`, `HideWhenEmpty`) without admitting HTML, script, CSS, or executable views.

## What Changes

- Add `ConfigCondition`, `ConfigScopes()`, `EffectiveConfigScopes()`, `ConfigFieldAllowsScope()`, `ValidateConfigFieldValue()`, and additive metadata fields on `ConfigFieldSpec` in `config.go`.
- Enforce field constraints and cycle-free `VisibleWhen` references across `ConfigFields` and `ActionSpec.InputFields` in `bundle_validate.go`.
- Add `CardStyles()` and additive `Subtitle`, `CardStyle`, `Limit`, and `HideWhenEmpty` fields on `SectionSpec` in `layout.go`.
- Add `surface.go` defining closed surface vocabularies (`SurfacePlacements`, `SurfaceBindingKinds`, `SurfaceDensities`, `SurfaceEmphases`, `SurfaceTemplateDefinitions`), `SurfaceSpec` / `SurfaceSlotBinding` / `SurfacePresentation`, and fail-closed `ValidateSurfaceSpecs` (including an anti-markup firewall on all localized copy).
- Add optional `Surfaces []SurfaceSpec` on `Bundle` and invoke `ValidateSurfaceSpecs` + `SectionSpec` hint validation in `ValidateBundle`.

## Non-goals

- Breaking JSON serialization of existing bundles (all new fields use `omitempty` and preserve existing defaults).
- Executing or interpreting plugin-supplied templates, styles, URLs, or UI scripts.

## Acceptance evidence

- Unit tests cover config validation, scope rules, `VisibleWhen` cycle detection, `SectionSpec` hints, surface template bounds, placement multiplicity caps, and anti-markup rejection.
- `script/gen-docs.sh`, `gofmt -l .`, `go vet ./...`, and `go test -count=1 -race -cover ./...` pass.

## Rollback

Revert the commits on `feat/dynamic-addon-system` in `plugin-sdk`.
