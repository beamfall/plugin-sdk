# Design: signed plugin updates and typed child extensions

## Existing system inventory

This change extends the current architecture; it does not introduce a second
loader or trust path.

| Surface | Evidence | Present behavior | Remaining gap |
| --- | --- | --- | --- |
| SDK catalog | `catalogindex/catalogindex.go` | Schema 2 signs one complete index, its monotonic sequence, policy digest, legal metadata, artifact SHA-256 and opaque delivery reference against caller-supplied Ed25519 roots. | One entry per plugin ID; no expiry, Core/platform/runtime/dependency data, release history or typed child metadata. One registry signature is sufficient. |
| Core catalog consumer | Core `internal/plugin/catalog.go` | Fetches one constant URL with redirects disabled, verifies before caching, rejects a sequence below the cached sequence and can continue from a stale verified cache. | No caller outside tests constructs `CatalogConsumer`; equal/current signed metadata can be replayed indefinitely and a fresh install has no trusted minimum sequence or expiry. |
| Core inventory | Core `internal/plugin/inventory.go` | Verifies artifact identity/trust, stages declarative bundles to `staged.json`, atomically promotes to `last-good.json`, retains SDK-incompatible entries and keeps prior state on failure. | `Inventory.Stage` has no CLI/Console update orchestration and accepts one bundle at a time rather than one closed dependency plan. |
| Runtime lifecycle | Binding ADR-0241 D1-D5 | Defines one `.bfp` envelope and declarative/WASM/worker runtimes, restart-apply, last-good/crash rollback, lazy activation, runtime confinement and revocation behavior. | ADR implementation status is proposed. Child extension slots and independently versioned child packages are not specified. |
| Minimal server profile | ADR-0241 D3 and Core `cmd/beamfall/bundles.go`, `hooks_*.go` | ADR requires bundled offline `.bfp` packages and eventual removal of static imports. | First-party bundles and hook glue remain compiled into Core, so an actually lightweight profile is not yet possible. |
| Cloud publisher | Cloud `internal/registry/catalog.go` and `cmd/gen-catalog-index` | Mirrors SDK schema 2, deterministically signs the whole static artifact, advances sequence and verifies exact output before publication. | Cannot publish multiple compatible releases or target/dependency/extension metadata; no delegated/threshold update roles or freshness metadata. |

The current single signed index already prevents an attacker from mixing entries
between two index snapshots without forging a signature, and artifact digests
bind delivered bytes. Sequence persistence prevents rollback after a newer
snapshot has been cached. Those properties must be retained when the catalog is
split or expanded.

## Placement of this slice

`updateplan.Resolve` sits after catalog/root/signature/revocation verification
and before artifact delivery or `Inventory.Stage`:

1. Cloud publishes authenticated, immutable release metadata.
2. Core verifies the metadata against release-pinned trust roots and durable
   anti-rollback state.
3. Core projects verified release records into `updateplan.Release` and resolves
   requests entirely offline.
4. Core fetches every artifact by immutable digest, verifies bytes and package
   trust, then stages the complete plan transactionally.
5. ADR-0241 preflight, restart-apply/lazy activation and last-good rollback remain
   authoritative.

The planner therefore contains no URL, signature, filesystem, network or
activation API. This keeps a compromised delivery service from influencing
selection through response ordering or alternate URLs, but it does not make
unverified metadata safe.

## Required catalog evolution

A later schema must support several releases per module and bind each release's
Core range, SDK range, runtime, exact worker platforms, dependency ranges,
artifact digest and optional parent-slot binding. Unknown fields remain
fail-closed for each schema version. Child slot names are typed interface names,
not executable entrypoints.

Before Core consumes that schema, the catalog protocol needs TUF-style update
defenses:

- versioned, release-pinned root metadata with a threshold of independent root
  keys and an explicit old-root/new-root rotation ceremony;
- short-lived timestamp metadata that binds the exact snapshot version, hash
  and size, so replay eventually becomes a visible freeze failure;
- snapshot metadata that binds the exact targets metadata versions, hashes and
  sizes, preserving mix-and-match resistance if metadata is split;
- monotonically persisted root, timestamp, snapshot and targets versions, plus
  immutable digest/version-addressed target names;
- key IDs, thresholds and expiries covered by signatures; revoked signing keys
  and artifact digests distributed through the existing signed revocation path;
- an offline rule: expiry blocks discovery or activation of unseen updates but
  never disables an already verified `last-good` installation. The UI reports
  stale update metadata distinctly from plugin health.

Root rotation must never be authorized only by a newly introduced key. A client
updates roots one version at a time, requiring the old threshold and the new
threshold. Recovery from a lost threshold is a server-release trust-root update,
not an update-service override.

## Typed child authority

A parent release declares a bounded slot: slot ID, interface name and API range,
permission ceiling and resource ceiling. A child declares one parent/slot,
interface version and requested authority. Planning requires the exact parent in
the same closed plan and rejects an absent slot, wrong interface/API, permission
superset or resource increase. Children cannot declare slots, so authority and
resolution depth are bounded.

This is metadata validation, not code composition. A parent cannot load child Go
code into its own process. Any executable child still uses ADR-0241's WASM or
isolated-worker runtime, Core intersects requested authority with operator
policy, and revocation can halt the child independently. A dependency edge
requires a package to be present but grants no activation, communication or
permission inheritance; those remain separate Core policy decisions. Wiring
child packages into activation requires a binding ADR-0241 amendment and
ABI/contract entries; this change deliberately stops before that governance
boundary.

## Determinism and hostile-input bounds

The resolver normalizes copies of input metadata, sorts candidates by SemVer and
IDs, rejects SemVer-precedence ambiguity, uses bounded backtracking for shared
dependency constraints, and topologically orders the selected graph. Candidate,
module, dependency, platform, slot, permission, string and search-step limits
bound CPU and memory use. A canonical length-prefixed encoding binds the exact
target and selected semantic metadata into the plan SHA-256.

Prereleases require an exact request pin. Native workers require an exact
OS/architecture match. Delivery references are intentionally absent from both
selection and hashing.

## Follow-on implementation order

1. Land and fuzz the pure planner without wiring it to catalog or activation.
2. Amend ADR-0241 for typed child packages and transactional multi-package
   staging; register the child ABI/contracts before executable support.
3. Specify and ship the threshold/freshness catalog schema in SDK and Cloud,
   including rotation, expiry, revocation and rollback conformance vectors.
4. Add Core projection/orchestration and Console/CLI approval surfaces. Download
   to a bounded temporary area, verify every digest/trust envelope, then stage
   the complete plan or nothing.
5. Complete ADR-0241 package/runtime waves and remove static plugin imports only
   after its parity, packaging and independent-audit gates pass. A minimal
   profile then ships Core plus only operator-selected `.bfp` packages.
