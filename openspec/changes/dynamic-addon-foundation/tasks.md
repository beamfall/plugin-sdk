## 1. Specification

- [x] 1.1 Document bundle validation hardening, SemVer unification, and catalog verification options.

## 2. Implementation

- [x] 2.1 Harden `ValidateBundle` in `bundle_validate.go` and add negative/positive unit tests.
- [x] 2.2 Unify `updateplan` SemVer helpers onto `internal/semver`.
- [x] 2.3 Expand `catalogindex` first-party IDs and add `VerifyOptions` / `ParseAndVerifyWithOptions`.

## 3. Verification

- [x] 3.1 Regenerate SDK reference and LLM documentation (`script/gen-docs.sh`).
- [x] 3.2 Run `gofmt -l .`, `go vet ./...`, and `go test -race ./...` (plus coverage floors).
