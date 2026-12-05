## ADDED Requirements

### Requirement: Producer actions declare bounded staged inputs

An `ActionSpec` MAY declare one asynchronous `ProducerSpec`. A producer SHALL declare a versioned,
plugin-owned lowercase-slug job kind, at least one and at most four distinctly named staged-file
inputs, and at least one and at most four distinctly named artifact outputs. Every staged input
SHALL declare a positive maximum byte length no greater than the SDK host ceiling and one to 16
canonical media types.

#### Scenario: Producer action is bounded

- **WHEN** an action declares one staged input with a positive bounded size and canonical media
  types, one output, and both required permissions
- **THEN** bundle validation accepts the descriptor

#### Scenario: Producer tries to receive a path

- **WHEN** a staged input or generated output declares a name containing a path separator or a
  traversal component
- **THEN** validation rejects the descriptor

### Requirement: Producer actions are explicitly high risk

Bundle validation SHALL require a producer action's risk to be `high` and require `plugin-job` and
`publish-artifact` in both the action and bundle permission declarations.

#### Scenario: Producer omits publication permission

- **WHEN** a producer action does not require or declare `publish-artifact`
- **THEN** bundle validation rejects the action

### Requirement: Staged files use opaque capabilities

A `StagedFile` SHALL carry only an input name, opaque read capability, display filename,
canonical media type, exact positive byte length, and lower-case SHA-256 digest. It SHALL NOT carry
a host path, URL, byte payload, credential, or Library identifier. Validation SHALL reject a blank,
malformed, or overlong capability; a path-shaped filename; a non-canonical media type; an invalid
digest; or a size outside the declared host ceiling.

#### Scenario: Host path is disguised as a filename

- **WHEN** a staged file's display filename is absolute or contains `/`, `\\`, `..`, or a NUL
- **THEN** validation rejects the value without echoing its capability

#### Scenario: Valid staged file

- **WHEN** the host supplies a bounded filename, canonical media type, positive size, digest, and
  opaque capability
- **THEN** validation accepts the value without interpreting the capability

### Requirement: Producer jobs are bounded and causation-bound

A `ProducerJob` SHALL have schema version 1, a non-secret Core-issued job ID, the declared
plugin-owned job kind, one to four staged files, a write-only capability confined to the job's
artifact-staging namespace, a non-secret publication-intent digest, a non-empty opaque causation
token, and an optional `ProducerCheckpoint`. Validation SHALL reject duplicate input names, missing
causation, missing staging authority, unknown schema versions, or an invalid checkpoint.

#### Scenario: Interrupted producer resumes

- **WHEN** Core invokes a producer with a previously persisted versioned checkpoint
- **THEN** the worker can interpret its opaque value according to `FormatVersion` without the SDK
  or Core interpreting it

#### Scenario: Causation is omitted

- **WHEN** a producer job has no causation token
- **THEN** validation rejects it before work begins

### Requirement: Producer jobs bind resumable state to one intent

A checkpoint SHALL carry schema version 1, a positive producer-owned format version, a bounded
opaque value, and the job's authenticated binding digest. The Core-owned digest SHALL commit to the
plugin, action, job, ordered source metadata, plan, provider/runtime revision, destination, and
capability expiry. Results and checkpoints with a different digest SHALL fail closed. Publication
bearer authority SHALL remain inside Core and SHALL NOT be serialized to a worker.

#### Scenario: Checkpoint belongs to a different job

- **WHEN** a checkpoint's binding digest differs from its producer job
- **THEN** validation rejects the checkpoint

### Requirement: Producer checkpoints are sensitive

Checkpoints SHALL redact from formatting and logs, expire with their job and staged sources, and be
excluded from plaintext backups and diagnostics or encrypted under the staged-source policy. A host
SHALL treat checkpoint text as worker-controlled source-derived data.

#### Scenario: Checkpoint is logged

- **WHEN** a checkpoint is formatted or passed to structured logging
- **THEN** its opaque value is not disclosed

### Requirement: Resource and provider requirements are explicit

A producer SHALL declare a shape-named provider task class and a `ResourceSpec` containing positive
CPU, memory, scratch-disk, and wall-clock ceilings plus a closed GPU posture (`none`, `optional`, or
`required`). Each value SHALL stay within the SDK host ceilings. The descriptor SHALL NOT grant
network, device, shell, credential, filesystem, or model access.

#### Scenario: Producer requests unbounded memory

- **WHEN** a producer omits its memory ceiling or declares a value above the host ceiling
- **THEN** bundle validation rejects it

### Requirement: Generated artifacts bind bytes and provenance

A `GeneratedArtifact` SHALL carry the Core-issued job ID, declared output name, a non-secret object
ID inside the job's private staging namespace, bounded display filename, canonical media type,
exact positive byte length, lower-case SHA-256 digest, and one to 32 provenance components.
Validation SHALL reject malformed, duplicate, missing, or over-limit fields without echoing
capabilities.

#### Scenario: Artifact bytes differ from the declaration

- **WHEN** Core reads a staged artifact and the bytes do not match its exact size or digest
- **THEN** Core rejects publication

### Requirement: Artifact provenance preserves legal obligations

Each provenance component SHALL carry a lowercase-slug role, name, version, SHA-256 digest, and
canonical SPDX expression. The SDK SHALL share the bounded SPDX grammar used by catalog legal
provenance. A component MAY carry bounded attribution and up to 16 notice filename/digest pairs.
Core SHALL retain the referenced license, model-card, dataset-card, NOTICE, or attribution bytes in
a provenance record keyed by component digest.

#### Scenario: Provenance uses an ambiguous license assertion

- **WHEN** a component declares `NONE`, `NOASSERTION`, a malformed expression, or non-canonical SPDX
- **THEN** validation rejects the artifact

### Requirement: Producer results bind artifacts to one job

A `ProducerResult` SHALL carry schema version 1, the exact Core-issued job ID, publication-intent
digest and job-binding digest, plus one to four distinct generated artifacts carrying that same job
ID. Validation SHALL reject a result bound to a different job, intent or binding before Core reads
or publishes any artifact.

#### Scenario: Result names a different publication intent

- **WHEN** a producer returns valid artifacts but echoes a job ID, intent digest or binding digest
  other than its job's Core-issued values
- **THEN** validation rejects the whole result before publication

### Requirement: Publication is a narrow high-risk permission

The closed Integration Plugin permission vocabulary SHALL include `publish-artifact`. Its
host-owned policy SHALL mark it high risk and describe only an audited request for Core to validate
and atomically publish a generated artifact after matching the job's non-secret publication intent
to Core's retained destination authority. The
permission SHALL NOT imply raw filesystem, ingest, catalog, database, or Library access.

#### Scenario: Plugin softens publication warning

- **WHEN** a bundle replaces the host-owned `publish-artifact` label, description, or high-risk
  classification
- **THEN** bundle validation rejects it
