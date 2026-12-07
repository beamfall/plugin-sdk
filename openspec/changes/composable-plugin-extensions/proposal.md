# Declare composable plugin extension points and bindings on Bundle

Ticket: CORE-202 (`queue:core:main`, Bundle extension declaration slice).
Status: proposed.

## Why

`updateplan` already resolves typed child extensions against parent slot ceilings during offline
install/update planning, and `Bundle` carries declarative plugins' schemas, actions, permissions,
and producers. However, `Bundle` itself has no declarative fields for a parent plugin to expose
typed extension points or for a child plugin to bind to a parent extension point, nor does
`ValidateBundle` or `ValidateBundles` enforce depth-1 composition, SemVer range bounds,
permission ceilings, resource ceilings, payload/concurrency/timeout caps, or cycle freedom at
manifest load time.

## What Changes

- Add host bounds constants (`MaxExtensionPoints`, `MaxExtensionChildren`,
  `MaxExtensionPayloadBytes`, `MaxExtensionTimeoutSeconds`, `MaxExtensionConcurrentCalls`,
  `MaxExtensionInterfaceLength`) and `ExtensionPointSpec` / `ExtensionBindingSpec` types in
  `extensions.go`.
- Add optional `ExtensionPoints` and `Extends` fields to `Bundle` (`bundle.go`).
- Wire fail-closed single-bundle validation into `ValidateBundle` (`bundle_validate.go`): depth-1
  composition (a bundle declaring `Extends` must not declare `ExtensionPoints`), no self-extension,
  lowercase slug IDs, interface naming and byte length checks, SemVer `APIFloor <= APICeiling`
  sharing one major version, permission subsets against `bundle.Permissions` and `PermissionKinds()`,
  no duplicate IDs or permissions, positive bounded caps, `ConfigFieldSpec` and `LocaleString`
  validation, and `ResourceSpec.Validate()` checks.
- Wire fail-closed cross-bundle validation into `ValidateBundles` (`bundle_validate.go`): cycle
  detection across `Extends` edges, and when a parent bundle is present in the set, slot
  existence, exact interface equality, `InterfaceVersion` containment in `[APIFloor, APICeiling]`,
  `RequestedPermissions` subset of slot `PermissionCeiling`, `RequiredResources` within slot
  `ResourceCeiling`, and child count per `(parent, slot)` within `MaxChildren`.
- Add unit tests in `extensions_test.go` covering happy paths, boundary conditions, every
  single-bundle validation failure, and cross-bundle compatibility, ceiling, child-limit, and cycle
  rejections.

## Non-goals

- Changing `Version` (`0.5.1`) or modifying `updateplan`, `catalogindex`, or first-party plugin
  bundles.
- Implementing Core runtime dispatch, IPC payload framing, worker execution, or operator approval
  persistence for extensions.
- Allowing multi-level extension chains (depth > 1) or widening bundle permission grants beyond
  operator-approved `bundle.Permissions`.

## Failure modes

- A bundle declaring both `Extends` and `ExtensionPoints` (depth > 1) or extending itself fails
  `ValidateBundle`.
- Malformed slugs, invalid or overlong interface identifiers, invalid or cross-major SemVer ranges,
  undeclared or duplicate permissions, zero/negative/over-ceiling bounds, invalid config fields or
  locale maps, or invalid `ResourceSpec` ceilings fail `ValidateBundle`.
- In `ValidateBundles`, extension cycles fail closed; when the parent bundle is present, missing
  slot IDs, mismatched interfaces, out-of-range interface versions, permission or resource
  escalations, or exceeding `MaxChildren` fail closed.

## Acceptance evidence

- Unit tests in `extensions_test.go` cover every single-bundle and cross-bundle validation rule,
  including JSON omission behavior (`omitempty`) and boundary values.
- Generated SDK reference docs (`docs/reference/sdk.md`, `llms.txt`, `llms-full.txt`) are
  regenerated and match `script/gen-docs.sh`.
- `gofmt`, `go vet`, `go test`, race detector, coverage floor (`>= 80%` on root package),
  `golangci-lint`, and CI workflows pass with zero annotations.

## Rollback

Revert the additive `ExtensionPoints` and `Extends` fields on `Bundle`, remove `extensions.go` and
`extensions_test.go`, remove the extension checks from `ValidateBundle` and `ValidateBundles`, and
regenerate docs. Bundles that do not declare extensions are unaffected.
