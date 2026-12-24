package sdk

// MaxNamingPresets is the maximum number of naming presets one bundle may declare.
const MaxNamingPresets = 16

var folderUnitModes = []string{
	"none",
	"dedicated-media-dir",
	"container-dir",
}

// FolderUnitModes returns the closed vocabulary for FileManagementSpec.FolderUnitMode.
func FolderUnitModes() []string { return copySlice(folderUnitModes) }

var companionSidecarKinds = []string{
	"metadata",
	"artwork",
	"lyrics",
	"caption",
	"interactive",
	"auxiliary",
}

// CompanionSidecarKinds returns the closed vocabulary for CompanionSidecarSpec.Kind.
func CompanionSidecarKinds() []string { return copySlice(companionSidecarKinds) }

var companionMatchModes = []string{
	"stem-exact",
	"stem-dot",
	"stem-suffix",
	"folder-fixed",
	"archive-internal",
	"header-referenced",
}

// CompanionMatchModes returns the closed vocabulary for CompanionSidecarSpec.MatchMode.
func CompanionMatchModes() []string { return copySlice(companionMatchModes) }

var tagWritebackFormats = []string{
	"id3v2",
	"vorbis",
	"mp4",
	"mkv",
	"exif",
	"xmp-embedded",
	"xmp-sidecar",
	"lrc-sidecar",
	"nfo-sidecar",
	"json-sidecar",
	"opf-sidecar",
}

// TagWritebackFormats returns the closed vocabulary for TagWritebackSpec.Formats
// and TagFieldMappingSpec.FormatKeys keys.
func TagWritebackFormats() []string { return copySlice(tagWritebackFormats) }

var tagMultiValueModes = []string{
	"repeat",
	"join-semicolon",
	"join-slash",
	"first",
}

// TagMultiValueModes returns the closed vocabulary for TagFieldMappingSpec.MultiValue.
func TagMultiValueModes() []string { return copySlice(tagMultiValueModes) }

// FileManagementSpec declares how Libraries bound to a plugin organize, name,
// match companion sidecars, write back tags, and check disk hygiene.
type FileManagementSpec struct {
	StorageBacked     bool                   `json:"storageBacked,omitempty"`
	Presets           []NamingPresetSpec     `json:"presets,omitempty"`
	FolderUnitMode    string                 `json:"folderUnitMode,omitempty"`
	CompanionSidecars []CompanionSidecarSpec `json:"companionSidecars,omitempty"`
	TagWriteback      *TagWritebackSpec      `json:"tagWriteback,omitempty"`
	HygieneRules      *DiskHygieneSpec       `json:"hygieneRules,omitempty"`
}

// NamingPresetSpec declares one plugin-owned file-naming template preset.
type NamingPresetSpec struct {
	ID          string       `json:"id"`
	DisplayName LocaleString `json:"displayName"`
	FamilyScope string       `json:"familyScope,omitempty"`
	MediaClass  string       `json:"mediaClass,omitempty"`
	Template    string       `json:"template"`
	Default     bool         `json:"default,omitempty"`
	// Alternatives lists preset IDs of the same spec that a host tries, in
	// order, before this preset. See [FileManagementSpec.PresetRenderer].
	Alternatives []string `json:"alternatives,omitempty"`
	// AppliesWhen limits the preset to Media whose declared fields hold exactly
	// these values. An empty value requires the field to be absent.
	AppliesWhen map[string]string `json:"appliesWhen,omitempty"`
}

// CompanionSidecarSpec declares how a companion sidecar file is matched and
// maintained alongside primary media files.
type CompanionSidecarSpec struct {
	Kind            string   `json:"kind"`
	MatchMode       string   `json:"matchMode"`
	Suffixes        []string `json:"suffixes,omitempty"`
	FixedNames      []string `json:"fixedNames,omitempty"`
	Extensions      []string `json:"extensions,omitempty"`
	RenameWithMedia bool     `json:"renameWithMedia,omitempty"`
	RewritePaths    bool     `json:"rewritePaths,omitempty"`
}

// TagWritebackSpec declares embedded and sidecar tag-writeback capabilities.
type TagWritebackSpec struct {
	Formats          []string              `json:"formats"`
	FieldMappings    []TagFieldMappingSpec `json:"fieldMappings,omitempty"`
	EmbedArtworkSlot string                `json:"embedArtworkSlot,omitempty"`
	SidecarWASMHook  bool                  `json:"sidecarWASMHook,omitempty"`
}

// TagFieldMappingSpec maps one template token source onto per-format tag keys.
type TagFieldMappingSpec struct {
	Source     string            `json:"source"`
	FormatKeys map[string]string `json:"formatKeys"`
	MultiValue string            `json:"multiValue,omitempty"`
	Writable   bool              `json:"writable,omitempty"`
}

// DiskHygieneSpec declares junk-file globs and unmatched-sidecar reporting.
type DiskHygieneSpec struct {
	JunkGlobs             []string `json:"junkGlobs,omitempty"`
	FlagUnmatchedSidecars bool     `json:"flagUnmatchedSidecars,omitempty"`
}
