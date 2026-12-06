## 1. SDK contract

- [x] Add bounded `PeerBindingID` and origin-form `RequestTarget` fields to `LiveOrigin`.
- [x] Require exactly one public-URL or bound-peer route and retain header validation/redaction.
- [x] Reject hostile request-target and binding-ID shapes with table and fuzz tests.
- [x] Regenerate SDK reference and LLM documentation.

## 2. Validation

- [x] Run focused tests, fuzz smoke, `go test ./...` and Corvint affected selection.
- [ ] Run the complete
  `script/gate.sh`.
- [ ] Keep the pull request draft until independent security review.

## 3. Blocking follow-up

- [ ] Core #247 implements enrollment, scoped binding lookup, actual-socket peer/device identity
  verification, revocation and hostile integration tests.
- [ ] Do not wire a tuner plugin until Core #247 demonstrates stream-time identity rather than
  trusting a discovery response or peer IP alone.
