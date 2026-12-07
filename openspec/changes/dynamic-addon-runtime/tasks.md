## 1. Specification

- [x] 1.1 Commit `dynamic-addon-runtime` proposal and delta spec in `plugin-sdk`.

## 2. Wave 3A — Rich Scoped Config Schema

- [ ] 2.1 Add `ConfigCondition`, `ConfigScopes()`, `EffectiveConfigScopes()`, `ConfigFieldAllowsScope()`, `ValidateConfigFieldValue()`, and additive `ConfigFieldSpec` fields in `config.go`.
- [ ] 2.2 Validate config constraints and `VisibleWhen` references/cycles in `bundle_validate.go`.
- [ ] 2.3 Add unit tests in `config_test.go` and `bundle_validate_test.go`.

## 3. Wave 5C — Surface Templates & Section Hints

- [ ] 3.1 Add `CardStyles()` and additive `SectionSpec` hints in `layout.go` and validate them in `bundle_validate.go`.
- [ ] 3.2 Implement `surface.go` (`SurfaceSpec`, closed template registry, placement cardinality, anti-markup firewall) and wire `Bundle.Surfaces` into `ValidateBundle`.
- [ ] 3.3 Add unit tests in `surface_test.go` and `layout_test.go`, regenerate docs (`script/gen-docs.sh`), and run `go test -count=1 -race -cover ./...`.
