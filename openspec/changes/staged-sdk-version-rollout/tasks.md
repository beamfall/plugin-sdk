## 1. Build

- [x] 1.1 Add `supportedSDKVersions` and `ProvenSDKVersions` to `compatibility.Entry`
- [x] 1.2 Replace the exact-equality checks in `Verify` with containment checks
- [x] 1.3 Replace the lockstep matrix test with per-row invariants
- [x] 1.4 Add `script/sdk-version-consumers.sh` and its fixture test, run from `script/gate.sh`
- [x] 1.5 Regenerate docs with `script/gen-docs.sh`

## 2. Prove

- [x] 2.1 Two consumers on different SDK versions verify against one matrix
- [x] 2.2 Incompatible consumers and unprovable rows are still rejected
- [x] 2.3 `openspec validate --all --strict` passes
- [ ] 2.4 `script/gate.sh` passes on the landing head

## 3. Close

- [ ] 3.1 Archive this change after landing, before completing the ticket
