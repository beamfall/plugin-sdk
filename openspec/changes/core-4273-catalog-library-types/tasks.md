## 1. Build

- [x] 1.1 Extract `sdk.ValidateLibraryTypeListings` from bundle library type validation
- [x] 1.2 Add `Entry.LibraryTypes`, `LibraryTypeEntry`, `LibraryTypesFromBundle` and schema version 3 with v2 compatibility
- [x] 1.3 Record it in the changelog, README and registry admission runbook; regenerate docs with `script/gen-docs.sh`

## 2. Prove

- [x] 2.1 v3 and v2 fixture vectors, mutation, signature-coverage and projection tests pass
- [x] 2.2 `openspec validate --all --strict` passes
- [ ] 2.3 Archive this change once CORE-4273 lands in core, before completing the ticket
