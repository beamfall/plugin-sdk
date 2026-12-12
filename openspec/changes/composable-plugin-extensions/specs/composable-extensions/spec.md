## ADDED Requirements

### Requirement: Bundles declare bounded extension points and bindings

The SDK SHALL define `ExtensionPointSpec`, `ExtensionBindingSpec`, and host bounds constants
(`MaxExtensionPoints = 16`, `MaxExtensionChildren = 16`, `MaxExtensionPayloadBytes = 262144`,
`MaxExtensionTimeoutSeconds = 60`, `MaxExtensionConcurrentCalls = 8`,
`MaxExtensionInterfaceLength = 128`). `Bundle` SHALL expose optional `ExtensionPoints` and
`Extends` fields that omit empty values under JSON marshaling and introduce no restricted
ownership/authority field substrings.

#### Scenario: Bundle omits extension fields when unused

- **WHEN** a bundle leaves `ExtensionPoints` and `Extends` unset
- **THEN** JSON marshaling omits both fields and `ValidateBundle` behavior is unchanged

### Requirement: Single-bundle extension declarations fail closed

`ValidateBundle` SHALL enforce depth-1 composition (a bundle with `Extends` SHALL NOT declare
`ExtensionPoints`), disallow self-extension (`ParentPluginID == bundle.ID`), enforce at most
`MaxExtensionPoints` slots, and validate lowercase slug IDs without duplicates.

#### Scenario: Bundle attempts nested extension depth

- **WHEN** a bundle sets both `Extends` and a non-empty `ExtensionPoints` list
- **THEN** `ValidateBundle` rejects the bundle

#### Scenario: Extension point exceeds permission or host bounds

- **WHEN** an `ExtensionPointSpec` declares an undeclared permission, zero `MaxChildren`,
  over-limit `MaxPayloadBytes`, cross-major API bounds, or an invalid `ResourceCeiling`
- **THEN** `ValidateBundle` returns a validation error

### Requirement: Extension interface names and versions are validated

`ValidateBundle` SHALL validate interface names against `^[a-z0-9]+(?:[.-][a-z0-9]+)*$` within
`MaxExtensionInterfaceLength` bytes, and SemVer versions with `APIFloor <= APICeiling` sharing one
major version.

#### Scenario: Malformed interface name

- **WHEN** an extension point declares an interface name outside the allowed pattern or length
- **THEN** `ValidateBundle` returns a validation error

### Requirement: Extension permissions and caps stay within bounds

`ValidateBundle` SHALL require `PermissionCeiling` and `RequestedPermissions` without duplicates
to be subsets of `bundle.Permissions` and `PermissionKinds()`, and require positive caps within the
`MaxExtension*` bounds.

#### Scenario: Undeclared permission in a ceiling

- **WHEN** a `PermissionCeiling` names a permission the bundle does not declare
- **THEN** `ValidateBundle` returns a validation error

### Requirement: Extension display text, fields and resources are validated

`ValidateBundle` SHALL validate `DisplayName`/`Description` with locale rules, validate
`InputFields`/`OutputFields` as unique `ConfigFieldSpec` entries, and validate non-nil
`ResourceCeiling`/`RequiredResources` via `ResourceSpec.Validate()`.

#### Scenario: Duplicate input field

- **WHEN** an extension point declares two `InputFields` with the same ID
- **THEN** `ValidateBundle` returns a validation error


### Requirement: Cross-bundle validation enforces slot compatibility and cycle freedom

`ValidateBundles` SHALL reject any cycle formed by `Extends.ParentPluginID` edges across the bundle
set. When a bundle declares `Extends` and its named parent bundle is present, `ValidateBundles`
SHALL verify that the parent declares the named `ExtensionPointID`, that `Interface` matches
exactly, and that `InterfaceVersion` is within `[APIFloor, APICeiling]` on the same major version.

#### Scenario: Child requests permissions or resources beyond parent slot ceiling

- **WHEN** `ValidateBundles` validates a parent and child where the child requests a permission or
  resource limit above the parent slot's ceiling
- **THEN** `ValidateBundles` fails closed with an authority ceiling error

#### Scenario: Extension bindings form a cycle or exceed slot child limit

- **WHEN** bundles form a cyclic `Extends` graph or more than `slot.MaxChildren` bind to the same
  parent extension point
- **THEN** `ValidateBundles` rejects the bundle set

### Requirement: Cross-bundle validation enforces slot authority ceilings

`ValidateBundles` SHALL verify that `RequestedPermissions` is a subset of the slot's
`PermissionCeiling`, that `RequiredResources` (when set) does not exceed the slot's
`ResourceCeiling` (failing closed if the slot declares none), and that the total children
targeting one `(parent, slot)` does not exceed `slot.MaxChildren`.

#### Scenario: Child exceeds slot child limit

- **WHEN** more than `slot.MaxChildren` bundles bind to one parent extension point
- **THEN** `ValidateBundles` rejects the bundle set
