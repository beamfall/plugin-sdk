## ADDED Requirements

### Requirement: Producer actions declare bounded staged inputs

An `ActionSpec` MAY declare one asynchronous `ProducerSpec`. A producer SHALL declare a versioned,
plugin-owned lowercase-slug job kind, at least one and at most four distinctly named staged-file
inputs, and at least one and at most four distinctly named artifact outputs. Every staged input
SHALL declare a positive maximum byte length no greater than the SDK host ceiling and one to 16
canonical media types. Bundle validation SHALL require `plugin-job` and `publish-artifact` in the
action's required permissions and in the bundle's permission declarations.

#### Scenario: Producer action is bounded

- **WHEN** an action declares one staged input with a positive bounded size and canonical media
  types, one output, and both required permissions
- **THEN** bundle validation accepts the descriptor

#### Scenario: Producer tries to receive a path

- **WHEN** a staged input or generated output declares a name containing a path separator or a
  traversal component
- **THEN** validation rejects the descriptor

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

### Requirement: Producer jobs are resumable and causation-bound

A `ProducerJob` SHALL have schema version 1, the declared plugin-owned job kind, one to four staged
files, an opaque publication-sink capability, a non-empty opaque causation token, and an optional
`ProducerCheckpoint`. A checkpoint SHALL have schema version 1, a positive producer-owned format
version, and a bounded opaque value. Validation SHALL reject duplicate input names, missing
causation, missing publication authority, unknown schema versions, or an invalid checkpoint.

#### Scenario: Interrupted producer resumes

- **WHEN** Core invokes a producer with a previously persisted versioned checkpoint
- **THEN** the worker can interpret its opaque value according to `FormatVersion` without the SDK
  or Core interpreting it

#### Scenario: Causation is omitted

- **WHEN** a producer job has no causation token
- **THEN** validation rejects it before work begins

### Requirement: Resource and provider requirements are explicit

A producer SHALL declare a shape-named provider task class and a `ResourceSpec` containing positive
CPU, memory, scratch-disk, and wall-clock ceilings plus a closed GPU posture (`none`, `optional`, or
`required`). Each value SHALL stay within the SDK host ceilings. The descriptor SHALL NOT grant
network, device, shell, credential, filesystem, or model access.

#### Scenario: Producer requests unbounded memory

- **WHEN** a producer omits its memory ceiling or declares a value above the host ceiling
- **THEN** bundle validation rejects it

### Requirement: Generated artifacts bind bytes and provenance

A `GeneratedArtifact` SHALL carry the declared output name, opaque read capability, bounded display
filename, canonical media type, exact positive byte length, lower-case SHA-256 digest, and one to
32 provenance components. Each component SHALL identify a lowercase-slug role, component name,
version, lower-case SHA-256 digest, and SPDX license expression. Validation SHALL reject malformed,
duplicate, missing, or over-limit fields without echoing capabilities.

#### Scenario: Artifact bytes differ from the declaration

- **WHEN** Core reads an artifact capability and the bytes do not match its exact size or digest
- **THEN** Core rejects publication (host enforcement; the SDK preserves the authenticated
  declaration)

### Requirement: Publication is a narrow high-risk permission

The closed Integration Plugin permission vocabulary SHALL include `publish-artifact`. Its
host-owned policy SHALL mark it high risk and describe only an audited request for Core to validate
and atomically publish a generated artifact through the job's opaque sink capability. The
permission SHALL NOT imply raw filesystem, ingest, catalog, database, or Library access.

#### Scenario: Plugin softens publication warning

- **WHEN** a bundle replaces the host-owned `publish-artifact` label, description, or high-risk
  classification
- **THEN** bundle validation rejects it
