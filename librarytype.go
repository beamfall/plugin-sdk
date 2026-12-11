package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Plugin-declared library types (ADR-0248).
//
// A plugin declares the kinds of Library it offers and what the owner must
// enter to create one. Hosts render the choice and the setup step generically
// from this data: one renderer per setup field type, one lead sentence per
// setup kind, and no per-plugin copy, icons or forms. The declarations are
// data only (invariant 3).

// Library type groups: where the content of a Library comes from.
const (
	// LibraryGroupLocal is content in folders on the server.
	LibraryGroupLocal = "local"
	// LibraryGroupRemote is content from the internet or a provider.
	LibraryGroupRemote = "remote"
)

// Library setup kinds: the shape of the setup step.
const (
	// LibrarySetupFolder scans one or more server folders.
	LibrarySetupFolder = "folder"
	// LibrarySetupFeed follows feeds and may save what they publish.
	LibrarySetupFeed = "feed"
	// LibrarySetupProvider connects to a provider such as a playlist and guide.
	LibrarySetupProvider = "provider"
)

// Library setup field types. Each has exactly one generic host renderer.
const (
	SetupFieldText       = "text"
	SetupFieldURL        = "url"
	SetupFieldURLList    = "url-list"
	SetupFieldTextList   = "text-list"
	SetupFieldSelect     = "select"
	SetupFieldToggle     = "toggle"
	SetupFieldSecret     = "secret"
	SetupFieldHeaderList = "header-list"
)

// Bounds on library type declarations and setup input.
const (
	// MaxLibraryTypes caps Bundle.LibraryTypes.
	MaxLibraryTypes = 8
	// MaxLibraryTypeDescriptionRunes caps each locale of a type's Description.
	MaxLibraryTypeDescriptionRunes = 120
	// MaxLibrarySetupFields caps LibrarySetupSpec.Fields.
	MaxLibrarySetupFields = 16
	// MaxLibrarySetupFolders caps the folders one setup may name.
	MaxLibrarySetupFolders = 64
	// MaxLibrarySetupListItems caps the items of one list field.
	MaxLibrarySetupListItems = 500
	// MaxLibrarySetupValueBytes caps one setup value (an item, a header
	// value or a scalar) when the field declares no smaller MaxLength.
	MaxLibrarySetupValueBytes = 4096
	// MaxLibrarySetupHeaderNameBytes caps a header-list entry's name.
	MaxLibrarySetupHeaderNameBytes = 128
)

var (
	libraryGroups          = []string{LibraryGroupLocal, LibraryGroupRemote}
	librarySetupKinds      = []string{LibrarySetupFolder, LibrarySetupFeed, LibrarySetupProvider}
	librarySetupFieldTypes = []string{
		SetupFieldText, SetupFieldURL, SetupFieldURLList, SetupFieldTextList,
		SetupFieldSelect, SetupFieldToggle, SetupFieldSecret, SetupFieldHeaderList,
	}
	setupHeaderNamePattern = regexp.MustCompile(`^[A-Za-z0-9!#$%&'*+.^_` + "`" + `|~-]+$`)
)

// LibraryGroups returns the closed LibraryTypeSpec.Group vocabulary.
func LibraryGroups() []string { return copySlice(libraryGroups) }

// LibrarySetupKinds returns the closed LibrarySetupSpec.Kind vocabulary.
func LibrarySetupKinds() []string { return copySlice(librarySetupKinds) }

// LibrarySetupFieldTypes returns the closed LibrarySetupField.Type vocabulary.
func LibrarySetupFieldTypes() []string { return copySlice(librarySetupFieldTypes) }

// LibraryTypeSpec declares one kind of Library a plugin offers.
type LibraryTypeSpec struct {
	// ID is a lowercase slug, unique within the plugin, stored on the
	// Library with the plugin ID.
	ID string
	// DisplayName is the card title, for example "Podcasts". Required.
	DisplayName LocaleString
	// Description is a one-line card description of at most
	// MaxLibraryTypeDescriptionRunes per locale. Required.
	Description LocaleString
	// Icon names an entry of LibraryIcons. Required.
	Icon string
	// Group is LibraryGroupLocal or LibraryGroupRemote.
	Group string
	// FamilyScope, when set, is the Bundle.FamilyScopes value a Library of
	// this type takes, so one plugin can offer "Films" and "TV shows" as
	// separate types.
	FamilyScope string `json:",omitempty"`
	// Setup is what the owner must enter.
	Setup LibrarySetupSpec
}

// LibraryFolderRange bounds the server folders a setup takes. Max 0 means no
// upper bound; {0, 0} means the setup has no folder field.
type LibraryFolderRange struct {
	Min int
	Max int
}

// None reports whether the setup takes no folders at all.
func (r LibraryFolderRange) None() bool { return r.Min == 0 && r.Max == 0 }

// LibrarySetupSpec declares a library type's setup step.
type LibrarySetupSpec struct {
	// Kind is one of LibrarySetupKinds. The host owns the step's lead
	// sentence for each kind.
	Kind string
	// Folders bounds the folder field.
	Folders LibraryFolderRange
	// FolderLabel and FolderHelp override the host's folder field copy, for
	// example "Save episodes in".
	FolderLabel LocaleString `json:",omitempty"`
	FolderHelp  LocaleString `json:",omitempty"`
	// Fields are the ordered inputs after the folders.
	Fields []LibrarySetupField `json:",omitempty"`
}

// LibrarySetupField declares one setup input.
type LibrarySetupField struct {
	// Name is a lowercase slug, unique within the setup.
	Name string
	// Type is one of LibrarySetupFieldTypes.
	Type string
	// Label is required; Description is optional help text.
	Label       LocaleString
	Description LocaleString `json:",omitempty"`
	Required    bool         `json:",omitempty"`
	// Default prefills text, url, select and toggle fields. Secret fields
	// never carry a default.
	Default string `json:",omitempty"`
	// Options are the choices of a select field, and only of one.
	Options []ConfigOption `json:",omitempty"`
	// Pattern constrains text and text-list values (a Go regexp, at most
	// 256 bytes).
	Pattern string `json:",omitempty"`
	// MaxLength caps each value in runes; 0 means MaxLibrarySetupValueBytes.
	MaxLength int `json:",omitempty"`
	// MaxItems caps a list field; 0 means MaxLibrarySetupListItems.
	MaxItems int `json:",omitempty"`
	// Search names one of the plugin's Importers, or one of its Scrapers
	// with a SearchTemplate, whose search the host offers beside a url-list.
	Search string `json:",omitempty"`
	// Secret marks text, url and url-list values as secret: write-only in
	// the host's per-Library secret store. secret and header-list fields are
	// always secret.
	Secret bool `json:",omitempty"`
	// Advanced fields render behind a disclosure.
	Advanced bool `json:",omitempty"`
	// VisibleWhen shows the field only while an earlier select or toggle
	// field has the given value.
	VisibleWhen *ConfigCondition `json:",omitempty"`
	// Credential marks a secret field as an API credential the owner signs
	// up for: where it is stored, where to get one and what is lost without
	// it. Nil keeps an ordinary field (per-Library when secret).
	Credential *SetupCredential `json:",omitempty"`
}

// CredentialScope says where a setup credential's value lives.
type CredentialScope string

const (
	// CredentialScopeServer stores one value in the host's server credential
	// store under SetupCredential.Ref, shared by every Library of the type
	// and by the plugin's scrapers that name the same ref. A blank entry
	// keeps the stored value; the value never reaches the Library.
	CredentialScopeServer CredentialScope = "server"
	// CredentialScopeLibrary stores the value in the Library's own secret
	// store, like any secret field (the default).
	CredentialScopeLibrary CredentialScope = "library"
)

// SetupCredential declares a LibrarySetupField of type secret, with Secret
// set, as an API credential. ValidateBundle refuses an invalid declaration
// with a *SetupCredentialError.
//
// For a server-scoped field, Required means the Library cannot be created
// while the store holds no value for Ref; an optional one is skipped and
// Degraded tells the owner what that costs.
type SetupCredential struct {
	// Ref names the server credential-store entry
	// (^[a-z0-9][a-z0-9-]{0,63}$), required for server scope and unique
	// within the Library type. It may equal one of the same plugin's scraper
	// AuthRefs, ClientAuth AuthRefs, login secret refs, importer
	// credentialRefs or scrobble refs: one stored value then serves both.
	// A ref another plugin claims is the host's install-time refusal.
	Ref string `json:",omitempty"`
	// Scope is CredentialScopeServer or CredentialScopeLibrary; empty
	// means library.
	Scope CredentialScope `json:",omitempty"`
	// SignupURL is where the owner gets a credential: an absolute https
	// URL, required for server scope, with SignupLabel as its link text.
	SignupURL   string       `json:",omitempty"`
	SignupLabel LocaleString `json:",omitempty"`
	// Degraded is one line on what works without the credential ("Search
	// uses iTunes only"), required when the field is not Required.
	Degraded LocaleString `json:",omitempty"`
}

// EffectiveScope returns Scope, with empty read as CredentialScopeLibrary.
func (c SetupCredential) EffectiveScope() CredentialScope {
	if c.Scope == "" {
		return CredentialScopeLibrary
	}
	return c.Scope
}

// Setup credential refusal codes, carried by SetupCredentialError.Code.
const (
	// SetupCredentialRefusalScope: the field is not a secret-typed field
	// with Secret set, or Scope is not server or library.
	SetupCredentialRefusalScope = "credential-scope"
	// SetupCredentialRefusalRef: a server field has no Ref, a Ref is not a
	// credential name, or two fields of one type share a Ref.
	SetupCredentialRefusalRef = "credential-ref"
	// SetupCredentialRefusalSignup: a server field has no SignupURL, or the
	// SignupURL and SignupLabel are not an absolute https URL with its label.
	SetupCredentialRefusalSignup = "credential-signup"
	// SetupCredentialRefusalDegraded: an optional field has no Degraded
	// line, or it is not a valid locale string.
	SetupCredentialRefusalDegraded = "credential-degraded"
)

// SetupCredentialError is ValidateBundle's refusal of one
// LibrarySetupField.Credential declaration; errors.As finds it in the
// returned error.
type SetupCredentialError struct {
	// Code is one of the SetupCredentialRefusal codes.
	Code   string
	Reason string
}

func (e *SetupCredentialError) Error() string { return e.Code + ": " + e.Reason }

// IsSecret reports whether the field's values are secret.
func (f LibrarySetupField) IsSecret() bool {
	return f.Secret || f.Type == SetupFieldSecret || f.Type == SetupFieldHeaderList
}

// IsList reports whether the field takes several values.
func (f LibrarySetupField) IsList() bool {
	return f.Type == SetupFieldURLList || f.Type == SetupFieldTextList || f.Type == SetupFieldHeaderList
}

// LibrarySetupHeader is one header-list entry. Value is secret, and Name is
// unvalidated owner input that may hold a misplaced secret: String,
// GoString, Format, LogValue and MarshalJSON print neither.
type LibrarySetupHeader struct {
	Name  string
	Value string
}

func (h LibrarySetupHeader) String() string { return "LibrarySetupHeader{[redacted]}" }

// GoString redacts like String.
func (h LibrarySetupHeader) GoString() string { return h.String() }

// Format redacts like String for every verb fmt routes through Format.
func (h LibrarySetupHeader) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(h.String())) }

// LogValue redacts like String.
func (h LibrarySetupHeader) LogValue() slog.Value { return slog.StringValue(h.String()) }

// MarshalJSON encodes h with its value redacted.
func (h LibrarySetupHeader) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct{ Name, Value string }{redactedSetupValue, redactedSetupValue})
}

const redactedSetupValue = "[redacted]"

// LibrarySetupValue is the owner's input for one field: Value for scalar
// fields, Values for url-list and text-list, Headers for header-list. Any of
// them may be secret, and Name is unvalidated owner input until
// ValidateLibrarySetupInput passes: String, GoString, Format, LogValue and
// MarshalJSON print shape counts only.
type LibrarySetupValue struct {
	Name    string
	Value   string
	Values  []string
	Headers []LibrarySetupHeader
}

func (v LibrarySetupValue) String() string {
	return fmt.Sprintf("LibrarySetupValue{value: %t, values: %d, headers: %d}", v.Value != "", len(v.Values), len(v.Headers))
}

// GoString redacts like String.
func (v LibrarySetupValue) GoString() string { return v.String() }

// Format redacts like String for every verb fmt routes through Format.
func (v LibrarySetupValue) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(v.String())) }

// LogValue redacts like String.
func (v LibrarySetupValue) LogValue() slog.Value { return slog.StringValue(v.String()) }

// MarshalJSON encodes the redacted String form.
func (v LibrarySetupValue) MarshalJSON() ([]byte, error) { return json.Marshal(v.String()) }

// LibrarySetupInput is the owner's whole setup input. It may carry secrets
// and its field names are unvalidated: String, GoString, Format, LogValue and
// MarshalJSON print counts only. Go's fmt does not call these methods for an
// unexported struct field, so never hold setup input in an unexported field
// of a value that is formatted or logged; log input.String() instead.
type LibrarySetupInput struct {
	Folders []string
	Values  []LibrarySetupValue
}

// Value returns the named field's input and whether it was given.
func (in LibrarySetupInput) Value(name string) (LibrarySetupValue, bool) {
	for _, value := range in.Values {
		if value.Name == name {
			return value, true
		}
	}
	return LibrarySetupValue{}, false
}

// NonSecret returns a copy of in without the values of spec's secret fields.
func (in LibrarySetupInput) NonSecret(spec LibrarySetupSpec) LibrarySetupInput {
	out := LibrarySetupInput{Folders: copySlice(in.Folders)}
	for _, value := range in.Values {
		field, ok := spec.field(value.Name)
		if !ok || field.IsSecret() {
			continue
		}
		out.Values = append(out.Values, LibrarySetupValue{Name: value.Name, Value: value.Value, Values: copySlice(value.Values)})
	}
	return out
}

func (in LibrarySetupInput) String() string {
	return fmt.Sprintf("LibrarySetupInput{folders: %d, fields: %d}", len(in.Folders), len(in.Values))
}

// GoString redacts like String.
func (in LibrarySetupInput) GoString() string { return in.String() }

// Format redacts like String for every verb fmt routes through Format.
func (in LibrarySetupInput) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(in.String())) }

// LogValue redacts like String.
func (in LibrarySetupInput) LogValue() slog.Value { return slog.StringValue(in.String()) }

// MarshalJSON encodes the redacted String form.
func (in LibrarySetupInput) MarshalJSON() ([]byte, error) { return json.Marshal(in.String()) }

func (s LibrarySetupSpec) field(name string) (LibrarySetupField, bool) {
	for _, field := range s.Fields {
		if field.Name == name {
			return field, true
		}
	}
	return LibrarySetupField{}, false
}

// Setup refusal codes. A refusal names a field and a code, never a value.
const (
	SetupRefusalRequired     = "required"
	SetupRefusalUnknownField = "unknown-field"
	SetupRefusalDuplicate    = "duplicate"
	SetupRefusalShape        = "shape"
	SetupRefusalInvalidURL   = "invalid-url"
	SetupRefusalPattern      = "pattern"
	SetupRefusalTooLong      = "too-long"
	SetupRefusalTooMany      = "too-many"
	SetupRefusalOption       = "option"
	SetupRefusalFoldersMin   = "folders-min"
	SetupRefusalFoldersMax   = "folders-max"
	// SetupRefusalRejected is a plugin's semantic refusal, for example a
	// playlist that does not parse or a feed that could not be followed.
	SetupRefusalRejected = "rejected"
)

// SetupFieldFolders is the refusal field name for the folder field.
const SetupFieldFolders = "folders"

// SetupFieldUnknown is the refusal field name for a submitted value whose
// name the spec does not declare. The submitted name is never echoed, since
// it may be a misplaced secret; Index is the value's position in
// LibrarySetupInput.Values.
const SetupFieldUnknown = "unknown"

// LibrarySetupRefusal refuses one field, or one item of a list field when
// Index is 0 or more (-1 means the field as a whole). Field is always a
// declared field name, SetupFieldFolders or SetupFieldUnknown, and Code one
// of the SetupRefusal codes: a refusal carries no free text, so a host can
// forward it and render its own copy without risking a secret.
type LibrarySetupRefusal struct {
	Field string
	Index int
	Code  string
}

// LibrarySetupError carries the refusals of an invalid setup input. Its
// message names fields and codes only.
type LibrarySetupError struct {
	Refusals []LibrarySetupRefusal
}

func (e *LibrarySetupError) Error() string {
	parts := make([]string, 0, len(e.Refusals))
	for _, r := range e.Refusals {
		if r.Index >= 0 {
			parts = append(parts, fmt.Sprintf("%s[%d]: %s", r.Field, r.Index, r.Code))
		} else {
			parts = append(parts, fmt.Sprintf("%s: %s", r.Field, r.Code))
		}
	}
	return "sdk: library setup refused: " + strings.Join(parts, ", ")
}

// LibrarySetupValidator is an optional plugin hook, discovered by type
// assertion, for semantic checks the declaration cannot express. Core calls it
// after ValidateLibrarySetupInput passes and before anything is stored. It
// receives secret values and must not log, store or echo them. For a
// CredentialScopeServer field the value is the one entered; when none is
// entered, it is the stored value if the store holds a configured one, and
// absent otherwise, so one check (a single signed call) covers both.
type LibrarySetupValidator interface {
	ValidateLibrarySetup(ctx context.Context, typeID string, input LibrarySetupInput) []LibrarySetupRefusal
}

// LibrarySetupApplier is an optional plugin hook, discovered by type
// assertion, that core calls once the Library exists, with the non-secret
// input only. A refused value keeps the Library: the result names what was
// refused so the host can offer a retry against the same Library.
type LibrarySetupApplier interface {
	ApplyLibrarySetup(ctx context.Context, libraryID, typeID string, input LibrarySetupInput) (LibrarySetupResult, error)
}

// SanitizeLibrarySetupRefusals returns refusals fit to forward to a client:
// a refusal from a plugin hook whose Field is not declared in spec (or
// SetupFieldFolders or SetupFieldUnknown) becomes a SetupFieldUnknown
// refusal, a Code outside the SetupRefusal vocabulary becomes
// SetupRefusalRejected, and an Index below -1 becomes -1. Hosts call it on
// every LibrarySetupValidator and LibrarySetupApplier result, since those
// strings are plugin-controlled.
func SanitizeLibrarySetupRefusals(spec LibrarySetupSpec, refusals []LibrarySetupRefusal) []LibrarySetupRefusal {
	if len(refusals) == 0 {
		return nil
	}
	out := make([]LibrarySetupRefusal, len(refusals))
	for i, r := range refusals {
		if _, ok := spec.field(r.Field); !ok && r.Field != SetupFieldFolders && r.Field != SetupFieldUnknown {
			r.Field = SetupFieldUnknown
		}
		if !slices.Contains(setupRefusalCodes, r.Code) {
			r.Code = SetupRefusalRejected
		}
		if r.Index < -1 {
			r.Index = -1
		}
		out[i] = r
	}
	return out
}

var setupRefusalCodes = []string{
	SetupRefusalRequired, SetupRefusalUnknownField, SetupRefusalDuplicate, SetupRefusalShape,
	SetupRefusalInvalidURL, SetupRefusalPattern, SetupRefusalTooLong, SetupRefusalTooMany,
	SetupRefusalOption, SetupRefusalFoldersMin, SetupRefusalFoldersMax, SetupRefusalRejected,
}

// LibrarySetupResult reports what an applier refused.
type LibrarySetupResult struct {
	Refused []LibrarySetupRefusal `json:",omitempty"`
}

// EffectiveLibraryTypes returns the bundle's declared library types or, for a
// plugin that declares none, one synthesised folder type named after the
// plugin (ADR-0248 D6).
func EffectiveLibraryTypes(bundle Bundle) []LibraryTypeSpec {
	if len(bundle.LibraryTypes) > 0 {
		out := make([]LibraryTypeSpec, len(bundle.LibraryTypes))
		copy(out, bundle.LibraryTypes)
		return out
	}
	icon := bundle.LibraryDefaults.Icon
	if icon == "" {
		icon = "folder"
	}
	return []LibraryTypeSpec{{
		ID:          DefaultLibraryTypeID,
		DisplayName: copyLocaleString(bundle.DisplayName),
		Icon:        icon,
		Group:       LibraryGroupLocal,
		Setup:       LibrarySetupSpec{Kind: LibrarySetupFolder, Folders: LibraryFolderRange{Min: 1}},
	}}
}

// DefaultLibraryTypeID is the ID of the synthesised type of a plugin that
// declares no LibraryTypes.
const DefaultLibraryTypeID = "library"

// LibraryTypeByID returns the bundle's effective library type with id.
func LibraryTypeByID(bundle Bundle, id string) (LibraryTypeSpec, bool) {
	for _, spec := range EffectiveLibraryTypes(bundle) {
		if spec.ID == id {
			return spec, true
		}
	}
	return LibraryTypeSpec{}, false
}

// ValidateLibrarySetupInput checks input against spec: folder bounds, unknown
// and duplicate fields, required fields, value shapes, URL schemes, patterns,
// lengths, item counts and option membership. Fields hidden by VisibleWhen
// are neither required nor accepted. It returns a *LibrarySetupError, whose
// refusals never quote a value, or nil.
func ValidateLibrarySetupInput(spec LibrarySetupSpec, input LibrarySetupInput) error {
	var refusals []LibrarySetupRefusal
	refuse := func(field string, index int, code string) {
		refusals = append(refusals, LibrarySetupRefusal{Field: field, Index: index, Code: code})
	}

	folders := 0
	seenFolders := map[string]bool{}
	for i, folder := range input.Folders {
		if strings.TrimSpace(folder) == "" || len(folder) > MaxLibrarySetupValueBytes || !utf8.ValidString(folder) {
			refuse(SetupFieldFolders, i, SetupRefusalShape)
			continue
		}
		if seenFolders[folder] {
			refuse(SetupFieldFolders, i, SetupRefusalDuplicate)
			continue
		}
		seenFolders[folder] = true
		folders++
	}
	switch {
	case spec.Folders.None() && len(input.Folders) > 0:
		refuse(SetupFieldFolders, -1, SetupRefusalFoldersMax)
	case folders < spec.Folders.Min:
		refuse(SetupFieldFolders, -1, SetupRefusalFoldersMin)
	case spec.Folders.Max > 0 && folders > spec.Folders.Max, folders > MaxLibrarySetupFolders:
		refuse(SetupFieldFolders, -1, SetupRefusalFoldersMax)
	}

	given := map[string]LibrarySetupValue{}
	for i, value := range input.Values {
		if _, ok := spec.field(value.Name); !ok {
			refuse(SetupFieldUnknown, i, SetupRefusalUnknownField)
			continue
		}
		if _, dup := given[value.Name]; dup {
			refuse(value.Name, -1, SetupRefusalDuplicate)
			continue
		}
		given[value.Name] = value
	}

	// Visibility is resolved in declaration order (a controller is always
	// declared earlier), so a field whose controller is itself hidden is
	// hidden too, whatever the controller's default.
	visible := map[string]bool{}
	effective := func(name string) string {
		if value, ok := given[name]; ok {
			return value.Value
		}
		field, _ := spec.field(name)
		return field.Default
	}
	for _, field := range spec.Fields {
		value, present := given[field.Name]
		cond := field.VisibleWhen
		visible[field.Name] = cond == nil || (visible[cond.Field] && effective(cond.Field) == cond.Equals)
		if !visible[field.Name] {
			if present {
				refuse(field.Name, -1, SetupRefusalUnknownField)
			}
			continue
		}
		if !present || setupValueEmpty(value) {
			if field.Required {
				refuse(field.Name, -1, SetupRefusalRequired)
			}
			continue
		}
		refusals = append(refusals, validateSetupValue(field, value)...)
	}
	if len(refusals) == 0 {
		return nil
	}
	return &LibrarySetupError{Refusals: refusals}
}

func setupValueEmpty(value LibrarySetupValue) bool {
	return value.Value == "" && len(value.Values) == 0 && len(value.Headers) == 0
}

func validateSetupValue(field LibrarySetupField, value LibrarySetupValue) []LibrarySetupRefusal {
	var refusals []LibrarySetupRefusal
	refuse := func(index int, code string) {
		refusals = append(refusals, LibrarySetupRefusal{Field: field.Name, Index: index, Code: code})
	}
	limit := field.MaxLength
	maxItems := field.MaxItems
	if maxItems == 0 {
		maxItems = MaxLibrarySetupListItems
	}
	tooLong := func(s string) bool {
		if len(s) > MaxLibrarySetupValueBytes {
			return true
		}
		return limit > 0 && utf8.RuneCountInString(s) > limit
	}
	var pattern *regexp.Regexp
	if field.Pattern != "" {
		var err error
		if pattern, err = regexp.Compile(field.Pattern); err != nil {
			// ValidateBundle refuses such a spec; a hand-built one fails closed.
			refuse(-1, SetupRefusalPattern)
			return refusals
		}
	}

	switch field.Type {
	case SetupFieldURLList, SetupFieldTextList:
		if value.Value != "" || len(value.Headers) > 0 {
			refuse(-1, SetupRefusalShape)
			return refusals
		}
		if len(value.Values) > maxItems {
			refuse(-1, SetupRefusalTooMany)
			return refusals
		}
		seen := map[string]bool{}
		for i, item := range value.Values {
			switch {
			case strings.TrimSpace(item) == "" || !utf8.ValidString(item):
				refuse(i, SetupRefusalShape)
			case tooLong(item):
				refuse(i, SetupRefusalTooLong)
			case seen[item]:
				refuse(i, SetupRefusalDuplicate)
			case field.Type == SetupFieldURLList && !setupURLValid(item):
				refuse(i, SetupRefusalInvalidURL)
			case pattern != nil && !pattern.MatchString(item):
				refuse(i, SetupRefusalPattern)
			}
			seen[item] = true
		}
	case SetupFieldHeaderList:
		if value.Value != "" || len(value.Values) > 0 {
			refuse(-1, SetupRefusalShape)
			return refusals
		}
		if len(value.Headers) > maxItems {
			refuse(-1, SetupRefusalTooMany)
			return refusals
		}
		seen := map[string]bool{}
		for i, header := range value.Headers {
			key := strings.ToLower(header.Name)
			switch {
			case header.Name == "" || len(header.Name) > MaxLibrarySetupHeaderNameBytes || !setupHeaderNamePattern.MatchString(header.Name):
				refuse(i, SetupRefusalShape)
			case header.Value == "" || strings.IndexFunc(header.Value, isHeaderValueControl) >= 0 || !utf8.ValidString(header.Value):
				refuse(i, SetupRefusalShape)
			case tooLong(header.Value):
				refuse(i, SetupRefusalTooLong)
			case seen[key]:
				refuse(i, SetupRefusalDuplicate)
			}
			seen[key] = true
		}
	default:
		if len(value.Values) > 0 || len(value.Headers) > 0 || !utf8.ValidString(value.Value) {
			refuse(-1, SetupRefusalShape)
			return refusals
		}
		raw := value.Value
		switch {
		case tooLong(raw):
			refuse(-1, SetupRefusalTooLong)
		case field.Type == SetupFieldURL && !setupURLValid(raw):
			refuse(-1, SetupRefusalInvalidURL)
		case field.Type == SetupFieldToggle && raw != "true" && raw != "false":
			refuse(-1, SetupRefusalShape)
		case field.Type == SetupFieldSelect && !slices.ContainsFunc(field.Options, func(o ConfigOption) bool { return o.Value == raw }):
			refuse(-1, SetupRefusalOption)
		case pattern != nil && !pattern.MatchString(raw):
			refuse(-1, SetupRefusalPattern)
		}
	}
	return refusals
}

func setupURLValid(raw string) bool {
	if strings.ContainsAny(raw, " \t\r\n\x00") {
		return false
	}
	parsed, err := url.Parse(raw)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Hostname() != ""
}

// ValidateLibraryTypeListings checks what a listing of library types carries
// without its bundle: at most MaxLibraryTypes types, unique lowercase-slug
// IDs, a display name and a matching one-line description, an icon from
// LibraryIcons, a group from LibraryGroups, a lowercase-slug family scope when
// set, and a Setup.Kind from LibrarySetupKinds. It ignores the setup's folders
// and fields. ValidateBundle applies it to Bundle.LibraryTypes before checking
// family scopes against Bundle.FamilyScopes and the full setup; the signed
// catalog index applies it to the listings it carries.
func ValidateLibraryTypeListings(specs []LibraryTypeSpec) error {
	if len(specs) > MaxLibraryTypes {
		return fmt.Errorf("declares %d library types, at most %d", len(specs), MaxLibraryTypes)
	}
	seen := map[string]bool{}
	for _, spec := range specs {
		if seen[spec.ID] {
			return fmt.Errorf("duplicate library type %q", spec.ID)
		}
		seen[spec.ID] = true
		if err := validateLibraryTypeListing(spec); err != nil {
			return fmt.Errorf("library type %q: %w", spec.ID, err)
		}
	}
	return nil
}

func validateLibraryTypeListing(spec LibraryTypeSpec) error {
	if !bundleSlugPattern.MatchString(spec.ID) {
		return fmt.Errorf("id must be a lowercase slug")
	}
	if strings.TrimSpace(spec.DisplayName.Resolve("")) == "" {
		return fmt.Errorf("display name is required")
	}
	if err := validateLocaleString(spec.DisplayName); err != nil {
		return fmt.Errorf("display name: %w", err)
	}
	if strings.TrimSpace(spec.Description.Resolve("")) == "" {
		return fmt.Errorf("description is required")
	}
	if err := validateLocaleString(spec.Description); err != nil {
		return fmt.Errorf("description: %w", err)
	}
	for tag, text := range spec.Description {
		if utf8.RuneCountInString(text) > MaxLibraryTypeDescriptionRunes {
			return fmt.Errorf("description for %q exceeds %d characters", tag, MaxLibraryTypeDescriptionRunes)
		}
	}
	for tag := range spec.DisplayName {
		if _, ok := spec.Description[tag]; !ok {
			return fmt.Errorf("description has no %q entry to match the display name", tag)
		}
	}
	for tag := range spec.Description {
		if _, ok := spec.DisplayName[tag]; !ok {
			return fmt.Errorf("display name has no %q entry to match the description", tag)
		}
	}
	if !slices.Contains(LibraryIcons(), spec.Icon) {
		return fmt.Errorf("icon %q is not in {%s}", spec.Icon, strings.Join(LibraryIcons(), ", "))
	}
	if !slices.Contains(libraryGroups, spec.Group) {
		return fmt.Errorf("group %q is not in {%s}", spec.Group, strings.Join(libraryGroups, ", "))
	}
	if spec.FamilyScope != "" && !bundleSlugPattern.MatchString(spec.FamilyScope) {
		return fmt.Errorf("family scope %q must be a lowercase slug", spec.FamilyScope)
	}
	if err := validateLibrarySetupKind(spec.Setup.Kind); err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	return nil
}

func validateLibrarySetupKind(kind string) error {
	if !slices.Contains(librarySetupKinds, kind) {
		return fmt.Errorf("kind %q is not in {%s}", kind, strings.Join(librarySetupKinds, ", "))
	}
	return nil
}

func validateLibraryTypes(bundle Bundle) error {
	if err := ValidateLibraryTypeListings(bundle.LibraryTypes); err != nil {
		return fmt.Errorf("plugin %s: %w", bundle.ID, err)
	}
	searchable := map[string]bool{}
	for _, importer := range bundle.Importers {
		searchable[importer.ID] = true
	}
	for _, scraper := range bundle.Scrapers {
		if scraper.SearchTemplate != "" {
			searchable[scraper.ID] = true
		}
	}
	for _, spec := range bundle.LibraryTypes {
		where := fmt.Sprintf("plugin %s: library type %q", bundle.ID, spec.ID)
		if !bundle.FamilyScopeValid(spec.FamilyScope) {
			return fmt.Errorf("%s: family scope %q is not declared in FamilyScopes", where, spec.FamilyScope)
		}
		if err := validateLibrarySetupSpec(spec.Setup, searchable); err != nil {
			return fmt.Errorf("%s: setup: %w", where, err)
		}
	}
	return nil
}

func validateLibrarySetupSpec(setup LibrarySetupSpec, searchable map[string]bool) error {
	if err := validateLibrarySetupKind(setup.Kind); err != nil {
		return err
	}
	r := setup.Folders
	switch {
	case r.Min < 0 || r.Max < 0:
		return fmt.Errorf("folder bounds must not be negative")
	case r.Max > 0 && r.Max < r.Min:
		return fmt.Errorf("folder max %d is below min %d", r.Max, r.Min)
	case r.Min > MaxLibrarySetupFolders || r.Max > MaxLibrarySetupFolders:
		return fmt.Errorf("folder bounds exceed %d", MaxLibrarySetupFolders)
	case setup.Kind == LibrarySetupFolder && r.Min < 1:
		return fmt.Errorf("a folder setup needs at least one folder")
	case r.None() && (len(setup.FolderLabel) > 0 || len(setup.FolderHelp) > 0):
		return fmt.Errorf("folder label and help need a folder field")
	}
	if err := validateLocaleString(setup.FolderLabel); err != nil {
		return fmt.Errorf("folder label: %w", err)
	}
	if err := validateLocaleString(setup.FolderHelp); err != nil {
		return fmt.Errorf("folder help: %w", err)
	}
	if len(setup.Fields) > MaxLibrarySetupFields {
		return fmt.Errorf("declares %d fields, at most %d", len(setup.Fields), MaxLibrarySetupFields)
	}
	declared := map[string]LibrarySetupField{}
	credentialRefs := map[string]bool{}
	for _, field := range setup.Fields {
		if field.Name == SetupFieldFolders || field.Name == SetupFieldUnknown {
			return fmt.Errorf("field name %q is reserved", field.Name)
		}
		if _, dup := declared[field.Name]; dup {
			return fmt.Errorf("duplicate field %q", field.Name)
		}
		if err := validateLibrarySetupField(field, declared, searchable); err != nil {
			return fmt.Errorf("field %q: %w", field.Name, err)
		}
		if err := validateSetupCredential(field, credentialRefs); err != nil {
			return fmt.Errorf("field %q: %w", field.Name, err)
		}
		declared[field.Name] = field
	}
	return nil
}

func validateLibrarySetupField(field LibrarySetupField, earlier map[string]LibrarySetupField, searchable map[string]bool) error {
	if !bundleSlugPattern.MatchString(field.Name) {
		return fmt.Errorf("name must be a lowercase slug")
	}
	if !slices.Contains(librarySetupFieldTypes, field.Type) {
		return fmt.Errorf("type %q is not in {%s}", field.Type, strings.Join(librarySetupFieldTypes, ", "))
	}
	if strings.TrimSpace(field.Label.Resolve("")) == "" {
		return fmt.Errorf("label is required")
	}
	if err := validateLocaleString(field.Label); err != nil {
		return fmt.Errorf("label: %w", err)
	}
	if err := validateLocaleString(field.Description); err != nil {
		return fmt.Errorf("description: %w", err)
	}
	isSelect := field.Type == SetupFieldSelect
	switch {
	case isSelect && len(field.Options) == 0:
		return fmt.Errorf("a select needs options")
	case !isSelect && len(field.Options) > 0:
		return fmt.Errorf("options are only valid on a select")
	case field.Secret && (field.Type == SetupFieldSelect || field.Type == SetupFieldToggle || field.Type == SetupFieldTextList):
		return fmt.Errorf("a %s cannot be secret", field.Type)
	case field.Pattern != "" && field.Type != SetupFieldText && field.Type != SetupFieldTextList:
		return fmt.Errorf("pattern is only valid on text and text-list")
	case len(field.Pattern) > 256:
		return fmt.Errorf("pattern exceeds 256 bytes")
	case field.MaxLength < 0 || field.MaxLength > MaxLibrarySetupValueBytes:
		return fmt.Errorf("maxLength must be in [0, %d]", MaxLibrarySetupValueBytes)
	case field.MaxLength > 0 && (isSelect || field.Type == SetupFieldToggle):
		return fmt.Errorf("maxLength is not valid on a %s", field.Type)
	case field.MaxItems < 0 || field.MaxItems > MaxLibrarySetupListItems:
		return fmt.Errorf("maxItems must be in [0, %d]", MaxLibrarySetupListItems)
	case field.MaxItems > 0 && !field.IsList():
		return fmt.Errorf("maxItems is only valid on a list")
	case field.Search != "" && field.Type != SetupFieldURLList:
		return fmt.Errorf("search is only valid on a url-list")
	case field.Search != "" && !searchable[field.Search]:
		return fmt.Errorf("search names undeclared importer or search scraper %q", field.Search)
	case field.Default != "" && (field.IsSecret() || field.IsList()):
		return fmt.Errorf("a secret or list field cannot carry a default")
	}
	if field.Pattern != "" {
		if _, err := regexp.Compile(field.Pattern); err != nil {
			return fmt.Errorf("pattern is invalid: %w", err)
		}
	}
	seen := map[string]bool{}
	for _, option := range field.Options {
		if strings.TrimSpace(option.Value) == "" || seen[option.Value] {
			return fmt.Errorf("option values must be non-blank and unique")
		}
		if len(option.Value) > MaxLibrarySetupValueBytes || !utf8.ValidString(option.Value) {
			return fmt.Errorf("option values must be valid UTF-8 of at most %d bytes", MaxLibrarySetupValueBytes)
		}
		seen[option.Value] = true
		if strings.TrimSpace(option.Label.Resolve("")) == "" {
			return fmt.Errorf("option %q label is required", option.Value)
		}
		if err := validateLocaleString(option.Label); err != nil {
			return fmt.Errorf("option %q label: %w", option.Value, err)
		}
	}
	if field.Default != "" {
		if refusals := validateSetupValue(field, LibrarySetupValue{Name: field.Name, Value: field.Default}); len(refusals) > 0 {
			return fmt.Errorf("default is invalid: %s", refusals[0].Code)
		}
	}
	if cond := field.VisibleWhen; cond != nil {
		target, ok := earlier[cond.Field]
		switch {
		case !ok:
			return fmt.Errorf("visibleWhen must name an earlier field")
		case target.Type != SetupFieldSelect && target.Type != SetupFieldToggle:
			return fmt.Errorf("visibleWhen must name a select or toggle")
		case len(validateSetupValue(target, LibrarySetupValue{Name: target.Name, Value: cond.Equals})) > 0:
			return fmt.Errorf("visibleWhen value is not valid for %q", target.Name)
		}
	}
	return nil
}

// setupCredentialRefPattern is the server credential-store name a
// SetupCredential.Ref must match.
var setupCredentialRefPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// validateSetupCredential checks field's Credential declaration, recording
// its Ref in refs so a Library type names each ref once.
func validateSetupCredential(field LibrarySetupField, refs map[string]bool) error {
	cred := field.Credential
	if cred == nil {
		return nil
	}
	refuse := func(code, format string, args ...any) error {
		return &SetupCredentialError{Code: code, Reason: fmt.Sprintf(format, args...)}
	}
	scope := cred.EffectiveScope()
	switch {
	case field.Type != SetupFieldSecret || !field.Secret:
		return refuse(SetupCredentialRefusalScope, "a credential must be a %s field with Secret set", SetupFieldSecret)
	case scope != CredentialScopeServer && scope != CredentialScopeLibrary:
		return refuse(SetupCredentialRefusalScope, "scope %q is not %q or %q", cred.Scope, CredentialScopeServer, CredentialScopeLibrary)
	case cred.Ref == "" && scope == CredentialScopeServer:
		return refuse(SetupCredentialRefusalRef, "a server credential needs a ref")
	case cred.Ref != "" && !setupCredentialRefPattern.MatchString(cred.Ref):
		return refuse(SetupCredentialRefusalRef, "ref %q must match %s", cred.Ref, setupCredentialRefPattern)
	case cred.Ref != "" && refs[cred.Ref]:
		return refuse(SetupCredentialRefusalRef, "ref %q is declared by an earlier field", cred.Ref)
	case cred.SignupURL == "" && scope == CredentialScopeServer:
		return refuse(SetupCredentialRefusalSignup, "a server credential needs a signup URL")
	case cred.SignupURL == "" && len(cred.SignupLabel) > 0:
		return refuse(SetupCredentialRefusalSignup, "a signup label needs a signup URL")
	case cred.SignupURL != "" && !absoluteHTTPSURL(cred.SignupURL):
		return refuse(SetupCredentialRefusalSignup, "signup URL %q must be an absolute https URL", cred.SignupURL)
	case cred.SignupURL != "" && len(cred.SignupLabel) == 0:
		return refuse(SetupCredentialRefusalSignup, "a signup URL needs a signup label")
	case !field.Required && len(cred.Degraded) == 0:
		return refuse(SetupCredentialRefusalDegraded, "an optional credential needs a degraded line")
	}
	if err := validateLocaleString(cred.SignupLabel); err != nil {
		return refuse(SetupCredentialRefusalSignup, "signup label: %v", err)
	}
	if err := validateLocaleString(cred.Degraded); err != nil {
		return refuse(SetupCredentialRefusalDegraded, "degraded: %v", err)
	}
	if cred.Ref != "" {
		refs[cred.Ref] = true
	}
	return nil
}
