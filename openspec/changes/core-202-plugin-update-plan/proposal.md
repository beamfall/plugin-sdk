# Plan compatible plugin updates and child modules offline

Ticket: CORE-202 (`queue:core:main`).
Status: proposed.

## Why

Beamfall already verifies a signed catalog, stages declarative bundles, retains a last-known-good
inventory and has a ratified `.bfp` runtime design. What it cannot yet do is turn a set of already
verified package releases into one deterministic install/update plan. Catalog entries currently
carry one release per plugin and only an SDK range; they do not express Core, platform, runtime,
dependency or parent-extension compatibility.

Planning must be a pure offline operation. The update service supplies signed metadata and opaque
delivery references, but it must never choose what a server activates. A compromised service must
not be able to introduce an incompatible dependency, broaden a child module's authority, or make
resolution depend on response ordering.

## What Changes

- Add an `updateplan` package whose input is metadata that a caller has already authenticated and
  digest-bound. It performs no I/O, download, signature verification or activation.
- Describe package releases with exact Core and SDK ranges, supported OS/architecture pairs,
  runtime kind, immutable artifact digest, dependencies and optional typed parent-slot binding.
- Resolve requested modules and their transitive dependencies deterministically, preferring an
  explicit pin and otherwise the highest compatible stable SemVer release.
- Reject cycles, duplicate or ambiguous releases, missing dependencies, incompatible targets,
  dependency constraints without a common release and any child module whose interface version,
  permission needs or resource ceilings exceed its parent's declared slot.
- Return a topologically ordered immutable plan plus a digest over its canonical semantic fields.
  The host still stages, authorizes and activates every artifact atomically under its own policy.

## Non-goals

- Changing catalog schema 2, fetching artifacts or trusting unsigned metadata.
- Implementing `.bfp` parsing, WASM/worker loading, hot reload, Console/API surfaces or activation.
- Defining plugin-specific interfaces or allowing a child to add arbitrary native code to a
  parent process. Slot/interface names are declarations; the ratified `.bfp` runtime policy remains
  the only executable path.
- Replacing operator approval. The planner proves that requested child authority is within a slot;
  Core must additionally intersect it with server policy and the operator-approved envelope.
- Opening public third-party executable admission before ADR-0241's audit and bus-factor gates.

## Security properties

- Candidate ordering and duplicate input order cannot affect the result.
- Every planned artifact is named by a lowercase SHA-256 digest; delivery references and network
  locations are outside the planner and outside the plan digest.
- Child authority is non-escalating: required permissions are a subset of the parent slot and CPU,
  memory, scratch disk and wall-time limits do not exceed it. A child cannot itself declare slots.
- Platform matching is exact; an empty platform list means portable declarative/WASM metadata, not
  "run any native binary". Native worker candidates must enumerate supported targets.
- Unknown runtimes, duplicate modules/versions, prereleases selected without an exact pin, and
  malformed or overlong fields fail closed.

## Acceptance evidence

- Unit tests cover deterministic resolution, pins, stable-over-prerelease selection, diamonds,
  cycles, unsatisfied constraints, platform filtering, duplicate releases and child authority.
- A fuzz target proves the planner never panics and returns the same result after candidate-order
  permutation.
- Strict OpenSpec and the repository gate pass before landing.

## Rollback

Remove the additive `updateplan` package. Existing bundle, catalog and Core inventory behavior is
unchanged because this slice is not wired into activation.
