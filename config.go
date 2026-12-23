package sdk

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"unicode/utf8"
)

const maxConfigFieldTextLength = 4096

var configScopes = []string{"server", "library", "profile"}

// ConfigScopes returns the closed config field scope vocabulary.
func ConfigScopes() []string { return copySlice(configScopes) }

// ConfigCondition declares when a ConfigFieldSpec is active/visible based on
// another field's effective value within the same config slice.
type ConfigCondition struct {
	Field  string `json:"field"`
	Equals string `json:"equals"`
}

// ConfigFieldSpec declares one operator-editable configuration field of a
// plugin (or one input field of an ActionSpec). Its Type reuses the small
// FieldTypes vocabulary so clients already know how to render and validate the
// value shape.
type ConfigFieldSpec struct {
	Name        string
	Type        string
	Label       LocaleString
	Required    bool
	Default     string
	Options     []ConfigOption
	Description LocaleString     `json:",omitempty"`
	Group       string           `json:",omitempty"`
	Scopes      []string         `json:",omitempty"`
	Advanced    bool             `json:",omitempty"`
	Min         *float64         `json:",omitempty"`
	Max         *float64         `json:",omitempty"`
	Pattern     string           `json:",omitempty"`
	MaxLength   int              `json:",omitempty"`
	VisibleWhen *ConfigCondition `json:",omitempty"`
}

// ConfigOption constrains a config field to one selectable value.
type ConfigOption struct {
	Value string
	Label LocaleString
}

// EffectiveConfigScopes returns field.Scopes when declared, or ["server"] by
// default when omitted.
func EffectiveConfigScopes(field ConfigFieldSpec) []string {
	if len(field.Scopes) == 0 {
		return []string{"server"}
	}
	return copySlice(field.Scopes)
}

// ConfigFieldAllowsScope reports whether field may be configured at scope.
func ConfigFieldAllowsScope(field ConfigFieldSpec, scope string) bool {
	return slices.Contains(EffectiveConfigScopes(field), scope)
}

// ValidateConfigFieldValue checks whether raw satisfies field's declared type,
// required constraint, option list, numeric bounds, rune length, and pattern.
func ValidateConfigFieldValue(field ConfigFieldSpec, raw string) error {
	if raw == "" {
		if field.Required {
			return fmt.Errorf("%s is required", field.Name)
		}
		return nil
	}
	if err := validateFieldTypeSyntax(field.Type, raw); err != nil {
		return fmt.Errorf("%s: %w", field.Name, err)
	}
	if len(field.Options) > 0 {
		matched := false
		for _, opt := range field.Options {
			if opt.Value == raw {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("%s must match one of the declared options", field.Name)
		}
	}
	if field.Type == "number" {
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return fmt.Errorf("%s must be a finite number", field.Name)
		}
		if field.Min != nil && n < *field.Min {
			return fmt.Errorf("%s must be >= %g", field.Name, *field.Min)
		}
		if field.Max != nil && n > *field.Max {
			return fmt.Errorf("%s must be <= %g", field.Name, *field.Max)
		}
	}
	if (field.Type == "text" || field.Type == "url") && field.MaxLength > 0 {
		if utf8.RuneCountInString(raw) > field.MaxLength {
			return fmt.Errorf("%s exceeds maxLength %d", field.Name, field.MaxLength)
		}
	}
	if field.Type == "text" && field.Pattern != "" {
		re, err := regexp.Compile(field.Pattern)
		if err != nil {
			return fmt.Errorf("%s pattern is invalid: %w", field.Name, err)
		}
		if !re.MatchString(raw) {
			return fmt.Errorf("%s does not match pattern", field.Name)
		}
	}
	return nil
}

func validateFieldTypeSyntax(fieldType, raw string) error {
	switch fieldType {
	case "flag":
		if raw != "true" && raw != "false" && raw != "1" && raw != "0" {
			return fmt.Errorf("must be true, false, 1, or 0")
		}
	case "number", "duration":
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return fmt.Errorf("must be a finite number")
		}
	case "date":
		if _, ok := parseFilterTime(raw); !ok {
			return fmt.Errorf("must be an RFC3339 timestamp or YYYY-MM-DD date")
		}
	case "url":
		parsed, err := url.Parse(raw)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("must be an http or https URL")
		}
	case "text", "geo":
		return nil
	default:
		return fmt.Errorf("unknown field type %q", fieldType)
	}
	return nil
}

var permissionKinds = []string{
	"declared-outbound",
	"read-catalog",
	"event-subscribe",
	"plugin-secret",
	"status-write",
	"plugin-job",
	"publish-artifact",
	"profile-link",
	"request-ingest",
	"request-file-mutation",
	"write-metadata",
	"write-collections",
	"write-artwork",
	"write-watch-state",
	"read-playback-state",
}

var permissionPolicies = map[string]PermissionPolicy{
	"declared-outbound": {
		Label:       L("Declared outbound access"),
		Description: L("Allows the plugin to send data to operator-approved network destinations."),
	},
	"read-catalog": {
		Label:       L("Read catalog"),
		Description: L("Allows the plugin to read Reveal-filtered catalog metadata. Catalog reads require explicit approval and are audited."),
		HighRisk:    true,
	},
	"event-subscribe": {
		Label:       L("Subscribe to events"),
		Description: L("Allows the plugin to receive filtered server events."),
	},
	"plugin-secret": {
		Label:       L("Access plugin secrets"),
		Description: L("Allows the plugin to read and replace secrets stored only for this plugin."),
	},
	"status-write": {
		Label:       L("Write plugin status"),
		Description: L("Allows the plugin to write its own status and dead-letter records."),
	},
	"plugin-job": {
		Label:       L("Run plugin jobs"),
		Description: L("Allows the plugin to enqueue and run its own background jobs."),
	},
	"publish-artifact": {
		Label:       L("Publish generated artifacts"),
		Description: L("Allows the plugin to ask Core to validate and atomically publish a generated artifact through an approved destination. Publication requests require explicit approval and are audited; this does not grant filesystem or library access."),
		HighRisk:    true,
	},
	"profile-link": {
		Label:       L("Link profiles"),
		Description: L("Allows the plugin to link external accounts to Beamfall profiles. Profile linking requires explicit approval and is audited."),
		HighRisk:    true,
	},
	"request-ingest": {
		Label:       L("Request ingest"),
		Description: L("Allows the plugin to request that Beamfall ingest content. Ingest requests require explicit approval and are audited."),
		HighRisk:    true,
	},
	"request-file-mutation": {
		Label:       L("Request file changes"),
		Description: L("Allows the plugin to move files, move files to Trash, or permanently delete files. File changes require explicit approval and are audited."),
		HighRisk:    true,
	},
	"write-metadata": {
		Label:       L("Edit metadata"),
		Description: L("Allows the plugin to change metadata fields on media its approved scope reveals. Metadata edits require explicit approval, are audited and can be undone."),
		HighRisk:    true,
	},
	"write-collections": {
		Label:       L("Manage collections"),
		Description: L("Allows the plugin to create collections and add media to them in libraries its approved scope reveals. Collection changes require explicit approval and are audited."),
		HighRisk:    true,
	},
	"write-artwork": {
		Label:       L("Set artwork"),
		Description: L("Allows the plugin to replace artwork on media its approved scope reveals. Locked artwork is never replaced. Artwork changes require explicit approval and are audited."),
		HighRisk:    true,
	},
	"write-watch-state": {
		Label:       L("Change watch state"),
		Description: L("Allows the plugin to mark media watched or unwatched for one approved profile. Watch-state changes require explicit approval and are audited."),
		HighRisk:    true,
	},
	"read-playback-state": {
		Label:       L("Read playback state"),
		Description: L("Allows the plugin to read playback progress for one approved profile. Playback reads require explicit approval and are audited."),
		HighRisk:    true,
	},
}

// PermissionKinds returns the Core-owned Integration Plugin permission
// vocabulary. These are Host/API grants, not public GraphQL auth
// scopes.
func PermissionKinds() []string { return copySlice(permissionKinds) }

// PermissionPolicy is the host-owned minimum presentation and risk policy for
// one permission kind. Plugins cannot replace its Label or Description, or
// lower its HighRisk classification.
type PermissionPolicy struct {
	Label       LocaleString
	Description LocaleString
	HighRisk    bool
}

// PermissionPolicyFor returns the host-owned minimum policy for kind. Unknown
// kinds fail closed. Returned locale maps are copies.
func PermissionPolicyFor(kind string) (PermissionPolicy, bool) {
	policy, ok := permissionPolicies[kind]
	if !ok {
		return PermissionPolicy{}, false
	}
	policy.Label = copyLocaleString(policy.Label)
	policy.Description = copyLocaleString(policy.Description)
	return policy, true
}

func copyLocaleString(value LocaleString) LocaleString {
	if value == nil {
		return nil
	}
	copied := make(LocaleString, len(value))
	for locale, text := range value {
		copied[locale] = text
	}
	return copied
}

// PermissionSpec declares one permission a plugin requests or needs for an
// action. Label and Description must equal PermissionPolicyFor(Kind);
// Context is the plugin's optional additive explanation. HighRisk cannot be
// lower than the host-owned classification.
type PermissionSpec struct {
	Kind        string
	Label       LocaleString
	Description LocaleString
	Context     LocaleString
	HighRisk    bool
}

var actionRiskLevels = []string{"info", "low", "medium", "high"}

// ActionRiskLevels returns the fixed risk vocabulary for Plugin Action
// Descriptors.
func ActionRiskLevels() []string { return copySlice(actionRiskLevels) }

var controlPolicies = []string{"manager-enabled", "console-approval-required", "console-only"}

// ControlPolicies returns the fixed Manager access posture vocabulary.
func ControlPolicies() []string { return copySlice(controlPolicies) }

// ActionSpec is one server-performed Plugin Action Descriptor.
type ActionSpec struct {
	ID    string
	Label LocaleString
	// Icon is an optional client-known symbol name for the action button.
	// Empty lets clients choose their default action glyph.
	Icon                string
	Risk                string
	RequiredPermissions []string
	InputFields         []ConfigFieldSpec
	Confirmation        LocaleString
	// Producer declares this action as a bounded asynchronous artifact
	// producer. Nil keeps the action synchronous. Core owns staging, durable
	// job execution and publication; this descriptor grants no access by
	// itself.
	Producer *ProducerSpec `json:",omitempty"`
}
