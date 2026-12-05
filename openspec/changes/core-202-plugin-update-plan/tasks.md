## 1. Specification

- [x] 1.1 Specify deterministic offline update/dependency planning and typed child-slot authority.
- [x] 1.2 Record how the planner fits the existing catalog, inventory and ADR-0241 `.bfp` lifecycle.
- [x] 1.3 Record the declarative host-template model and its boundary from update planning.

## 2. Implementation

- [x] 2.1 Add bounded target, release, dependency, extension-slot and authority types.
- [x] 2.2 Add fail-closed deterministic resolution, cycle detection and canonical plan hashing.
- [x] 2.3 Add unit, mutation and fuzz coverage.

## 3. Verification

- [x] 3.1 Run focused tests and static checks.
- [x] 3.2 Regenerate SDK reference and LLM documentation.
- [x] 3.3 Run strict OpenSpec validation.
- [ ] 3.4 Run the repository gate.

## 4. Close

- [ ] 4.1 Archive this change after landing, before completing CORE-202.

The typed client-surface contract is intentionally a later additive SDK slice. It requires template
registry ownership, cross-client conformance fixtures and an ADR/API review before adding fields to
`LayoutSpec` or introducing a parallel surface declaration. `updateplan` relies on exact Core/SDK
compatibility and does not interpret presentation metadata.
