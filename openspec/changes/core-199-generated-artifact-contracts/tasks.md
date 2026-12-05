## 1. Specification

- [x] 1.1 Specify capability-safe staged input, producer job, resource, artifact and publication contracts for CORE-199.
- [ ] 1.2 Record the additive public API and compatibility impact in hand-authored docs and changelog.

## 2. Implementation

- [ ] 2.1 Add producer descriptors and fail-closed bundle validation.
- [ ] 2.2 Add staged-file, checkpoint, job, resource and artifact runtime values with bounded validation.
- [ ] 2.3 Add the host-owned `publish-artifact` permission policy.

## 3. Verification

- [ ] 3.1 Add boundary, adversarial and JSON wire tests.
- [ ] 3.2 Regenerate reference documentation and language-model indexes.
- [ ] 3.3 Run `openspec validate --all --strict`.
- [ ] 3.4 Run `script/gate.sh`.
- [ ] 3.5 Archive this change after landing.
