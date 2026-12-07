## 1. Specification

- [x] 1.1 Specify host bounds, `ExtensionPointSpec`, `ExtensionBindingSpec`, and `Bundle` fields.
- [x] 1.2 Specify single-bundle and cross-bundle fail-closed validation invariants.

## 2. Implementation

- [x] 2.1 Add `extensions.go` with exported bounds constants and extension spec structs.
- [x] 2.2 Add `ExtensionPoints` and `Extends` fields (`json:",omitempty"`) to `Bundle` in `bundle.go`.
- [x] 2.3 Wire single-bundle and cross-bundle extension validation into `ValidateBundle` and `ValidateBundles` in `bundle_validate.go`.
- [x] 2.4 Add comprehensive unit tests in `extensions_test.go`.

## 3. Verification

- [x] 3.1 Regenerate SDK reference docs (`docs/reference/sdk.md`, `llms.txt`, `llms-full.txt`).
- [x] 3.2 Run formatting, vet, unit/race tests, and coverage checks (`>= 80%` on root package).
- [ ] 3.3 Run `script/gate.sh` and verify CI workflows (`conformance.yml`, `test-depth.yml`).

## 4. Close

- [ ] 4.1 Archive this change after landing, before completing the follow-on Core integration ticket.
