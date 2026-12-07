package sdk

// Host bounds for composable plugin extension declarations. Core and operator
// policy may impose lower ceilings per server or plugin.
const (
	// MaxExtensionPoints caps the extension points one Bundle may declare.
	MaxExtensionPoints = 16
	// MaxExtensionChildren caps active children bound to one extension point.
	MaxExtensionChildren = 16
	// MaxExtensionPayloadBytes caps request and response payloads across an
	// extension boundary.
	MaxExtensionPayloadBytes = 256 << 10
	// MaxExtensionTimeoutSeconds caps one extension invocation wall timeout.
	MaxExtensionTimeoutSeconds = 60
	// MaxExtensionConcurrentCalls caps concurrent invocations per extension.
	MaxExtensionConcurrentCalls = 8
	// MaxExtensionInterfaceLength caps extension interface names in bytes.
	MaxExtensionInterfaceLength = 128
)

// ExtensionPointSpec declares one typed, bounded extension slot a parent
// plugin exposes for child plugins to implement.
type ExtensionPointSpec struct {
	ID                 string
	Interface          string
	APIFloor           string
	APICeiling         string
	DisplayName        LocaleString
	Description        LocaleString
	InputFields        []ConfigFieldSpec
	OutputFields       []ConfigFieldSpec
	PermissionCeiling  []string
	MaxChildren        int
	MaxPayloadBytes    int
	CallTimeoutSeconds int
	MaxConcurrentCalls int
	ResourceCeiling    *ResourceSpec `json:",omitempty"`
}

// ExtensionBindingSpec declares a child plugin's binding to one extension
// point exposed by a parent plugin. A bundle declaring Extends cannot itself
// declare ExtensionPoints (depth-1 composition).
type ExtensionBindingSpec struct {
	ParentPluginID       ID
	ExtensionPointID     string
	Interface            string
	InterfaceVersion     string
	RequestedPermissions []string
	RequiredResources    *ResourceSpec `json:",omitempty"`
}
