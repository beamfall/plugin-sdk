## 1. Contract

- [x] 1.1 Specify the minimal provider-neutral client and secret-blind boundary
- [x] 1.2 Add the exported interface and contract tests
- [x] 1.3 Regenerate SDK reference documentation

## 2. Verification

- [ ] 2.1 Run focused tests, formatting, vet and strict OpenSpec validation
- [ ] 2.2 Run the full SDK gate and downstream conformance when a build slot is available
- [ ] 2.3 Obtain independent API and security review

## 3. Coordinated release

- [ ] 3.1 Repair main's source/version identity mismatch without moving or recreating immutable
  `v0.5.0`
- [ ] 3.2 Set the next unused SDK identity after review (expected `v0.5.1`, after remote tag check)
- [ ] 3.3 Publish that new immutable tag only after the candidate gate passes
- [ ] 3.4 Replace structural consumer seams with the tagged SDK interface, Core compile assertion
  and exact Core/Live TV pins
