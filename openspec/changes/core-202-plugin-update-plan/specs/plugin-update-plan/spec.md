## ADDED Requirements

### Requirement: Update planning is offline and deterministic

The SDK SHALL expose a pure update planner that performs no I/O and accepts only caller-verified,
digest-bound release metadata. Given the same target, requests and candidate set in any order, it
SHALL return the same topologically ordered plan and plan digest or the same failure class.

#### Scenario: Candidate order changes

- **WHEN** a caller supplies the same distinct releases in a different order
- **THEN** the selected releases, activation order and plan digest are identical

### Requirement: Releases match the exact host target

A release SHALL declare an immutable artifact SHA-256, SemVer version, runtime, compatible Core and
SDK ranges and any supported OS/architecture pairs. The planner SHALL reject malformed declarations
and SHALL select only a release compatible with the exact target. Native worker releases SHALL
enumerate at least one platform; portable declarative and WASM releases MAY omit platforms.

#### Scenario: Worker lacks the host architecture

- **WHEN** the only release for a requested worker has no exact host OS/architecture pair
- **THEN** planning fails without selecting another architecture or a delivery reference

### Requirement: Dependency resolution is closed and reproducible

Every dependency SHALL name one module and an inclusive SemVer range. The planner SHALL choose a
single release per module that satisfies the target and all accumulated constraints, prefer an
exact requested pin and otherwise the highest stable compatible release, and reject missing
dependencies, cycles, ambiguous duplicate releases and constraints with no common release.

#### Scenario: Diamond dependencies agree

- **WHEN** two requested modules depend on overlapping ranges of the same module
- **THEN** the planner selects the highest stable release in the intersection exactly once

#### Scenario: Dependency cycle

- **WHEN** dependency edges form a cycle
- **THEN** planning fails and returns no partial plan

### Requirement: Child modules cannot broaden parent authority

A child release MAY bind to one typed extension slot declared by its parent release. The planner
SHALL require the parent in the same plan, an exact slot identifier, a compatible interface SemVer,
required permissions contained by the slot's permission ceiling and resource requirements no
greater than the slot ceiling. A child release SHALL NOT declare extension slots.

#### Scenario: Child asks for an extra permission

- **WHEN** a child requires a permission absent from its parent slot ceiling
- **THEN** planning fails before any artifact is staged or activated

### Requirement: Plans bind semantic installation intent

A successful plan SHALL contain one entry per selected module in dependency-before-dependent order
and a SHA-256 digest over a canonical encoding of the target and every selected module's identity,
version, artifact digest, runtime, dependency constraints and parent-slot binding. Network location
or delivery-reference data SHALL NOT participate in selection or the plan digest.

#### Scenario: Artifact bytes change

- **WHEN** otherwise equal release metadata names a different artifact digest
- **THEN** the plan digest changes

### Requirement: Hostile planning input has explicit bounds

The planner SHALL bound candidate count, module count, candidates per module, requests,
dependencies, platforms, extension slots, permissions, identifier length and backtracking steps.
It SHALL reject a branch that exceeds the module bound without preventing a lower compatible
release from resolving, and SHALL return no partial plan if the global search budget is exhausted.

#### Scenario: Highest release expands beyond the graph bound

- **WHEN** the highest compatible release would require more modules than the declared bound and a
  lower compatible release has a bounded dependency graph
- **THEN** the planner selects the lower release deterministically
