## 1. Implementation

- [x] 1.1 Vendor the core Player Spec contract files with a provenance note.
- [x] 1.2 Add the `PlayerSpec` types, closed vocabularies, `Bundle.PlayerSpecs` and validation.
- [x] 1.3 Add the negative corpus to `RunBundleConformance`.
- [x] 1.4 Set `Version` to 0.7.0, record the changelog and compatibility notes and regenerate docs.

## 2. Verification

- [x] 2.1 Every resolution vector produces exactly the expected accepted ids and diagnostics.
- [x] 2.2 Contract tests tie every vocabulary, bound and field set to the vendored schema.
- [x] 2.3 A bundle without Player Specs validates and serializes unchanged.
- [x] 2.4 Validate the OpenSpec change in strict mode.
- [ ] 2.5 Archive this change after landing.
