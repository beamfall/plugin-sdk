# package updateplan

`import "github.com/beamfall/plugin-sdk/updateplan"`

Package updateplan resolves already-authenticated plugin package metadata into a deterministic offline install/update plan. It performs no I/O, signature verification, artifact fetching or activation.

## Constants

```go
const (
	// MaxCandidates bounds the total candidate releases accepted by Resolve.
	MaxCandidates = 1024
	// MaxModules bounds candidate and selected dependency-graph modules.
	MaxModules = 128
	// MaxCandidatesPerModule bounds solver fanout for one module.
	MaxCandidatesPerModule = 32
	// MaxSearchSteps bounds deterministic backtracking work.
	MaxSearchSteps = 100_000
	// MaxRequests bounds the roots of one requested plan.
	MaxRequests = 64
	// MaxDependencies bounds direct dependencies declared by one release.
	MaxDependencies = 32
	// MaxPlatforms bounds exact platform declarations on one release.
	MaxPlatforms = 16
	// MaxExtensionSlots bounds typed child slots declared by one parent.
	MaxExtensionSlots = 16
	// MaxPermissions bounds each slot or child permission set.
	MaxPermissions = 32
	// MaxIdentifierBytes bounds identifiers and SemVer strings.
	MaxIdentifierBytes = 128
	// MaxCPUUnits is the absolute parser bound, not a resource grant.
	MaxCPUUnits = 256
	// MaxMemoryBytes is the absolute parser bound, not a resource grant.
	MaxMemoryBytes = int64(1 << 40)
	// MaxScratchBytes is the absolute parser bound, not a resource grant.
	MaxScratchBytes = int64(8 << 40)
	// MaxWallTimeSeconds is the absolute parser bound, not a resource grant.
	MaxWallTimeSeconds = int64(7 * 24 * 60 * 60)
)
```

## Variables

```go
var (
	ErrInvalid    = errors.New("updateplan: invalid metadata")
	ErrNoSolution = errors.New("updateplan: no compatible release set")
	ErrCycle      = errors.New("updateplan: dependency cycle")
	ErrAuthority  = errors.New("updateplan: child authority exceeds parent slot")
	ErrComplexity = errors.New("updateplan: resolution complexity limit exceeded")
)
```

## type Dependency

```go
type Dependency struct {
	ModuleID string
	Range    VersionRange
}
```

Dependency requires one module in an inclusive version range.

## type Entry

```go
type Entry struct {
	Release Release
}
```

Entry is one selected release in dependency-before-dependent order.

## type ExtensionBinding

```go
type ExtensionBinding struct {
	ParentModuleID      string
	SlotID              string
	Interface           string
	InterfaceVersion    string
	RequiredPermissions []string
	RequiredResources   Resources
}
```

ExtensionBinding binds a child to one typed slot in a parent release.

## type ExtensionSlot

```go
type ExtensionSlot struct {
	ID                string
	Interface         string
	APIRange          VersionRange
	PermissionCeiling []string
	ResourceCeiling   Resources
}
```

ExtensionSlot is authority a parent makes available to typed child modules. Core and operator policy can only lower this ceiling.

## type Plan

```go
type Plan struct {
	Target  Target
	Entries []Entry
	SHA256  string
}
```

Plan is an immutable semantic installation intent. SHA256 excludes any network or delivery reference and binds Target plus Entries.

### func Resolve

```go
func Resolve(target Target, requests []Request, candidates []Release) (Plan, error)
```

Resolve returns one deterministic plan or no partial plan on failure.

## type Platform

```go
type Platform struct {
	OS   string
	Arch string
}
```

Platform is one exact native worker build target.

## type Release

```go
type Release struct {
	ModuleID       string
	Version        string
	ArtifactSHA256 string
	Runtime        Runtime
	CoreRange      VersionRange
	SDKRange       VersionRange
	Platforms      []Platform
	Dependencies   []Dependency
	ExtensionSlots []ExtensionSlot
	Parent         *ExtensionBinding
}
```

Release is authenticated, digest-bound package metadata supplied by the caller. Delivery locations are deliberately absent.

## type Request

```go
type Request struct {
	ModuleID string
	Pin      string
}
```

Request asks for one module. Pin is an exact SemVer when non-empty.

## type Resources

```go
type Resources struct {
	CPUUnits        int
	MemoryBytes     int64
	ScratchBytes    int64
	WallTimeSeconds int64
}
```

Resources is an explicit maximum resource envelope.

## type Runtime

```go
type Runtime string
```

Runtime is a package's ADR-0241 execution posture.

```go
const (
	RuntimeDeclarative Runtime = "declarative"
	RuntimeWASM        Runtime = "wasm"
	RuntimeWorker      Runtime = "worker"
)
```

## type Target

```go
type Target struct {
	CoreVersion string
	SDKVersion  string
	OS          string
	Arch        string
}
```

Target is the exact host against which a plan is resolved.

## type VersionRange

```go
type VersionRange struct {
	Floor   string
	Ceiling string
}
```

VersionRange is an inclusive SemVer range.

