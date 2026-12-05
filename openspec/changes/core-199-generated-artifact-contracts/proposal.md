# Capability-safe generated artifact contracts

Ticket: CORE-199 (`queue:core:main`).
Status: proposed.

## Why

Plugin actions accept only scalar configuration fields today. A producer that transforms an
operator-supplied file into new Media would therefore need a host path, an unbounded byte payload,
or a broad filesystem grant. The Integration Host job seam also has no SDK-owned description of
its input, checkpoint, resource envelope, causation lineage, or output artifact. Those omissions
make document-to-audio generation unsafe to expose and impossible for clients to describe
consistently.

## What Changes

- Add an optional `Producer` descriptor to `ActionSpec`. It declares one asynchronous,
  plugin-owned job kind, its staged-file inputs, resource ceiling, provider task class, and
  generated artifact outputs.
- Add bounded staged-file invocation values. The worker receives an opaque, expiring read
  capability and authenticated metadata, never a host path.
- Add a versioned opaque checkpoint and causation token to a generic producer job invocation.
- Add generated-artifact results that bind a job-private staged object to its declared media type,
  exact byte length, SHA-256 digest, provenance, non-secret job identity, and Core-issued binding
  digest. The worker receives a write-only artifact-staging capability; destination publication
  authority remains server-side.
- Add `publish-artifact` to the Integration Plugin permission vocabulary. It is high risk and is
  only a request for Core to validate and atomically publish a completed artifact; it is not file,
  ingest, database, or Library access.

## Non-goals

- Implementing Core staging, job persistence, worker transport, parser confinement, model
  admission, publication, or cleanup. Core owns those seams under CORE-199.
- Adding audiobook-, document-, speech-, model-, Library-, or filesystem-specific SDK vocabulary.
- Activating the existing dormant `plugin-job`, ingest, or file-mutation Host API dependencies.
- Carrying file bytes, host paths, credentials, provider configuration, or executable code in a
  bundle manifest.
- Defining automation semantics. These producer actions remain operator-initiated until a later
  contract declares idempotency, retry, commitment, and disable/uninstall behavior.

## Failure modes

- Unknown schema versions, blank or malformed capabilities, invalid digests or media types,
  oversized strings, zero or over-limit sizes, and resource values outside host ceilings fail
  closed.
- A producer action that omits `plugin-job` or `publish-artifact`, refers to an undeclared
  permission, is not high risk, duplicates input/output names, or declares no input/output is
  rejected by bundle validation.
- A generated artifact whose result does not match one of the producer's declared output media
  types is rejected by the host before publication.
- The SDK validates descriptor shape only. A host that has not implemented the capability methods
  keeps them unavailable even if the bundle declares the permission.

## Acceptance evidence

- Unit tests cover valid descriptors and invocations plus malformed capabilities, path-shaped
  names, digest/media-type ambiguity, duplicate declarations, size/resource boundaries,
  checkpoint/version errors, causation omission, and undeclared permissions.
- JSON round-trip tests pin the wire field names without logging or interpreting opaque tokens.
- Generated SDK reference docs and the strict OpenSpec validator are current.
- `script/gate.sh` passes on the lane head.

## Rollback

Revert the additive SDK fields, types, permission vocabulary, docs, and tests. Bundles that declare
the new producer descriptor or permission then fail closed on older SDKs; bundles that do not use
them remain unchanged.
