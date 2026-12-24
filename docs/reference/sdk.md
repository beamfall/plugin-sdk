# package sdk

`import "github.com/beamfall/plugin-sdk"`

## Constants

```go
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
```

Host bounds for composable plugin extension declarations. Core and operator policy may impose lower ceilings per server or plugin.

```go
const (
	// MaxHomeRows bounds the Home row candidates one bundle may declare.
	MaxHomeRows = 8
	// MaxSuggestedHomeRows bounds how many of a bundle's Home rows may be
	// Suggested.
	MaxSuggestedHomeRows = 2
)
```

```go
const (
	// LibraryGroupLocal is content in folders on the server.
	LibraryGroupLocal = "local"
	// LibraryGroupRemote is content from the internet or a provider.
	LibraryGroupRemote = "remote"
)
```

Library type groups: where the content of a Library comes from.

```go
const (
	// LibrarySetupFolder scans one or more server folders.
	LibrarySetupFolder = "folder"
	// LibrarySetupFeed follows feeds and may save what they publish.
	LibrarySetupFeed = "feed"
	// LibrarySetupProvider connects to a provider such as a playlist and guide.
	LibrarySetupProvider = "provider"
)
```

Library setup kinds: the shape of the setup step.

```go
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
```

Library setup field types. Each has exactly one generic host renderer.

```go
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
```

Bounds on library type declarations and setup input.

```go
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
```

Setup credential refusal codes, carried by SetupCredentialError.Code.

```go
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
```

Setup refusal codes. A refusal names a field and a code, never a value.

```go
const (
	// MaxLiveSourceKeyBytes caps a LiveSource.Key.
	MaxLiveSourceKeyBytes = 128
	// MaxLocatorBytes caps a LiveSource.Locator.
	MaxLocatorBytes = 1024
	// MaxLineupSources caps the Live Sources in one lineup.
	MaxLineupSources = 5000
	// MaxSlotsPerLiveSource caps the Schedule Slots core keeps per Live
	// Source in one window.
	MaxSlotsPerLiveSource = 2000
	// MaxScheduleWindow is the longest ScheduleWindow core keeps or asks
	// for: 6 hours back plus 14 days ahead.
	MaxScheduleWindow = 14*24*time.Hour + 6*time.Hour
	// MaxOriginHeaders caps LiveOrigin.Headers.
	MaxOriginHeaders = 16
	// MinPeerBindingIDBytes is the shortest opaque host-issued peer-binding
	// identifier. Twenty-two base64url characters can carry 128 random bits.
	MinPeerBindingIDBytes = 22
	// MaxPeerBindingIDBytes caps a LiveOrigin.PeerBindingID.
	MaxPeerBindingIDBytes = 128
	// MaxLiveRequestTargetBytes caps a LiveOrigin.RequestTarget.
	MaxLiveRequestTargetBytes = 2048
)
```

Host bounds for live source data. Core refuses a whole lineup that breaks the key, locator or size bounds, and repairs schedule data that breaks the slot bounds by dropping or clipping slots (ADR-0244 D3).

```go
const (
	CategoryWatchState    = "watch-state"
	CategoryRatings       = "ratings"
	CategoryCollections   = "collections"
	CategorySubscriptions = "subscriptions"
	CategoryItemState     = "item-state"
)
```

Import-category vocabulary: the fixed set of data categories a foreign item can carry. A Source reports the subset it carries for a run via Categories(); the handler applies a category's state only when the run admits it.

```go
const (
	PlayerSpecCodeUnknownField              = "unknown-field"
	PlayerSpecCodeUnknownValue              = "unknown-value"
	PlayerSpecCodeInvalidType               = "invalid-type"
	PlayerSpecCodeOutOfBounds               = "out-of-bounds"
	PlayerSpecCodeMissingRequired           = "missing-required"
	PlayerSpecCodeDuplicate                 = "duplicate"
	PlayerSpecCodeSpeedStepsMissingOne      = "speed-steps-missing-one"
	PlayerSpecCodeContradiction             = "contradiction"
	PlayerSpecCodeEmptyTransport            = "empty-transport"
	PlayerSpecCodeNoNavigation              = "no-navigation"
	PlayerSpecCodeInvalidAction             = "invalid-action"
	PlayerSpecCodeHostileMore               = "hostile-more"
	PlayerSpecCodeAppliesToKind             = "applies-to-kind"
	PlayerSpecCodeAppliesToClass            = "applies-to-class"
	PlayerSpecCodeAmbiguousAppliesTo        = "ambiguous-applies-to"
	PlayerSpecCodeUnknownExtends            = "unknown-extends"
	PlayerSpecCodeInvalidID                 = "invalid-id"
	PlayerSpecCodeRequiredCapabilityNotUsed = "required-capability-not-used"
	// PlayerSpecCodeNewerSchemaVersion is a warning: the spec is ignored, the
	// bundle is not rejected.
	PlayerSpecCodeNewerSchemaVersion = "newer-schema-version"
)
```

Player Spec diagnostic codes. Each names one way a declared spec breaks the contract; ValidateBundle reports them in a \*PlayerSpecError. The codes and paths match core's validator and the vendored validation vectors.

```go
const (
	PlayerSpecSeverityError   = "error"
	PlayerSpecSeverityWarning = "warning"
)
```

Player Spec diagnostic severities.

```go
const (
	ProducerSchemaVersion     = 1
	MaxProducerInputs         = 4
	MaxProducerOutputs        = 4
	MaxProducerMediaTypes     = 16
	MaxProducerMediaTypeBytes = 255
	MaxProducerNameBytes      = 64
	MaxStagedFileBytes        = int64(64 << 30)
	MaxArtifactBytes          = int64(64 << 30)
	MaxOpaqueCapabilityBytes  = 4096
	MaxProducerJobIDBytes     = 128
	MaxStagingObjectBytes     = 256
	MaxCheckpointBytes        = 256 << 10
	MaxDisplayFilenameBytes   = 255
	MaxProvenanceComponents   = 32
	MaxProvenanceNotices      = 16
	MaxAttributionBytes       = 4096
	MaxProviderCPUUnits       = 256
	MaxProviderMemoryBytes    = int64(1 << 40)
	MaxProviderScratchBytes   = int64(8 << 40)
	MaxProviderWallSeconds    = int64(7 * 24 * 60 * 60)
)
```

Host ceilings for generic asynchronous producer declarations and values. Core may impose lower limits per server, plugin, action, input or provider.

```go
const (
	// DocumentKindChapters is a JSON chapters document; the host turns its
	// chapters into the Media item's chapter Markers.
	DocumentKindChapters = "chapters"
	// DocumentKindTranscript is a transcript (SRT, WebVTT, JSON segments,
	// HTML or plain text); the host serves it with the item's timed text.
	DocumentKindTranscript = "transcript"
)
```

Document kinds a ScraperSpec.DocumentMap may declare.

```go
const DefaultLibraryTypeID = "library"
```

DefaultLibraryTypeID is the ID of the synthesised type of a plugin that declares no LibraryTypes.

```go
const FeatureAudioStation = "audio-station"
```

FeatureAudioStation is the Bundle.FeatureEligibility capability that lets the first-party audio-station feature operate on Libraries bound to the declaring plugin.

```go
const FeatureLiveSource = "live-source"
```

FeatureLiveSource is the Bundle.FeatureEligibility capability that declares the plugin supplies a LiveSourceProvider for its Libraries, so core keeps a lineup and schedule for them and plays their Live Sources (ADR-0244).

```go
const FeatureParty = "party"
```

FeatureParty is the Bundle.FeatureEligibility capability that lets core run a party session (a shared request rotation with guests and stage screens, ADR-0237) over Libraries bound to the declaring plugin.

```go
const MaxAttributionNoticeBytes = 512
```

MaxAttributionNoticeBytes bounds one locale value of an Attribution Notice.

```go
const MaxChildDetails = 4
```

MaxChildDetails caps the ChildListing.Detail paths one level may declare.

```go
const MaxImportPageItems = 256
```

MaxImportPageItems is the largest page a StreamingSource may hand to its callback. Keeping the bound in the contract lets consumers apply arbitrarily large imports without retaining the complete source in memory.

```go
const MaxMediaSortFields = 4
```

MaxMediaSortFields bounds the keys one MediaSortSpec may list.

```go
const MaxNamingPresets = 16
```

MaxNamingPresets is the maximum number of naming presets one bundle may declare.

```go
const MaxVersionLabelLen = 64
```

MaxVersionLabelLen bounds ParsedMedia.VersionLabel in bytes.

```go
const MediaFieldKeyPrefix = "media."
```

MediaFieldKeyPrefix namespaces a FieldMap/ImpliedMediaFields key onto a declared Bundle.MediaFields FieldSpec: "media.\<name>" routes the resolved value through the Media typed-field side tables at identification time. The "entity." namespace is deliberately rejected — entity routing is EntityMap's job, not FieldMap's.

```go
const MediaKindName = "media"
```

MediaKindName is the reserved relation target naming the wire entity itself: relations run between Entities and Media.

```go
const MediaSubtitleSeparator = " · "
```

MediaSubtitleSeparator joins the rendered segments of a MediaSubtitle.

```go
const PlayerSpecSchemaVersion = 1
```

PlayerSpecSchemaVersion is the newest Player Spec schema this SDK validates (ADR-0246). A spec that declares a newer schemaVersion is ignored with a warning rather than rejected, so an older host never misrenders it.

```go
const SetupFieldFolders = "folders"
```

SetupFieldFolders is the refusal field name for the folder field.

```go
const SetupFieldUnknown = "unknown"
```

SetupFieldUnknown is the refusal field name for a submitted value whose name the spec does not declare. The submitted name is never echoed, since it may be a misplaced secret; Index is the value's position in LibrarySetupInput.Values.

```go
const Version = "0.7.1"
```

Version is the exact SDK semver identity embedded by a Core build.

## Variables

```go
var (
	// ErrInvalidLiveSource reports a LiveSource whose key or locator breaks
	// the host bounds.
	ErrInvalidLiveSource = errors.New("sdk: invalid live source")
	// ErrInvalidScheduleWindow reports a window that is empty, reversed or
	// longer than MaxScheduleWindow.
	ErrInvalidScheduleWindow = errors.New("sdk: invalid schedule window")
	// ErrInvalidLiveOrigin reports a LiveOrigin that core cannot open. Errors
	// wrapping it never contain the origin URL or a header value.
	ErrInvalidLiveOrigin = errors.New("sdk: invalid live origin")
	// ErrUnknownLocator is what Resolve returns, possibly wrapped, when the
	// locator no longer names a Live Source the provider can open. Core then
	// refuses the tune and refreshes the lineup rather than retrying.
	ErrUnknownLocator = errors.New("sdk: unknown live source locator")
)
```

```go
var (
	// ErrInvalidImportCheckpoint reports a malformed or out-of-range legacy
	// continuation token. StreamingSource implementations define their own
	// opaque token syntax and should wrap this error for invalid tokens.
	ErrInvalidImportCheckpoint = errors.New("sdk: invalid import checkpoint")
	// ErrInvalidImportPage reports a StreamingSource contract violation.
	ErrInvalidImportPage = errors.New("sdk: invalid import page")
)
```

```go
var (
	// ErrInvalidProducerSpec rejects an unbounded or malformed declaration.
	ErrInvalidProducerSpec = errors.New("sdk: invalid producer spec")
	// ErrInvalidStagedFile rejects unsafe or unauthenticated staged metadata.
	ErrInvalidStagedFile = errors.New("sdk: invalid staged file")
	// ErrInvalidProducerJob rejects an invocation that cannot be resumed or authorized safely.
	ErrInvalidProducerJob = errors.New("sdk: invalid producer job")
	// ErrInvalidGeneratedArtifact rejects output metadata that is not bound to validated bytes and provenance.
	ErrInvalidGeneratedArtifact = errors.New("sdk: invalid generated artifact")
)
```

```go
var ErrInvalidPlayerSpec = errors.New("invalid player spec")
```

ErrInvalidPlayerSpec is the sentinel every \*PlayerSpecError wraps.

## func ActionRiskLevels

```go
func ActionRiskLevels() []string
```

ActionRiskLevels returns the fixed risk vocabulary for Plugin Action Descriptors.

## func Archetypes

```go
func Archetypes() []string
```

Archetypes returns the fixed vocabulary bridging declared Entity Kinds to client rendering. Added rarely, in client releases.

## func ArtworkSlots

```go
func ArtworkSlots() []string
```

ArtworkSlots returns the fixed artwork slot vocabulary: poster, backdrop, thumb, logo, portrait, banner, clearart, disc, season-poster, and square (1:1, for album and podcast cover art).

## func AuthStyleForms

```go
func AuthStyleForms() []string
```

AuthStyleForms returns the fixed scraper auth-style vocabulary: the shapes a spec's AuthStyle may take, i.e. how the AuthRef secret is presented on requests. Three forms are parameterized by a name after the colon; the secret itself always comes from the CredentialSource, never the spec.

	"bearer"          Authorization: Bearer <secret> (the default)
	"header:<name>"   request header <name>: <secret> (X-Api-Key services)
	"query:<param>"   query parameter ?<param>=<secret> (TMDB v3 api_key)
	"login-bearer"    declarative token exchange (LoginSpec), then Bearer
	"signature:<name>" declarative per-request-signature archetype named
	                  <name> from SignatureArchetypes (SignatureSpec supplies
	                  the archetype's declared signing inputs; Podcast Index's
	                  X-Auth-Key/X-Auth-Date/Authorization SHA-1 triple)

## func AvailabilityValues

```go
func AvailabilityValues() []string
```

AvailabilityValues returns the closed vocabulary for the "availability" Source's Value: the media\_file-provenance band to surface.

## func BuiltinMediaFields

```go
func BuiltinMediaFields() []string
```

BuiltinMediaFields returns the closed set of bare FieldMap keys: the core Media descriptive metadata identification writes directly (UpdateMediaMetadata). A bare FieldMap/SearchFieldMap key outside this set is a load-time error — it would silently no-op at identification today (the typo trap). Plugin Media fields route through the "media." namespace (MediaFieldKeyPrefix), not as bare keys.

## func CalendarArtworkSlots

```go
func CalendarArtworkSlots() []string
```

CalendarArtworkSlots returns the closed vocabulary for CalendarSpec.ArtworkSlot: "poster" (2:3), "square" (1:1), and "thumb" (16:9). Empty means host default.

## func CalendarCardStyles

```go
func CalendarCardStyles() []string
```

CalendarCardStyles returns the closed vocabulary for CalendarSpec.CardStyle: "episode", "release", and "event". Empty means host default.

## func CardStyles

```go
func CardStyles() []string
```

CardStyles returns the fixed section and surface card-style vocabulary.

## func CompanionMatchModes

```go
func CompanionMatchModes() []string
```

CompanionMatchModes returns the closed vocabulary for CompanionSidecarSpec.MatchMode.

## func CompanionSidecarKinds

```go
func CompanionSidecarKinds() []string
```

CompanionSidecarKinds returns the closed vocabulary for CompanionSidecarSpec.Kind.

## func CompatibleWithSDK

```go
func CompatibleWithSDK(bundle Bundle, sdkVersion string) bool
```

CompatibleWithSDK reports whether sdkVersion (a released plugin-sdk semver, e.g. sdk.Version) falls within bundle's required \[SDKFloor, SDKCeiling] compat range and supported major. sdkVersion must be semver; malformed metadata is treated as incompatible rather than panicking.

## func ConfigFieldAllowsScope

```go
func ConfigFieldAllowsScope(field ConfigFieldSpec, scope string) bool
```

ConfigFieldAllowsScope reports whether field may be configured at scope.

## func ConfigScopes

```go
func ConfigScopes() []string
```

ConfigScopes returns the closed config field scope vocabulary.

## func ConflictStrategies

```go
func ConflictStrategies() []string
```

ConflictStrategies returns the fixed Importer conflict-resolution vocabulary. Only the additive strategy ships: source data fills gaps or advances strictly-ahead positions, never overwrites or downgrades Beamfall's own engagement, ratings, or collection membership.

## func ControlPolicies

```go
func ControlPolicies() []string
```

ControlPolicies returns the fixed Manager access posture vocabulary.

## func DirectoryValues

```go
func DirectoryValues() []string
```

DirectoryValues returns the closed vocabulary for the "directory" Source's Value: the external-directory query shape a Discover Section requests.

## func DocumentKinds

```go
func DocumentKinds() []string
```

DocumentKinds lists the document kinds a DocumentMap may declare.

## func EffectiveConfigScopes

```go
func EffectiveConfigScopes(field ConfigFieldSpec) []string
```

EffectiveConfigScopes returns field.Scopes when declared, or \["server"] by default when omitted.

## func FeatureEligibilityCapabilities

```go
func FeatureEligibilityCapabilities() []string
```

FeatureEligibilityCapabilities returns the closed vocabulary for Bundle.FeatureEligibility.

## func FieldTypes

```go
func FieldTypes() []string
```

FieldTypes returns the fixed Entity Kind field-schema vocabulary.

## func FilterableSourceKinds

```go
func FilterableSourceKinds() []string
```

FilterableSourceKinds returns the Source kinds that accept FieldFilters: the whole-catalog feeds, where "the items whose field equals this value" is a meaningful narrowing of an otherwise unscoped list.

## func FolderUnitModes

```go
func FolderUnitModes() []string
```

FolderUnitModes returns the closed vocabulary for FileManagementSpec.FolderUnitMode.

## func GPUPostures

```go
func GPUPostures() []string
```

GPUPostures returns the closed ResourceSpec GPU vocabulary.

## func GridProgressFilters

```go
func GridProgressFilters() []string
```

GridProgressFilters returns the playback progress filters a grid can select. "any" includes all progress states.

## func GridSortKeys

```go
func GridSortKeys() []string
```

GridSortKeys returns the fixed sort keys a grid can declare.

## func HomeRowKinds

```go
func HomeRowKinds() []string
```

HomeRowKinds returns the Section kinds a Home row may use: the subset of SectionKinds that renders as one row of items.

## func ImportCategories

```go
func ImportCategories() []string
```

ImportCategories returns the fixed Migration Wizard data-category vocabulary: the behavioral-state categories an Importer may declare it can carry. Importers never touch metadata, scraper output, file organization, or server settings — Beamfall re-scrapes content from its own scrapers. Categories are named by shape; the source system a plugin imports from is plugin data, never core vocabulary.

Note: the per-Media played-state category is shape-named "item-state" is used here instead — the per-Media played/new flag, domain-agnostic, because the core vocabulary firewall (TestVocab) forbids serial-content domain words.

	"watch-state"    resume positions + completion → engagement events
	"ratings"        numeric/star ratings → per-Profile ratings
	"collections"    playlists/collections → ordered Collections
	"subscriptions"  feed subscriptions → Subscriptions
	"item-state"     per-Media new/played flag (serial-content importers)

## func InputForms

```go
func InputForms() []string
```

InputForms returns the fixed Importer input vocabulary: how a user supplies the source the importer reads from.

## func LayoutArchetypes

```go
func LayoutArchetypes() []string
```

LayoutArchetypes returns the fixed vocabulary of detail-Layout shapes (generalized off Film & TV's five detail Layouts, named by shape rather than domain): "item" (a single entity's own detail — info, extras, related siblings), "container" (an entity holding child entities — info plus the child list), "ordered-children" (a container's ordered child list itself, e.g. one container-level's episode/track list), "person" (a person's detail, e.g. filmography), and "collection" (an ordered grid of sibling entities). Clients ignore unknown entries (invariant 3); added rarely, in client releases.

## func LayoutRoles

```go
func LayoutRoles() []string
```

LayoutRoles returns the fixed Layout role vocabulary, named by shape, never domain: "browse" is the home Layout plugin-bound Libraries open on (exactly one per bundle); "detail" Layouts render one entity's page (zero or more, each optionally bound to a declared Entity Kind so clients can pick the right detail Layout for an entity).

## func LibraryGroups

```go
func LibraryGroups() []string
```

LibraryGroups returns the closed LibraryTypeSpec.Group vocabulary.

## func LibraryIcons

```go
func LibraryIcons() []string
```

LibraryIcons returns the closed vocabulary for LibraryDefaults.Icon: the symbol names hosts accept for a Library icon. Which drawing stands for each name is the client's choice.

## func LibrarySetupFieldTypes

```go
func LibrarySetupFieldTypes() []string
```

LibrarySetupFieldTypes returns the closed LibrarySetupField.Type vocabulary.

## func LibrarySetupKinds

```go
func LibrarySetupKinds() []string
```

LibrarySetupKinds returns the closed LibrarySetupSpec.Kind vocabulary.

## func LocalFileScraperKind

```go
func LocalFileScraperKind(kind string) bool
```

LocalFileScraperKind reports whether a scraper kind reads from the Media's local file rather than a remote endpoint. Local-file kinds skip the https-endpoint and URL-template requirements (they have neither) and run as part of the scan pass, not the network identification pipeline.

## func MediaSubtitleFields

```go
func MediaSubtitleFields(segments []LocaleString) []string
```

MediaSubtitleFields returns the sorted, de-duplicated placeholder names the segments use, so a host reads only the values it renders.

## func MediaSubtitleLocales

```go
func MediaSubtitleLocales(segments []LocaleString) []string
```

MediaSubtitleLocales returns the sorted locale tags any segment declares, "en" always included when segments exist: the locales a host renders a locale-mapped subtitle for.

## func MediaSubtitleOrdinals

```go
func MediaSubtitleOrdinals() []string
```

MediaSubtitleOrdinals returns the structural ordinal names a MediaSubtitle placeholder may use besides declared Media fields. They mirror ParsedMedia's Sequence, Index and IndexEnd.

## func OptionalValueSourceKinds

```go
func OptionalValueSourceKinds() map[string][]string
```

OptionalValueSourceKinds returns the Source kinds whose Value parameter is optional, mapped to their closed value vocabulary. An empty Value on these kinds means unnarrowed: "next-up" with no Value lists every media class, and with "video" or "audio" lists only that class. No kind is in both this map and ValuedSourceKinds.

## func OrphanPolicies

```go
func OrphanPolicies() []string
```

OrphanPolicies returns the fixed vocabulary for EntityKind.OrphanPolicy: "retain" (the default) keeps an instance that has lost every Media relation, "gc" opts the kind into store-side orphan garbage collection.

## func ParseHintSources

```go
func ParseHintSources() []string
```

ParseHintSources returns the fixed ParsedMedia.HintSource vocabulary.

## func PermissionKinds

```go
func PermissionKinds() []string
```

PermissionKinds returns the Core-owned Integration Plugin permission vocabulary. These are Host/API grants, not public GraphQL auth scopes.

## func PlaybackAffordances

```go
func PlaybackAffordances() []string
```

PlaybackAffordances returns the fixed playback-affordances Section vocabulary. Clients derive the actual enabled/disabled state from playbackInfo.

## func PlayerSpecArtworkSlots

```go
func PlayerSpecArtworkSlots() []string
```

PlayerSpecArtworkSlots returns the audioStage.artworkSlot vocabulary: ArtworkSlots plus "none".

## func PlayerSpecCapabilityIDs

```go
func PlayerSpecCapabilityIDs() []string
```

PlayerSpecCapabilityIDs returns the sorted rendering capability IDs a spec may list in RequiredCapabilities: playerspec-\<field>-\<value> for every vocabulary value except "none" and the surfaces every client guarantees (play-pause, audio-subtitles and the info, audio and subtitles tabs).

## func PlayerSpecControls

```go
func PlayerSpecControls() []string
```

PlayerSpecControls returns the transport control vocabulary.

## func PlayerSpecHorizontalInputs

```go
func PlayerSpecHorizontalInputs() []string
```

PlayerSpecHorizontalInputs returns the inputs.horizontal vocabulary.

## func PlayerSpecHostMoreActions

```go
func PlayerSpecHostMoreActions() []string
```

PlayerSpecHostMoreActions returns the host actions \`more\` may list. A plugin Action is listed as "action:\<id>" instead.

## func PlayerSpecMarkerBehaviours

```go
func PlayerSpecMarkerBehaviours() []string
```

PlayerSpecMarkerBehaviours returns the markers.\* vocabulary.

## func PlayerSpecNextPreviousInputs

```go
func PlayerSpecNextPreviousInputs() []string
```

PlayerSpecNextPreviousInputs returns the inputs.nextPrevious vocabulary.

## func PlayerSpecOptions

```go
func PlayerSpecOptions() []string
```

PlayerSpecOptions returns the playbackOptions keys.

## func PlayerSpecPostPlayModes

```go
func PlayerSpecPostPlayModes() []string
```

PlayerSpecPostPlayModes returns the queue.postPlay vocabulary.

## func PlayerSpecPresets

```go
func PlayerSpecPresets() []string
```

PlayerSpecPresets returns the host preset names Extends may name.

## func PlayerSpecSegmentKinds

```go
func PlayerSpecSegmentKinds() []string
```

PlayerSpecSegmentKinds returns the Marker segment kinds markers keys on.

## func PlayerSpecSpeedRemember

```go
func PlayerSpecSpeedRemember() []string
```

PlayerSpecSpeedRemember returns the playbackOptions.speed.remember vocabulary.

## func PlayerSpecStages

```go
func PlayerSpecStages() []string
```

PlayerSpecStages returns the stage vocabulary: video, audio, auto.

## func PlayerSpecSubtitleLines

```go
func PlayerSpecSubtitleLines() []string
```

PlayerSpecSubtitleLines returns the audioStage.subtitleLine vocabulary.

## func PlayerSpecSystemSkipInputs

```go
func PlayerSpecSystemSkipInputs() []string
```

PlayerSpecSystemSkipInputs returns the inputs.systemSkip vocabulary.

## func PlayerSpecTabConditions

```go
func PlayerSpecTabConditions() []string
```

PlayerSpecTabConditions returns the sheet tab "when" vocabulary.

## func PlayerSpecTabs

```go
func PlayerSpecTabs() []string
```

PlayerSpecTabs returns the info sheet tab vocabulary.

## func PlayerSpecUpNextModes

```go
func PlayerSpecUpNextModes() []string
```

PlayerSpecUpNextModes returns the queue.upNext vocabulary.

## func PlayerSpecVerticalInputs

```go
func PlayerSpecVerticalInputs() []string
```

PlayerSpecVerticalInputs returns the inputs.vertical vocabulary.

## func ProviderIDVocabulary

```go
func ProviderIDVocabulary() []string
```

ProviderIDVocabulary returns the closed ProviderIDs key vocabulary. The "musicbrainz-\<entity>" entry is a template: any key of the form "musicbrainz-" plus a non-empty lowercase entity name is legal.

## func RatingScaleArchetypes

```go
func RatingScaleArchetypes() []string
```

RatingScaleArchetypes returns the fixed vocabulary for EntityKind.RatingScaleArchetype: the compiled-in shapes a container kind's rating scale takes. "ordered-certification" is an ordered scale plus ceiling (country × media-family × ordered certification values) backing per-Profile enforced filter ceilings and fail-closed unrated handling — the sole archetype needed today. Generic by shape: core reads only the declared archetype name; the scale's actual values (the certification levels, their order, and each instance's certification) are plugin data.

## func RelationCardinalities

```go
func RelationCardinalities() []string
```

RelationCardinalities returns the fixed relation-cardinality vocabulary: "one" means each target is claimed by at most one source entity for the relation (an item belongs to exactly one container), "many" (the default) places no constraint.

## func RenderMediaSubtitle

```go
func RenderMediaSubtitle(segments []LocaleString, locale string, lookup func(name string) (string, bool)) string
```

RenderMediaSubtitle renders a bundle's MediaSubtitle for one Media item in one locale. lookup returns the display text of a placeholder name (a declared Media field or a structural ordinal) and whether the item has a value; formatting numbers is the host's job. A segment whose placeholders are not all present is dropped; the rest join with MediaSubtitleSeparator. The result is empty when no segment renders.

## func ResumeProgressValues

```go
func ResumeProgressValues() []string
```

ResumeProgressValues returns the closed vocabulary for the "resume-progress" Source's Value: the band of the playback-progress axis to surface. Only "in-progress" is server-evaluated today (the full axis is unplayed/in-progress/played; the other bands have dedicated feeds — "played" is recently-played/most-played; "unplayed" has no engagement row).

## func ScraperKinds

```go
func ScraperKinds() []string
```

ScraperKinds returns the fixed scraper transport vocabulary (declarative fetch-and-map definitions). "http-json", "http-graphql", and "rss" fetch a remote document over the network. "exif" is the lone local-file kind: it reads embedded EXIF metadata from the image Media's own file — no endpoint, no network, no templates — so the scraper validation below exempts it from the https-endpoint and template requirements the network kinds carry.

## func SectionKinds

```go
func SectionKinds() []string
```

SectionKinds returns the fixed Section vocabulary: compiled client primitives, parameterized by card style, artwork slot, label, source.

## func SignatureArchetypes

```go
func SignatureArchetypes() []string
```

SignatureArchetypes returns the fixed vocabulary for the "signature:\<name>" AuthStyle's archetype name: the compiled-in per-request-signature shapes core knows how to compute. "podcast-index-sha1" is the Podcast Index v2 triple: headers \`X-Auth-Key: \<AuthRef api key>\` and \`X-Auth-Date: \<unix seconds>\`, plus \`Authorization: sha1(api-key + api-secret + X-Auth-Date)\` hex-encoded — computed fresh per request, never a static secret. Generic by shape: core reads only the declared archetype name and computes its fixed signing recipe; the actual key/secret come from the AuthRef CredentialSource, never the spec.

## func SourceKinds

```go
func SourceKinds() []string
```

SourceKinds returns the fixed Source vocabulary: bounded, server-evaluated item feeds Sections draw from. Grown rarely; clients ignore unknown kinds.

## func StoreSensitivities

```go
func StoreSensitivities() []string
```

StoreSensitivities returns the closed vocabulary for Bundle.StoreSensitivity — the plugin categories consumer app stores prohibit. Empty StoreSensitivity means no restriction.

## func StreamSource

```go
func StreamSource(
	ctx context.Context,
	source Source,
	checkpoint string,
	emit func(context.Context, []ForeignItem, string) error,
) error
```

StreamSource consumes source through StreamingSource when available. It validates page bounds and checkpoint progress and preserves an emit callback error exactly. A legacy Source is adapted into bounded callback pages, but its deprecated Items call still materializes the complete import.

## func SurfaceBindingKinds

```go
func SurfaceBindingKinds() []string
```

SurfaceBindingKinds returns the closed vocabulary of slot binding kinds.

## func SurfaceDensities

```go
func SurfaceDensities() []string
```

SurfaceDensities returns the closed vocabulary of presentation density hints.

## func SurfaceEmphases

```go
func SurfaceEmphases() []string
```

SurfaceEmphases returns the closed vocabulary of presentation emphasis hints.

## func SurfacePlacements

```go
func SurfacePlacements() []string
```

SurfacePlacements returns the closed vocabulary of placements a SurfaceSpec may target.

## func TagMultiValueModes

```go
func TagMultiValueModes() []string
```

TagMultiValueModes returns the closed vocabulary for TagFieldMappingSpec.MultiValue.

## func TagWritebackFormats

```go
func TagWritebackFormats() []string
```

TagWritebackFormats returns the closed vocabulary for TagWritebackSpec.Formats and TagFieldMappingSpec.FormatKeys keys.

## func TitleJoinRules

```go
func TitleJoinRules() []string
```

TitleJoinRules returns the fixed vocabulary for EntityKind.TitleJoinRule: the compiled-in archetypes for composing a display title when core spans multiple of a container kind's children into one Media (Film & TV's multi-episode file). "slash" joins each spanned child's title with " / " ("{E01 title} / {E02 title}"), the sole archetype needed today. Generic by shape: core reads only the declared archetype name and applies its compiled join; the child titles themselves stay plugin data.

## func TransformKinds

```go
func TransformKinds() []string
```

TransformKinds returns the fixed value-transform vocabulary: per-field post-processing of mapped FieldMap values, named by shape, never domain. Deliberately not a DSL — kinds are added rarely, when a real scraper needs one.

	"year-from-date"      YYYY-MM-DD… or RFC-822 date → "YYYY"
	"date-from-rfc822"    RFC-822 date (RSS pubDate) → "YYYY-MM-DD"
	"seconds-from-clock"  "HH:MM:SS"/"MM:SS"/plain seconds → seconds

## func ValidChildKeySegment

```go
func ValidChildKeySegment(v string) bool
```

ValidChildKeySegment reports whether v is safe to use as a single child listing path segment: non-empty, not "." or "..", and free of the path separators "/" and "\\" and the URL delimiters "?" and "#", whether written directly or percent-encoded (so "%2e%2e", "%5c" and "%3f" are refused as "..", "\\" and "?" are). Core must also check that the key was returned by the previous level and URL-escape it before substituting it.

## func ValidHintKey

```go
func ValidHintKey(key string) bool
```

ValidHintKey reports whether key contains between 1 and 32 ASCII lowercase letters, digits, or underscores.

## func ValidLiveRequestTarget

```go
func ValidLiveRequestTarget(target string) bool
```

ValidLiveRequestTarget reports whether target is a bounded origin-form HTTP request target that cannot choose network authority and does not use a recognized credential-carrier name. The target must be in wire form: printable ASCII, with anything else percent-encoded, exactly as the host will send it, so MaxLiveRequestTargetBytes bounds the bytes on the wire. Syntax cannot prove that an arbitrary value is not secret; Core must also enforce the binding's target policy.

## func ValidLiveSourceKey

```go
func ValidLiveSourceKey(key string) bool
```

ValidLiveSourceKey reports whether key is a non-empty, valid UTF-8 token of at most MaxLiveSourceKeyBytes bytes with no space or non-printable rune.

## func ValidLiveSourceLocator

```go
func ValidLiveSourceLocator(locator string) bool
```

ValidLiveSourceLocator reports whether locator is a usable opaque handle, matching core: non-empty, at most MaxLocatorBytes of printable UTF-8 with no spaces, and not an origin URL. A value containing "://" or "@" is refused so an origin address or credential never reaches core storage.

## func ValidParseHintSource

```go
func ValidParseHintSource(s ParseHintSource) bool
```

ValidParseHintSource reports whether s is a legal non-empty HintSource.

## func ValidPeerBindingID

```go
func ValidPeerBindingID(id string) bool
```

ValidPeerBindingID reports whether id is a bounded opaque ASCII reference a host can issue for an enrolled peer. Possession of an ID never authorizes an open; Core binds it to the server, plugin, Library and enrolled device.

## func ValidProviderIDKey

```go
func ValidProviderIDKey(key string) bool
```

ValidProviderIDKey reports whether key is a legal ProviderIDs provider name.

## func ValidVersionLabel

```go
func ValidVersionLabel(label string) bool
```

ValidVersionLabel reports whether label is a legal ParsedMedia.VersionLabel: empty, or trimmed non-blank valid UTF-8 of at most MaxVersionLabelLen bytes in which every rune is printable per unicode.IsPrint (the ASCII space is the only space allowed). Control, format and separator runes such as U+200B, U+2028, U+2029 and U+FEFF are rejected; a literal U+FFFD is accepted.

## func ValidateAuthStyle

```go
func ValidateAuthStyle(s string) bool
```

ValidateAuthStyle reports whether s is a legal ScraperSpec.AuthStyle value: the empty string (the documented "bearer" default — AuthStyleForms lists the template sentinels, not this contract-legal shorthand, so "" is valid even though it is absent from that slice), the bare forms ("bearer", "login-bearer"), or one of the three parameterized forms ("header:\<name>", "query:\<param>", "signature:\<name>") with its colon-suffixed name non-empty and not a literal template sentinel (a name containing "\<" or ">" is the AuthStyleForms placeholder copied verbatim, never a real header, parameter, or archetype name). A "query:\<param>" style is contract-legal but puts the secret in the request URL — logs, proxies, and browser history all see it — so callers choosing between forms should prefer "header:\<name>" or "bearer" wherever the upstream API supports it. A "signature:\<name>" style further requires \<name> to name a declared SignatureArchetypes entry — checked by ValidateBundle, not here, since that vocabulary is core-compiled rather than a shape this function alone can validate.

## func ValidateBundle

```go
func ValidateBundle(bundle Bundle) error
```

ValidateBundle checks a Bundle against the fixed SDK vocabularies and the declarative authoring invariants Core enforces before activating a plugin.

## func ValidateBundles

```go
func ValidateBundles(bundles []Bundle) error
```

ValidateBundles validates each bundle individually and then enforces the cross-plugin invariants a single ValidateBundle cannot see. Entity Kind names are a global namespace (store rows, relations, and Layouts key on the bare kind name), so two active plugins declaring the same kind name would collide on those rows; this rejects that. Bundles must carry distinct plugin IDs — a duplicate ID is itself a collision. It also rejects extension cycles and enforces parent-slot interface, SemVer, permission, resource, and child-count compatibility when a child's parent bundle is present.

## func ValidateConfigFieldValue

```go
func ValidateConfigFieldValue(field ConfigFieldSpec, raw string) error
```

ValidateConfigFieldValue checks whether raw satisfies field's declared type, required constraint, option list, numeric bounds, rune length, and pattern.

## func ValidateLibrarySetupInput

```go
func ValidateLibrarySetupInput(spec LibrarySetupSpec, input LibrarySetupInput) error
```

ValidateLibrarySetupInput checks input against spec: folder bounds, unknown and duplicate fields, required fields, value shapes, URL schemes, patterns, lengths, item counts and option membership. Fields hidden by VisibleWhen are neither required nor accepted. It returns a \*LibrarySetupError, whose refusals never quote a value, or nil.

## func ValidateLibraryTypeListings

```go
func ValidateLibraryTypeListings(specs []LibraryTypeSpec) error
```

ValidateLibraryTypeListings checks what a listing of library types carries without its bundle: at most MaxLibraryTypes types, unique lowercase-slug IDs, a display name and a matching one-line description, an icon from LibraryIcons, a group from LibraryGroups, a lowercase-slug family scope when set, and a Setup.Kind from LibrarySetupKinds. It ignores the setup's folders and fields. ValidateBundle applies it to Bundle.LibraryTypes before checking family scopes against Bundle.FamilyScopes and the full setup; the signed catalog index applies it to the listings it carries.

## func ValidateLookupByIDTemplates

```go
func ValidateLookupByIDTemplates(scraper ScraperSpec) error
```

ValidateLookupByIDTemplates checks a scraper's LookupByIDTemplate map: every key is a ProviderIDVocabulary provider, every template is non-blank and contains the {id} placeholder, and a local-file scraper kind declares none (it has no endpoint to resolve an ID against). A nil or empty map is valid — the field is optional and a scraper omitting it is unchanged.

## func ValidateParseHints

```go
func ValidateParseHints(m ParsedMedia) error
```

ValidateParseHints checks the Hints key, count, and value size limits, and the ProviderIDs/HintSource pairing. An empty ProviderIDs map requires an empty HintSource. A populated map requires a recognized HintSource, recognized provider keys, and non-empty ID values.

## func ValidateSurfaceSpecs

```go
func ValidateSurfaceSpecs(pluginID ID, bundle Bundle) error
```

ValidateSurfaceSpecs checks every SurfaceSpec declared on bundle against the Beamfall-owned template registry, placement cardinality bounds, declared bundle artifacts, and the anti-markup copy firewall.

## func ValidateVersionLabel

```go
func ValidateVersionLabel(m ParsedMedia) error
```

ValidateVersionLabel checks the VersionLabel contract on a parse result.

## func ValuedSourceKinds

```go
func ValuedSourceKinds() map[string][]string
```

ValuedSourceKinds returns the Source kinds that require a Value parameter, mapped to their closed value vocabulary. Kinds whose Value is optional are in OptionalValueSourceKinds; a kind in neither map takes no Value.

## func WatchedByAnyProfileValues

```go
func WatchedByAnyProfileValues() []string
```

WatchedByAnyProfileValues returns the closed vocabulary for the "watched-by-any-profile" Source's Value.

## type ActionSpec

```go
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
```

ActionSpec is one server-performed Plugin Action Descriptor.

## type ArtifactProvenance

```go
type ArtifactProvenance struct {
	Role              string             `json:"role"`
	Name              string             `json:"name"`
	Version           string             `json:"version"`
	SHA256            string             `json:"sha256"`
	LicenseExpression string             `json:"licenseExpression"`
	Attribution       string             `json:"attribution,omitempty"`
	Notices           []ProvenanceNotice `json:"notices,omitempty"`
}
```

ArtifactProvenance binds one component involved in generating an artifact. Components include code, model, voice, dataset or converter artifacts; Role is plugin-owned shape data rather than a closed SDK vocabulary.

### func (ArtifactProvenance) Validate

```go
func (p ArtifactProvenance) Validate() error
```

Validate checks one provenance component.

## type Attribution

```go
type Attribution struct {
	Text LocaleString
	URL  string
	// Notice is the optional provider-mandated sentence (for example TMDB's
	// "uses the TMDB API but is not endorsed or certified by TMDB"), a locale
	// map with an "en" anchor, shown with the credit where the provider's terms
	// ask for it. Empty means the provider mandates none.
	Notice LocaleString
}
```

Attribution is a data source's required credit as pure data: the text clients show (a locale map with an "en" anchor) and the https link it points at. Clients render it next to metadata the source provided and in their credits view.

## type Bundle

```go
type Bundle struct {
	ID      ID
	Version string
	// SDKFloor is the required minimum plugin-sdk semver this bundle supports.
	// Its major version declares the supported SDK major and must match
	// SDKCeiling. Core rejects bundles whose floor is newer than the SDK it
	// embeds.
	SDKFloor string
	// SDKCeiling is the required maximum plugin-sdk semver this bundle declares
	// compatibility with (the upper end of the listing-manifest compat
	// range). It must be >= SDKFloor and
	// share its major version; a registry rejects a listing whose range
	// excludes the SDK version it targets or lacks producer-owned conformance
	// evidence for the exact plugin and SDK versions.
	SDKCeiling string
	// DisplayName is the plugin's human name, as a locale map.
	DisplayName LocaleString
	// MediaLabel is the display label clients render for the wire entity
	// `Media` inside this plugin's Libraries ("Media" stays the schema
	// name). A locale map.
	MediaLabel LocaleString
	// MediaClasses this plugin's Libraries hold ("video", "audio", "image").
	MediaClasses []string
	// Accent is the optional Library accent color ("#RRGGBB") for Libraries
	// bound to this plugin (a theme token; see the design system's "Library
	// accents"). Clients normalize it into tint/focus variants — it never
	// changes type, spacing, focus behavior, or motion. Empty means the
	// client default.
	Accent string
	// StoreSensitivity declares whether this plugin's surfaces would violate
	// consumer app-store content policy: "adult" for adult-content plugins, "acquisition-adjacent"
	// for acquisition tooling. Store-distributed clients (App Store / Play)
	// suppress Libraries, navigation, and Layouts declared by a sensitive
	// plugin; empty means no store restriction. Shape-named core vocabulary
	// (StoreSensitivities); declaring it is a *floor*, not a substitute for
	// the structural client-side denylist of known first-party sensitive
	// plugin IDs.
	StoreSensitivity string
	// IdentificationPolicy declares whether Core may automatically identify
	// scanned media for this plugin. Empty means "auto"; "queue" routes scans
	// into the manual identification queue.
	IdentificationPolicy IdentificationPolicy
	// MediaFields declares typed fields on the wire entity Media itself,
	// against the same FieldTypes vocabulary as Entity Kind fields. Field
	// values are plugin data, assigned at identification/parse time — core
	// stores and serves them without interpreting any value. By convention
	// a plugin that subdivides its Media declares a text field named
	// "class" whose values key MediaClassLabels.
	MediaFields []FieldSpec
	// MediaSorts declares plugin-named multi-field orders over MediaFields
	// that clients may offer beside the built-in sorts (see MediaSortSpec).
	// Hosts that predate it ignore the list.
	MediaSorts []MediaSortSpec
	// LockableMediaFields declares which Media fields accept a per-field user
	// lock ("user edits outrank all sources"). Each entry is a
	// FieldMap-shaped key — a BuiltinMediaFields name ("summary", "year") or a
	// declared plugin field under the MediaFieldKeyPrefix namespace
	// ("media.<name>") — naming a field identification may write but a locked
	// value freezes against every future scraper/importer write. Declarative
	// only: the SDK records which fields are lockable, the core store owns the
	// lock state and write-time enforcement. A field absent from this list
	// carries no lock seam.
	LockableMediaFields []string
	// MediaClassLabels overrides MediaLabel per value of the conventional
	// "class" Media field: declared class value → display label. Values a
	// plugin leaves unmapped fall back to MediaLabel.
	MediaClassLabels map[string]LocaleString
	// MediaSubtitle declares how a client tells sibling Media apart: ordered
	// segments, each a locale-mapped template whose {name} placeholders name a
	// structural ordinal (MediaSubtitleOrdinals: "sequence", "index",
	// "index-end") or a declared text or number MediaFields entry. A host
	// renders it per item with RenderMediaSubtitle: a segment whose
	// placeholders are not all present is dropped and the rest join with
	// " · ". Empty means the plugin declares no subtitle.
	MediaSubtitle []LocaleString
	// CertificationScale is the plugin's ordered certification scale:
	// the values of the conventional text Media field
	// "certification", ordered low→high. A Profile policy ceiling against
	// this scale filters Media ranked above it from that Profile's reads,
	// server-side, composed with reveal filtering. The scale is shape-named
	// core vocabulary; the values are plugin data. Declaring a scale
	// requires declaring the "certification" text Media field.
	CertificationScale []string
	// LibraryTypes declares the kinds of Library this plugin offers and what
	// the owner enters to create one (ADR-0248). Hosts render the choice and
	// the setup step generically. Empty means one folder type synthesised by
	// EffectiveLibraryTypes.
	LibraryTypes []LibraryTypeSpec `json:",omitempty"`
	// LibraryDefaults seeds new Libraries bound to this plugin (a Manager
	// can still override per Library).
	LibraryDefaults LibraryDefaults
	// InteractiveSidecars are the lowercase file extensions (no dot) this
	// plugin recognises as INTERACTIVE-control sidecar tracks: an
	// external sibling file discovered at scan and served behind a Stream Token
	// as raw bytes, distinct from the Core caption sidecar (.srt/.vtt → WebVTT).
	// "Interactive sidecar" is shape-named Core vocabulary; the extension VALUES
	// are plugin data (Core never names them). Scan records a matching sibling
	// as a store sidecar of the interactive kind; a plugin that declares none
	// simply contributes no interactive sidecars.
	InteractiveSidecars []string
	// Engagement declares the plugin's engagement posture.
	Engagement  Engagement
	EntityKinds []EntityKind
	// CreditRoles declares up to 16 roles for person source filters and grid
	// sorts. Role IDs are unique within this bundle. Empty declares no roles.
	CreditRoles []CreditRoleSpec `json:",omitempty"`
	// Layouts are the bundle's declarative Layouts: exactly one "browse"
	// (the home Layout for plugin-bound Libraries) plus any number of
	// "detail" Layouts, addressable by stable ID for entity detail views.
	Layouts []LayoutSpec
	// HomeRows declares up to MaxHomeRows Home row candidates, at most
	// MaxSuggestedHomeRows of them Suggested (ADR-0251 §3.4). Empty declares
	// none; hosts that predate the field ignore it.
	HomeRows []HomeRowSpec `json:",omitempty"`
	Scrapers []ScraperSpec
	// EmbeddedTagHints maps exact, non-blank ParseProbe.Tags names to distinct
	// plugin-chosen hint keys (ValidHintKey), with at most 16 mappings. The
	// host reads the embedded tags and fills absent or empty ParsedMedia.Hints
	// entries from non-empty tag values, then validates the resulting hints.
	EmbeddedTagHints map[string]string `json:",omitempty"`
	// Importers are this plugin's Migration Wizard sources: the
	// declarative Importer Extension Point, parallel to Scrapers. Each entry
	// declares one source system the plugin can import behavioral state from.
	// Core never hardcodes a source-system name — it reads this list from the
	// activated bundles to build the wizard's source menu. A plugin that
	// declares none is simply absent from the wizard.
	Importers []ImporterSpec
	// ConfigFields declares non-secret, typed plugin configuration the Console
	// may edit. Secrets stay in secure stores via AuthRef or plugin-scoped
	// secret seams; these values persist in Core operational config.
	ConfigFields []ConfigFieldSpec
	// Permissions declares the Core-owned Integration Host/API permissions this
	// plugin may request. Plugins choose from the closed vocabulary below; they
	// never define auth scopes.
	Permissions []PermissionSpec
	// Actions are server-performed Plugin Action Descriptors. Clients render
	// trusted controls from this data and call Core back; they never execute
	// downloaded plugin UI code.
	Actions []ActionSpec
	// ControlPolicy is the Manager access posture for this plugin's action
	// surface. Empty means "manager-enabled".
	ControlPolicy string
	// FamilyScopes are the optional Library family scopes this plugin offers:
	// the set of Library "types" a manager picks at creation
	// time for a plugin-bound Library. "Family scope" is shape-named core
	// vocabulary; the scope *values* are plugin data (the Film & TV plugin
	// offers "films", "tvshows", "mixed"). Core stores the chosen value
	// opaquely on the Library row and never interprets it — identification
	// reads it to fix classification deterministically rather than guessing.
	// A plugin that declares none simply offers no creation-time scope choice
	// (an unset scope preserves today's per-file behavior).
	FamilyScopes []FamilyScopeSpec
	// ScrobbleMatch declares the plugin-owned relation slugs the generic
	// scrobble-import match chain reads, so core/migrate confirms an imported
	// play's artist/album without hardcoding a music relation name (the
	// matcher receives plugin-owned relation selectors). Nil for
	// plugins that import no scrobble history. Core reads the names off the
	// activated bundle and passes them to the matcher as data — shape-named
	// core vocabulary, plugin-data values (invariant #1).
	ScrobbleMatch *ScrobbleMatchSpec
	// ScrobbleTarget declares how Media in this plugin map to the bounded,
	// shape-named target vocabulary consumed by scrobble adapters. A plugin
	// either declares one Default hint for every Media item, or names one of
	// its text MediaFields and maps exact plugin-owned values to hints. Missing
	// and unmapped values have no implicit fallback and therefore fail closed.
	ScrobbleTarget *ScrobbleTargetSpec
	// Interop declares how this plugin's catalog presents to external
	// automation tools through Core's read-only compatibility surfaces: the
	// item type each Media and container Entity carries, and the collection
	// token each Library family scope carries. Nil means the plugin's
	// Libraries are not offered on those surfaces.
	Interop *InteropSpec
	// LabelMaps map literal AI labels to this plugin's vocabulary. A plugin
	// that declares none contributes no AI label mappings.
	LabelMaps []LabelMapSpec
	// FeatureEligibility declares which optional first-party product features may
	// operate on Libraries bound to this plugin. Entries are closed SDK
	// vocabulary; plugin data remains in the bundle.
	FeatureEligibility []string
	// PartyTerms names a party session's parts in this plugin's words. Nil,
	// or any unset term, means the host's neutral words. Declaring it
	// requires FeatureParty in FeatureEligibility.
	PartyTerms *PartyTerms `json:",omitempty"`
	// ExtensionPoints declares typed, bounded extension slots this plugin
	// exposes for child plugins. A bundle declaring Extends must leave this
	// empty (depth-1 composition).
	ExtensionPoints []ExtensionPointSpec `json:",omitempty"`
	// Extends binds this child plugin to one extension point on a parent
	// plugin. A bundle declaring Extends must not declare ExtensionPoints.
	Extends *ExtensionBindingSpec `json:",omitempty"`
	// Surfaces declares optional host-rendered declarative template bindings
	// across fixed placements (core-204). Plugins supply bounded data only,
	// never HTML, scripts, styles, or custom views.
	Surfaces []SurfaceSpec `json:",omitempty"`
	// PlayerSpecs declares how the host player presents this plugin's plays
	// (ADR-0246): transport, inputs, info sheet, playback options, queue,
	// markers and overflow entries, each from a closed shape-named
	// vocabulary. Empty keeps the host's stream-shape defaults. ValidateBundle
	// rejects invalid specs with a *PlayerSpecError.
	PlayerSpecs []PlayerSpec `json:",omitempty"`
	// Calendar declares whether Libraries bound to this plugin appear on the
	// Calendar and how Core queries, projects, and renders their dated items.
	// Nil means the plugin's Libraries are absent from the Calendar.
	Calendar *CalendarSpec `json:"calendar,omitempty"`
	// SupportsPreviewClips declares whether Libraries bound to this plugin offer
	// the Preview clips option and hover-preview clip generation; false by
	// default so audio/image/karaoke plugins omit it.
	SupportsPreviewClips bool `json:"supportsPreviewClips,omitempty"`
	// FileManagement declares how Libraries bound to this plugin organize,
	// name, sidecar-match, tag-writeback, and hygiene-check files on disk.
	// Nil means the plugin declares no file-management specification.
	FileManagement *FileManagementSpec `json:"fileManagement,omitempty"`
}
```

Bundle is one plugin's complete declarative contribution. Pure data.

### func (Bundle) BrowseLayout

```go
func (b Bundle) BrowseLayout() (LayoutSpec, bool)
```

BrowseLayout returns the bundle's browse Layout — the home Layout plugin-bound Libraries open on — and whether one was found. Validation guarantees exactly one exists; an unvalidated bundle without one yields the zero LayoutSpec and ok=false.

### func (Bundle) EntityFieldTypes

```go
func (b Bundle) EntityFieldTypes(kind string) map[string]string
```

EntityFieldTypes indexes the named Entity Kind's declared field names → declared types — the shape entity hydration parses an EntityMap.FieldMap's resolved values against. An undeclared kind yields an empty map.

### func (Bundle) FamilyScopeValid

```go
func (b Bundle) FamilyScopeValid(value string) bool
```

FamilyScopeValid reports whether value is a family scope this bundle offers. The empty string is always valid — an unset scope means "no creation-time choice", which preserves the plugin's default per-file behavior.

### func (Bundle) MediaFieldTypes

```go
func (b Bundle) MediaFieldTypes() map[string]string
```

MediaFieldTypes indexes the bundle's declared Media field names → declared types, the shape ClassifyMediaFieldKey resolves "media.\<name>" keys against.

## type CalendarProjectionSpec

```go
type CalendarProjectionSpec struct {
	StatusField    string       `json:"statusField"`
	ActiveStatuses []string     `json:"activeStatuses"`
	DateField      string       `json:"dateField"`
	LookbackDays   int          `json:"lookbackDays,omitempty"`
	MaxFuture      int          `json:"maxFuture,omitempty"`
	ExpectedLabel  LocaleString `json:"expectedLabel,omitempty"`
}
```

CalendarProjectionSpec declares how Core projects recurring future entries from existing dated Media items and active container status fields.

## type CalendarSpec

```go
type CalendarSpec struct {
	Enabled          bool                    `json:"enabled"`
	DateFields       []string                `json:"dateFields,omitempty"`
	EntityDateFields []string                `json:"entityDateFields,omitempty"`
	DefaultSelected  bool                    `json:"defaultSelected,omitempty"`
	GroupByContainer bool                    `json:"groupByContainer,omitempty"`
	ArtworkSlot      string                  `json:"artworkSlot,omitempty"`
	CardStyle        string                  `json:"cardStyle,omitempty"`
	Label            LocaleString            `json:"label,omitempty"`
	Projection       *CalendarProjectionSpec `json:"projection,omitempty"`
}
```

CalendarSpec declares whether Libraries bound to this plugin appear on the Calendar and how Core queries, projects, and renders their dated items.

## type Candidate

```go
type Candidate struct {
	ID      string
	Title   string
	Summary string
	Year    int
	Artwork map[string]string
	// Sequence and Index are the candidate's ordinal position when the source
	// carries item-level identity (0 = not carried, for a source that predates
	// SequencePresent/IndexPresent below), the candidate-side counterparts of
	// ParsedMedia.Sequence/Index so a MatchScorer can agree/disagree with the
	// parse. Note the deliberate asymmetry: the parsed-side Sequence is
	// decimal-compatible TEXT (it can carry "4.5"), while the candidate side is
	// an integer ordinal — a scorer comparing the two must parse the text side
	// and cannot expect ordinal agreement for fractional positions. Named by
	// shape (never by domain), the same firewall the parsed twin keeps.
	Sequence int
	Index    int
	// SequencePresent and IndexPresent are true when the source explicitly
	// carried Sequence/Index for this candidate — the presence counterpart of
	// the "0 = not carried" convention above, so a genuine ordinal 0 (e.g. a
	// zero-indexed opener) stays distinguishable from "the source carries no
	// item-level identity at all". A candidate producer built before these
	// fields existed leaves them at their zero value (false), which preserves
	// its prior 0-means-absent behavior unchanged: it is source-compatible,
	// not a breaking change. A producer that does carry a genuine ordinal 0
	// must set the matching Present field to true for a scorer to tell the two
	// cases apart.
	SequencePresent bool
	IndexPresent    bool
	// Popularity is the source's relative popularity signal (e.g. TMDB's
	// popularity), 0 when the source carries none. It is a tiebreak-only input:
	// a MatchScorer may nudge ranking between otherwise-equal candidates by it,
	// but it must never let a wrong-title or wrong-year candidate outrank a
	// right one.
	Popularity float64
	// OriginCountries are the ISO 3166-1 alpha-2 codes of the candidate's
	// origin (e.g. "US", "GB"), nil when the source carries none. A scorer may
	// use them to separate same-title series from different countries; they
	// never replace a title or year match.
	OriginCountries []string
	// SeasonCount is the number of seasons the source reports for a serial
	// candidate, 0 when it carries none. Like OriginCountries it is a
	// tie-breaker input only.
	SeasonCount int
}
```

Candidate is one identification candidate from a scraper search.

## type ChildListing

```go
type ChildListing struct {
	// Level is the client-facing lower-kebab label, unique within Children.
	Level string
	// ListTemplate is an endpoint-relative path with an optional query. It
	// may use {id} for the search candidate and {config.<name>} for declared
	// config fields. Every level after the first must use at least one of
	// {parent}, {sequence}, or {index} from the previous row. The first level
	// cannot use those placeholders.
	ListTemplate string
	// GroupsPath optionally identifies an array of groups in the response,
	// in the CandidatesPath dialect ("media" for a release's discs). When set,
	// ItemsPath resolves inside each group, rows flatten in group order and
	// then item order, and MaxItems caps the total. Empty means ItemsPath
	// resolves against the response itself.
	GroupsPath string `json:",omitempty"`
	// GroupSequence is the optional group-relative path whose scalar becomes
	// the Sequence of every row in that group (a disc's "position"). Requires
	// GroupsPath; mutually exclusive with Sequence.
	GroupSequence string `json:",omitempty"`
	// ItemsPath identifies the response array in the CandidatesPath dialect,
	// including "$" for a bare array and terminal filter-all predicates.
	ItemsPath string
	// Key is the row-relative path to the value substituted as {parent}.
	Key string
	// Label is the row-relative path to the display label.
	Label string
	// Sequence is the optional row-relative path to an ordinal sequence.
	Sequence string `json:",omitempty"`
	// Index is the optional row-relative path to an ordinal index.
	Index string `json:",omitempty"`
	// Year is an optional row-relative path to a year or date.
	Year string `json:",omitempty"`
	// Artwork is an optional row-relative path to an artwork path or URL,
	// resolved with the scraper's ArtworkBaseURL.
	Artwork string `json:",omitempty"`
	// Detail lists up to MaxChildDetails row-relative paths whose values tell
	// otherwise alike rows apart ("country", "media.0.format",
	// "release-group.primary-type"). Each resolved non-blank scalar becomes one
	// ChildRow detail string, in declaration order; an unresolved path adds
	// nothing.
	Detail []string `json:",omitempty"`
	// MaxItems caps rows returned at this level. Zero selects the default
	// of 200, and the maximum is 500.
	MaxItems int `json:",omitempty"`
	// PageSize enables offset pagination for flat lists. Set it to the
	// provider's page size (1–100) and include {offset} in ListTemplate.
	// Core starts at zero and increments by PageSize until a short page
	// or the total MaxItems cap. Zero selects a single request.
	PageSize int `json:"pageSize,omitempty"`
}
```

ChildListing describes one level of rows below a scraper search candidate.

## type ClientAuthSpec

```go
type ClientAuthSpec struct {
	// AuthRef names the secret-store entry holding the personal key: a plain
	// credential name, distinct from the scraper's AuthRef and its login
	// refs.
	AuthRef string
	// AuthStyle is "query:<param>" or "header:<name>". It must not name the
	// header or query parameter the scraper's own AuthStyle uses.
	AuthStyle string
	// CredentialHelp presents the personal key to the owner ("Personal
	// fanart.tv key"). Nil keeps the default key presentation.
	CredentialHelp *CredentialHelp `json:",omitempty"`
}
```

ClientAuthSpec is a scraper's optional per-owner personal credential, sent in addition to the scraper's AuthRef (the project key).

## type CollectionMember

```go
type CollectionMember struct {
	// Present is true when the parser populated a static-collection membership
	// for this item, so "no membership" is distinguishable from membership at
	// position 0.
	Present bool
	// Name is the collection's title — the grouping key memberships are
	// collected under. Required whenever Present.
	Name string
	// Position is this item's zero-based order within the collection, the
	// ordering key that reconstructs the source's playlist order.
	Position int
}
```

CollectionMember is this foreign item's ordered position in one static (non-rule-driven) collection/playlist the source recorded (playlists and collections import as ordered Collections) — distinct from SmartCollection above, which covers the rule-driven case the seam still cannot import member-by-member. The source yields one CollectionMember per (item, collection) membership; the handler groups memberships that share a Name and orders them by Position to reconstruct the collection, using each member item's own Path/ExternalIDs as its identity — no separate member identity list is needed here.

## type CompanionSidecarSpec

```go
type CompanionSidecarSpec struct {
	Kind            string   `json:"kind"`
	MatchMode       string   `json:"matchMode"`
	Suffixes        []string `json:"suffixes,omitempty"`
	FixedNames      []string `json:"fixedNames,omitempty"`
	Extensions      []string `json:"extensions,omitempty"`
	RenameWithMedia bool     `json:"renameWithMedia,omitempty"`
	RewritePaths    bool     `json:"rewritePaths,omitempty"`
}
```

CompanionSidecarSpec declares how a companion sidecar file is matched and maintained alongside primary media files.

## type ConfigCondition

```go
type ConfigCondition struct {
	Field  string `json:"field"`
	Equals string `json:"equals"`
}
```

ConfigCondition declares when a ConfigFieldSpec is active/visible based on another field's effective value within the same config slice.

## type ConfigFieldSpec

```go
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
```

ConfigFieldSpec declares one operator-editable configuration field of a plugin (or one input field of an ActionSpec). Its Type reuses the small FieldTypes vocabulary so clients already know how to render and validate the value shape.

## type ConfigOption

```go
type ConfigOption struct {
	Value string
	Label LocaleString
}
```

ConfigOption constrains a config field to one selectable value.

## type ContextFilenameParser

```go
type ContextFilenameParser interface {
	FilenameParser
	ParseWithContext(path string, probe ParseProbe, context ParseContext) (ParsedMedia, bool)
}
```

ContextFilenameParser is the optional additive FilenameParser extension for parsers that can use bounded scan-owned context. ParseWithContext MUST return the same result as Parse when context is zero or contains an unrecognized value. Existing parsers and callers continue to use FilenameParser unchanged.

## type CredentialHelp

```go
type CredentialHelp struct {
	// Label names what the owner enters ("Subscriber PIN"); an "en" anchor
	// is required.
	Label LocaleString
	// HelpURL optionally links to where the owner obtains it; an absolute
	// https URL. Requires HelpLabel.
	HelpURL string
	// HelpLabel is the link text for HelpURL ("Subscribe at thetvdb.com").
	HelpLabel LocaleString
	// SignupURL optionally links to where the owner signs up for a key, the
	// same link a LibrarySetupField's SetupCredential.SignupURL presents; an
	// absolute https URL.
	SignupURL string `json:",omitempty"`
}
```

CredentialHelp presents a scraper's AuthRef credential to the owner.

## type CredentialScope

```go
type CredentialScope string
```

CredentialScope says where a setup credential's value lives.

```go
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
```

## type CreditRoleSpec

```go
type CreditRoleSpec struct {
	// ID is the lowercase slug used by credits, source filters, and grid sorts.
	ID string
	// Label is the required localized display name, with an English fallback.
	Label LocaleString
}
```

CreditRoleSpec declares one plugin-owned role on a person credit.

## type DirectoryMediaFileCount

```go
type DirectoryMediaFileCount string
```

DirectoryMediaFileCount is bounded evidence about how many media files share the current file's directory. It deliberately carries only the shape needed by parsers, never an exact unbounded count or sibling names.

```go
const (
	// DirectoryMediaFileCountUnknown means directory evidence was absent,
	// incomplete, or not recognized. It is the zero value for compatibility.
	DirectoryMediaFileCountUnknown DirectoryMediaFileCount = ""
	// DirectoryMediaFileCountSingle means the current file is the directory's
	// only media file.
	DirectoryMediaFileCountSingle DirectoryMediaFileCount = "single"
	// DirectoryMediaFileCountMultiple means the directory contains at least two
	// media files. The exact count is intentionally saturated away.
	DirectoryMediaFileCountMultiple DirectoryMediaFileCount = "multiple"
)
```

## type DiskHygieneSpec

```go
type DiskHygieneSpec struct {
	JunkGlobs             []string `json:"junkGlobs,omitempty"`
	FlagUnmatchedSidecars bool     `json:"flagUnmatchedSidecars,omitempty"`
}
```

DiskHygieneSpec declares junk-file globs and unmatched-sidecar reporting.

## type DocumentMapping

```go
type DocumentMapping struct {
	Element       string
	URLAttribute  string
	TypeAttribute string
	TextField     string
}
```

DocumentMapping names where a feed item links one kind of remote document. Element is the item child element as written in the feed, prefix included ("podcast:transcript"); every matching child is one candidate link and the host picks among them. URLAttribute and TypeAttribute name the attributes carrying the link and its media type ("url" and "type" when empty). TextField, for a transcript only, names a declared text MediaField that receives the transcript's plain text.

## type Engagement

```go
type Engagement struct {
	// ResumeMedia overrides the class default (video resumes, audio does
	// not) for Media in this plugin's Libraries. Nil keeps the default.
	ResumeMedia *bool
	// PlaysAlone, when true, says Media in this plugin's Libraries play
	// alone: a host offers the flag to clients, which start such an item
	// with a one-item queue and never auto-advance into or out of it. It is
	// separate from ResumeMedia: resumable Media may still advance through a
	// queue. False keeps the host's default queue behaviour.
	PlaysAlone bool
	// SelectPlays, when true, says Media in this plugin's Libraries are
	// picked by title to play at once, such as songs to sing: a host offers
	// the flag to clients, which start such an item on Select rather than
	// opening its detail, and may draw it as a titled row or tile. False
	// keeps the client's default Select behaviour.
	SelectPlays bool
	// EventKinds are the custom engagement-event kinds this plugin declares on
	// the append-only engagement event log (the engagement_event table). Each
	// is an opaque, shape-agnostic string Core only ever stores, groups, and
	// compares — never parses or names (invariant #1). A client may record an
	// event of a declared kind through the generic engagement-event graph
	// surface; Core validates the requested kind against this declared set so a
	// plugin's kind string lives in the plugin, never hardcoded in Core. A plugin that
	// declares none contributes no recordable engagement-event kinds.
	EventKinds []string
}
```

Engagement is the bundle's declarative engagement posture (resume eligibility is a property, not a media-class convention — music audio never resumes, podcast audio always does).

## type EntityEnrichmentSpec

```go
type EntityEnrichmentSpec struct {
	// Kind is the declared Entity kind enriched. Any archetype qualifies: a
	// person kind such as a music "artist", or a container kind such as a
	// TV "show". Media items are not an enrichment target.
	Kind string
	// KeyField names a field declared on Kind whose value is the {id} of
	// the scraper's LookupTemplate ("musicbrainz-id"). The host does not
	// look up an Entity that has no value for it.
	KeyField string
	// FieldMap maps fields declared on Kind to lookup-document paths.
	FieldMap map[string]string `json:",omitempty"`
	// ArtworkMap maps artwork slots (any of ArtworkSlots, on any archetype)
	// to lookup-document paths. Values compose with the scraper's
	// ArtworkBaseURL and ArtworkURLTemplates as its own ArtworkMap does. A
	// scraper with an enrichment ArtworkMap declares an Attribution, so
	// clients can credit the source of the images it fills.
	ArtworkMap map[string]string `json:",omitempty"`
	// ArtworkPrecedence ranks this source for Kind's artwork slots: 1
	// outranks 2. A ranked enricher replaces, slot by slot, an image filled
	// by a worse-ranked enricher or by identification. Zero is an unranked
	// fallback that fills only slots that are empty or hold an inherited or
	// generated image, so it completes what identification left empty.
	// Local artwork and the owner's own picks outrank every scraper. Non-zero
	// values are unique per Kind within a bundle; the order is declared, never
	// first-writer-wins.
	ArtworkPrecedence int `json:",omitempty"`
}
```

EntityEnrichmentSpec declares an entity-keyed enrichment lookup: which Entity kind the scraper enriches, the field that keys the lookup, and how the lookup document maps onto the Entity's fields and artwork slots.

## type EntityFilter

```go
type EntityFilter struct {
	Kind string
	Name string
}
```

EntityFilter names one entity by declared Kind and Name. The Kind must be a declared Entity Kind of the bundle; the Name is plugin data matched against the entity's stored title (hydration keys entities by Library + kind + name, so the pair is a stable handle). An entity that does not exist — or is hidden behind the Reveal contract — yields an empty feed, never an error.

## type EntityKind

```go
type EntityKind struct {
	// Name is the schema identifier (lowercase slug) Layouts, relations, and
	// store rows key on — never localized.
	Name string
	// DisplayName is the optional human label clients render for the kind
	// (a locale map). Absent means clients fall back to Name.
	DisplayName LocaleString
	// PluralDisplayName is the optional plural of DisplayName (a locale map),
	// for headings over several Entities of the kind ("Albums"). It requires
	// DisplayName. Absent means clients fall back to DisplayName, then Name.
	PluralDisplayName LocaleString
	Archetype         string
	Fields            []FieldSpec
	Relations         []RelationSpec
	// OrderedChildren marks container kinds whose children carry a defined
	// play order (play-next semantics).
	OrderedChildren bool
	// OrderingSourceField names the declared "number" field on this kind that
	// supplies each child's ordinal within an OrderedChildren container — the
	// source of the ordered sequence (episode/track number). Generic by shape:
	// the ordinal VALUE is plugin data resolved at hydration; core reads only
	// the declared field name to sequence children. Only meaningful on an
	// OrderedChildren kind; empty leaves ordering to core's default (insertion
	// order). A non-empty value must name a declared number field.
	OrderingSourceField string
	// SortLastField names a declared "flag" field on this kind whose set value
	// sorts a child *after* every ordinally-ordered sibling, regardless of its
	// ordinal — the container policy for out-of-sequence extras a plugin keeps
	// at the end of an ordered container (Film & TV "specials"/season-0).
	// Generic by shape: the flag VALUE is plugin data resolved at
	// hydration; core only reads the declared field name to place set children
	// last within OrderedChildren ordering. Only meaningful on an
	// OrderedChildren kind; empty leaves ordinal order untouched.
	SortLastField string
	// ExcludeAutoAdvanceField names a declared "flag" field on this kind whose
	// set value removes a child from auto-advance / play-next candidacy while
	// keeping it in the ordered listing — the container policy for children a
	// viewer may open explicitly but that must never be auto-selected next.
	// Generic by shape: the flag VALUE is plugin data; core reads
	// only the declared field name. Only meaningful on an OrderedChildren kind;
	// empty keeps every child auto-advance-eligible.
	ExcludeAutoAdvanceField string
	// TitleJoinRule names this container kind's fixed title-join archetype
	// from TitleJoinRules, used when core spans multiple children into one
	// Media (Film & TV's multi-episode file).
	// Generic by shape: the archetype is compiled-in; the child titles being
	// joined are plugin data. Only meaningful on a "container" archetype kind;
	// empty means core never spans this kind's children into one Media.
	TitleJoinRule string
	// RatingScaleArchetype names this container kind's fixed rating-scale
	// archetype from RatingScaleArchetypes (an ordered scale plus a
	// ceiling). Generic by shape: the archetype is compiled-in; the scale's
	// actual certification values and each instance's certification are
	// plugin data. Only meaningful on a "container" archetype kind; empty
	// means this kind carries no rating scale.
	RatingScaleArchetype string
	// Hierarchical marks kinds whose instances form a parent/child tree
	// (depth-aware rollups).
	Hierarchical bool
	// FullTextSearchable opts this kind's instances into the store's full-text
	// search index alongside Media, so a browse search surfaces matching
	// entities (a person, a container) and not only Media. Declarative by shape:
	// the SDK records the participation intent; the core store owns the actual
	// index. Default false keeps a kind out of FTS.
	FullTextSearchable bool
	// OrphanPolicy declares what the store does with an instance of this kind
	// that has lost every Media relation (an orphan): one of OrphanPolicies.
	// Empty means "retain" (the default) — orphans linger until explicitly
	// deleted; "gc" opts the kind into store-side orphan garbage collection.
	// Declarative by shape: the SDK records the policy; the core store owns the
	// GC job.
	OrphanPolicy string
	// CursorPaginated declares that list reads over this kind's instances use
	// stable cursor pagination rather than offset paging — the capability a
	// large kind (many thousands of instances) opts into so deep listing stays
	// O(page) under concurrent writes. Declarative by shape: the SDK records the
	// capability; the core store owns the cursor query. Default false keeps
	// offset paging.
	CursorPaginated bool
	// ArtworkSlots lists the slots instances of this kind carry.
	ArtworkSlots []string
}
```

EntityKind declares one plugin-owned entity kind: its schema name, display label, archetype, typed fields, relations to other kinds (or to Media), and artwork slots. Kind names are a global namespace across active plugins (ValidateBundles rejects collisions).

## type EntityMap

```go
type EntityMap struct {
	// Kind names a declared Entity Kind the hydrated Entities instantiate.
	Kind string
	// Relation names a Media-targeted relation (ToKind == MediaKindName)
	// declared on Kind — hydration writes one entity→Media relation row per
	// hydrated Entity under this name (relations run from the declaring
	// kind, matching the store's from-entity/to-media row shape). Must be
	// empty when Container is set.
	Relation string
	// Container makes the map hydrate the existing container Entity of Kind
	// that holds the looked-up Media — directly, or further up its chain of
	// container Entities — instead of creating and linking a new Entity. The
	// host built that Entity (from the folder layout or a local mapper); the
	// map only adds the ArtworkPath/ArtworkMap images, FieldMap values and
	// TitlePath display title it resolves, plus its ContainerRelations links,
	// keeping the Entity's identity and its other fields. No Entity of Kind
	// holding the Media means nothing is hydrated. Kind must be a
	// "container" archetype; Relation must be empty; NamePath, LookupTemplate,
	// ParentNamePath, ParentRelation and OrdinalField are rejected; at least
	// one of ArtworkPath, ArtworkMap, FieldMap or TitlePath is required. Path
	// may be empty (the lookup document root) and should resolve to a single
	// object.
	Container bool
	// Path is the lookup-document response path of the value(s): a scalar
	// yields one Entity, an array yields one per element. Unresolved paths
	// are omitted, never errors — same posture as FieldMap. It may name the
	// {sequence} and {index} placeholders (inside a predicate,
	// seasons[season_number={sequence}]); a map whose Path names a value the
	// host does not know is skipped. Required unless Container is set, where
	// empty means the document root. On a non-container map, exactly "$"
	// means the lookup document root as one element (an album map hydrating
	// the looked-up release itself); NamePath is then required.
	Path string
	// NamePath resolves an Entity's name within one element when Path
	// yields a list of objects ("name" for TMDB's genres). Empty means the
	// resolved value (or each scalar element) is the name itself.
	NamePath string
	// ArtworkPath optionally resolves an image URL for the hydrated Entity
	// within one element (element-relative, like NamePath). Site-relative
	// values compose with the scraper's ArtworkBaseURL the same way
	// ArtworkMap values do. Empty means no entity artwork; unresolved paths
	// are omitted, never errors.
	ArtworkPath string
	// FieldMap declares the hydrated Entity's typed field values: declared
	// field name on Kind → element-relative response path (the NamePath/
	// ArtworkPath addressing). Each resolved value parses against the named
	// FieldSpec's declared type; an unparseable or unresolved value is omitted,
	// never an error — the FieldMap posture. Keys must name a field the Kind
	// declares. Empty means name-only hydration.
	FieldMap map[string]string
	// ParentNamePath resolves, within one element, the name of this Entity's
	// parent — a same-Kind Entity the hydrated Entity links to under
	// ParentRelation (kind hierarchy: a sub-kind instance nested
	// under its parent instance of the same Kind). The parent is hydrated as a
	// bare same-Kind Entity. Only declarable on a Hierarchical Kind; empty means
	// no parent. Unresolved or blank parent names are omitted, never errors.
	ParentNamePath string
	// ParentRelation names the same-Kind relation (ToKind == Kind) the hydrated
	// Entity links to its parent under. Required when ParentNamePath is set.
	ParentRelation string
	// OrdinalField names a FieldMap or RelationAttributeMap key whose resolved
	// numeric value supplies the relation's sort position (relation.sort_order)
	// — the ordering source that makes OrderedChildren and the next-up Source
	// non-empty for an ordered container, or a credit list's billing order.
	// The plugin declares which document value
	// is the ordinal (an installment or sequence number it carries); a missing
	// or non-numeric value falls back to the document array index, the same
	// FieldMap "omit, never error" posture. Generic by shape: the value is an
	// integer position, never a domain label. Empty means order by array index
	// only. Must name a key declared in FieldMap or RelationAttributeMap.
	OrdinalField string
	// OrdinalOffset is added to every relation sort position this map writes
	// (the OrdinalField value or the array index), so several maps writing one
	// relation can lay their rows out one after another: a second map at 1000
	// sorts after the first map's rows below 1000. Must not be negative; zero
	// leaves positions as they are. Rejected on a Container map.
	OrdinalOffset int
	// RelationAttributeMap declares the relation row's attribute values: an
	// attribute the map's Relation declares (RelationSpec.Attributes) → a path
	// resolved against the Path element itself, never a LookupTemplate
	// document, because an attribute describes this link (a credit's character
	// or job), not the referenced Entity. Unresolved or blank values are
	// omitted, never errors. When one identification links an Entity to the
	// Media under one relation more than once (one person credited for two
	// jobs, or by two maps), the host writes one row: its attributes merge,
	// distinct values of one attribute joining in map declaration order, then
	// element order, with ", ", and its sort position is the smallest of the
	// links'. Empty means rows without attributes. Rejected on a Container map.
	RelationAttributeMap map[string]string
	// ElementFilter keeps only the Path elements whose element-relative paths
	// resolve to accepted values: path → accepted values, and every entry must
	// match (a key=value test like a predicate, but keeping every match rather
	// than the first). A filtered-out element hydrates nothing and consumes no
	// MaxLookups; kept elements keep their array index as sort position. Paths
	// resolve against the Path element, never a LookupTemplate document. Empty
	// means every element hydrates. Rejected on a Container map.
	ElementFilter map[string][]string
	// LookupTemplate optionally fetches a referenced JSON document per EntityMap
	// element before resolving NamePath/ArtworkPath/FieldMap/ParentNamePath,
	// up to MaxLookups. LookupIDPath resolves the per-element ID fed into {id};
	// {sequence} and {index} substitute as in the scraper's LookupTemplate.
	// Empty keeps the legacy element-local behavior.
	LookupTemplate string
	LookupIDPath   string
	// MaxLookups caps secondary LookupTemplate fetches for this EntityMap. It
	// must be positive when LookupTemplate is set; zero means no secondary
	// lookup is declared. Elements past the cap still hydrate, from the element
	// itself as if the map declared no LookupTemplate; an Entity hydrated with
	// no resolved FieldMap value keeps the typed fields an earlier
	// identification wrote.
	MaxLookups int
	// ArtworkURLTemplate renders this EntityMap's ArtworkPath scalar into an
	// absolute HTTPS URL. Empty uses the scraper's ArtworkBaseURL composition.
	ArtworkURLTemplate string
	// ArtworkMap (Container maps only) declares more container artwork:
	// artwork slot (one of ArtworkSlots) → container-node-relative path. Each
	// value composes like the scraper's Media ArtworkMap: the slot's
	// ArtworkURLTemplates entry, else ArtworkBaseURL. "poster" must not be
	// declared both here and by ArtworkPath. Unresolved paths are omitted.
	ArtworkMap map[string]string
	// TitlePath (Container maps only) resolves, against the container node,
	// the container Entity's display title. A non-blank value replaces the
	// title; the Entity's identity is unchanged and the host-built name (the
	// folder spelling) stays the fallback when the path does not resolve.
	TitlePath string
	// ContainerRelations (Container maps only) links the container Entity to
	// Entities sibling maps hydrate: relation declared on Kind whose ToKind is
	// an Entity kind → the Relation of a non-container entity map of that
	// ToKind in the same scraper. No non-container map of another kind may
	// declare that Relation, so the host matches siblings by Relation alone.
	// The host links the container Entity to every Entity that sibling map
	// hydrated in the same identification, under the container relation,
	// keeping the sibling's sort order.
	ContainerRelations map[string]string
	// KindRelations (non-container maps only) links the Entities this map
	// hydrates to Entities sibling maps hydrate, under ContainerRelations'
	// rules: relation declared on Kind whose ToKind is an Entity kind → the
	// Relation of a non-container entity map of that ToKind in the same
	// scraper, which no non-container map of another kind may declare. The
	// host links every Entity this map hydrated to every Entity that sibling
	// map hydrated in the same identification, under the KindRelations key,
	// keeping the sibling's sort order: an album map (Path "$") links its
	// album to the artists a sibling artist map hydrated from the release's
	// artist credit.
	KindRelations map[string]string `json:",omitempty"`
}
```

EntityMap is one declarative lookup-document → Entity mapping. Named by shape, never domain: the Kind and Relation are the declaring plugin's data, the map itself is core vocabulary.

## type ExtensionBindingSpec

```go
type ExtensionBindingSpec struct {
	ParentPluginID       ID
	ExtensionPointID     string
	Interface            string
	InterfaceVersion     string
	RequestedPermissions []string
	RequiredResources    *ResourceSpec `json:",omitempty"`
}
```

ExtensionBindingSpec declares a child plugin's binding to one extension point exposed by a parent plugin. A bundle declaring Extends cannot itself declare ExtensionPoints (depth-1 composition).

## type ExtensionPointSpec

```go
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
```

ExtensionPointSpec declares one typed, bounded extension slot a parent plugin exposes for child plugins to implement.

## type ExternalID

```go
type ExternalID struct {
	Scheme string
	Value  string
}
```

ExternalID is a plugin-contributed media identifier (scheme + value) a source recorded when it has no trustworthy file path — the generic external-ID match key. It is the store-free seam shape; core adapts it to its persisted external-ID type at the match boundary.

## type FamilyScopeSpec

```go
type FamilyScopeSpec struct {
	// Value is the lowercase-slug scope identifier stored on the Library row
	// and read by identification. Plugin data, never core vocabulary.
	Value string
	// DisplayName is the human label clients render for the scope in the
	// creation picker, as a locale map. Required.
	DisplayName LocaleString
	// Default marks the scope a plugin-bound Library takes when no scope is
	// chosen at creation. Exactly one declared scope must be the default.
	Default bool
}
```

FamilyScopeSpec declares one Library family scope a plugin offers at creation time. The scope tells identification the media family deterministically for a Library instead of guessing per file. The Value is plugin-owned data (a lowercase slug — e.g. the Film & TV plugin's "films" / "tvshows" / "mixed"); core stores it verbatim on the Library row and never interprets it. Exactly one scope per plugin should be marked Default — the value a Library bound to the plugin takes when the manager makes no explicit choice (Film & TV's "mixed", preserving today's per-file classification).

## type FieldSpec

```go
type FieldSpec struct {
	// Name is the schema identifier field values key on — never localized.
	Name string
	Type string
	// Label is the optional display label clients render for the field
	// (a locale map). Absent means clients fall back to Name.
	Label LocaleString
	// Filterable declares the field as an equality-filter target: the store
	// keeps a composite index over its values and list reads may narrow by
	// it. Any typed field may be filterable.
	Filterable bool
	// Sortable declares the field as an ordering key: the store keeps a
	// composite index over its values and list reads may order by it. Any
	// typed field may be sortable.
	Sortable bool
	// Searchable folds the field's values into full-text search alongside
	// the entity name. Text fields only.
	Searchable bool
	// Sensitive marks values that may contain PII or other user-sensitive
	// data. It is declarative metadata only; false is the default and keeps
	// existing field behavior unchanged.
	Sensitive bool
}
```

FieldSpec is one declared field on an Entity Kind (or on the wire entity Media itself, via Bundle.MediaFields).

## type FileManagementSpec

```go
type FileManagementSpec struct {
	StorageBacked     bool                   `json:"storageBacked,omitempty"`
	Presets           []NamingPresetSpec     `json:"presets,omitempty"`
	FolderUnitMode    string                 `json:"folderUnitMode,omitempty"`
	CompanionSidecars []CompanionSidecarSpec `json:"companionSidecars,omitempty"`
	TagWriteback      *TagWritebackSpec      `json:"tagWriteback,omitempty"`
	HygieneRules      *DiskHygieneSpec       `json:"hygieneRules,omitempty"`
}
```

FileManagementSpec declares how Libraries bound to a plugin organize, name, match companion sidecars, write back tags, and check disk hygiene.

### func (*FileManagementSpec) PresetRenderer

```go
func (f *FileManagementSpec) PresetRenderer(id string) (*PresetRenderer, error)
```

PresetRenderer compiles the preset with the given ID. Candidates are tried in order: each alternative, its own alternatives first, then the preset itself.

## type FilenameParser

```go
type FilenameParser interface {
	Parse(path string, probe ParseProbe) (ParsedMedia, bool)
}
```

FilenameParser is a first-party compiled plugin hook.

## type FilterOption

```go
type FilterOption struct {
	Field string
	Value string
	Label LocaleString
}
```

FilterOption is one filter-bar affordance: a declared text Media field, the required value, and the display label clients render for the chip (a locale map; an absent label falls back to the value).

## type ForeignItem

```go
type ForeignItem struct {
	// Path is the absolute file path the source recorded for this item — the
	// first match-chain key after external IDs. A file-keyed source
	// (Plex/Emby/Jellyfin/NFO) sets it; an item with no Path and no Scrobble
	// or external IDs cannot be matched and is recorded unmatched.
	Path string
	// ExternalIDs are plugin-contributed media identifiers the source recorded
	// when it has no trustworthy file path. The handler treats them as a
	// generic match key: exactly one Media for a scheme/value is accepted,
	// duplicates stay unmatched rather than guessed.
	ExternalIDs []ExternalID
	// WatchState carries resume position + completion, applied when the run
	// includes the watch-state category. Zero value = no watch-state.
	WatchState WatchState
	// Scrobble carries metadata-keyed plays (artist/track/album and latest
	// timestamp) for a source that records no file path.
	// When Present, the handler resolves the item by metadata (the
	// Scrobble match chain) instead of by Path, and applies plays through the
	// play-count/last-played projection. Zero value = no scrobble.
	Scrobble ScrobbleRecord
	// Subscription carries one feed subscription from a source that records a
	// feed list rather than file-keyed Media. When Present, the handler applies
	// it to the target Library in the run payload and follows it for the target
	// Profile. Zero value = no subscription.
	Subscription Subscription
	// ItemState carries one feed-scoped serial item state from a source that
	// keys items by feed URL + item GUID rather than by file path. When Present,
	// the handler records it in the item-state replay ledger for the target
	// Library subscription. Zero value = no item-state.
	ItemState ItemState
	// SmartCollection carries one smart collection/playlist the source recorded
	// as a rule-driven (auto-updating) container. The handler imports it as a
	// STATIC current-member snapshot and surfaces it on the report's distinct
	// smart-collection→static warning line rather
	// than folding the collection itself into the match-rate number. Zero value
	// = no smart collection.
	SmartCollection SmartCollection
	// Rating carries one imported per-Profile numeric rating, applied when the
	// run includes the ratings category. Zero value = no
	// rating.
	Rating Rating
	// CollectionMember carries this item's ordered membership in one static
	// (non-rule-driven) collection/playlist, applied when the run includes the
	// collections category. Zero value = no membership.
	CollectionMember CollectionMember
	// Favorite is true when the source marks this file-keyed item as a
	// favorite for the target Profile (Jellyfin/Emby IsFavorite). It is
	// distinct from ItemState.Starred, which stays feed-keyed (FeedURL+GUID)
	// for podcasts. The zero value means no favorite was recorded, so a source
	// that predates the field is unchanged.
	Favorite bool
}
```

ForeignItem is one record a source parser yields: a single item from the predecessor server with its mapped behavioral state. It is keyed for matching by Path (the absolute file path the source recorded). The handler runs the match chain on Path to find the core Media, then applies whichever state fields the run's categories admit. Fields outside the run's selected categories are ignored even when the parser populates them.

## type GeneratedArtifact

```go
type GeneratedArtifact struct {
	JobID           string               `json:"jobId"`
	Name            string               `json:"name"`
	StagingObjectID string               `json:"stagingObjectId"`
	Filename        string               `json:"filename"`
	MediaType       string               `json:"mediaType"`
	SizeBytes       int64                `json:"sizeBytes"`
	SHA256          string               `json:"sha256"`
	Provenance      []ArtifactProvenance `json:"provenance"`
}
```

GeneratedArtifact is a completed producer output. StagingObjectID is a non-secret name inside the job's private Core-owned staging namespace. It is not a path, URL or capability and conveys no read or publication authority.

### func (GeneratedArtifact) GoString

```go
func (GeneratedArtifact) GoString() string
```

GoString redacts an artifact read capability under %#v.

### func (GeneratedArtifact) LogValue

```go
func (GeneratedArtifact) LogValue() slog.Value
```

LogValue redacts an artifact read capability under slog.

### func (GeneratedArtifact) String

```go
func (GeneratedArtifact) String() string
```

String redacts an artifact read capability under fmt.

### func (GeneratedArtifact) Validate

```go
func (a GeneratedArtifact) Validate() error
```

Validate checks a generated-artifact declaration without interpreting or echoing its capability.

## type GeneratedOutputSpec

```go
type GeneratedOutputSpec struct {
	Name       string
	MaxBytes   int64
	MediaTypes []string
}
```

GeneratedOutputSpec declares one named output and the exact media types a worker may return for it.

## type HomeRowSpec

```go
type HomeRowSpec struct {
	SectionSpec
	// Suggested asks the host to place this row on the default Home. It takes
	// effect only for first-party plugins.
	Suggested bool `json:",omitempty"`
}
```

HomeRowSpec is one Home row candidate (ADR-0251 §3.4): an existing SectionSpec restricted to the HomeRowKinds, plus a Suggested flag. It adds no Section kind, Source kind or card style. The host keys the row as "plugin.\<pluginID>.\<ID>" and scopes its Source to the plugin's own Library kind; a row never reads another plugin's content or another Library. Only the Suggested rows of first-party plugins join the default Home; every other row appears in the row catalog until a user or Manager adds it. A plugin update that drops a row ID behaves like an uninstalled source.

## type ID

```go
type ID string
```

ID is a stable plugin identifier (lowercase slug).

## type IdentificationPolicy

```go
type IdentificationPolicy string
```

IdentificationPolicy is the closed vocabulary for Bundle.IdentificationPolicy. Empty means auto.

```go
const (
	IdentificationPolicyAuto  IdentificationPolicy = "auto"
	IdentificationPolicyQueue IdentificationPolicy = "queue"
)
```

### func IdentificationPolicies

```go
func IdentificationPolicies() []IdentificationPolicy
```

IdentificationPolicies returns the closed vocabulary for Bundle.IdentificationPolicy.

## type ImporterSpec

```go
type ImporterSpec struct {
	// ID is a lowercase slug, unique within the bundle ("plex", "jellyfin").
	ID string
	// DisplayName is the human source name shown in the wizard menu
	// (a locale map). Required.
	DisplayName LocaleString
	// Categories are the data categories this importer can carry, from the
	// fixed ImportCategories vocabulary. At least one is required — an
	// importer that imports nothing is meaningless.
	Categories []string
	// Input declares how the user supplies the source: "credentials" (a live
	// API: Emby/Jellyfin) or "export-file" (an uploaded export: Plex XML,
	// OPML, AntennaPod db). One of InputForms; required.
	Input string
	// CredentialRef names the config/secret-store entry holding the live
	// source's credentials, parallel to ScraperSpec.AuthRef. The wizard
	// collects the secret and the operator stores it under this ref before the
	// import can run; the run references the ref, never the secret (invariant
	// #5: secrets live in the platform secure store / 0600 files, never in the
	// job payload). Required for an "input: credentials" importer; must be empty
	// for an "export-file" importer (a file path is the source, not a secret).
	CredentialRef string
	// Conflict declares the importer's conflict-resolution strategy against
	// Beamfall's own curated state, from ConflictStrategies. Re-runs are
	// strictly additive; "additive" is the only strategy
	// today, declared explicitly so a future overwrite mode is a vocabulary
	// addition, not a silent default change.
	Conflict string
}
```

ImporterSpec is one declarative Migration Wizard source: the Importer Extension Point, parallel to ScraperSpec. A plugin declares one per source system it can import behavioral state from (the Film & TV plugin declares Plex/Emby/Jellyfin/NFO; the Podcast plugin declares OPML/Overcast/ AntennaPod). The wizard reads these from the activated bundles; Core never hardcodes a source name. The spec is data only — no code, no secrets.

## type InteropMapping

```go
type InteropMapping struct {
	Value string
	Type  string
}
```

InteropMapping maps one exact plugin-owned value to one interop token. Value is compared as opaque data. Type is 1-32 ASCII letters.

## type InteropSpec

```go
type InteropSpec struct {
	// MediaField names one declared text Media field whose exact values
	// Media maps to item types. Required exactly when Media is non-empty.
	MediaField string
	// Media maps values of MediaField to item types.
	Media []InteropMapping
	// Kinds maps the names of this bundle's container Entity kinds to item
	// types. Each item type names at most one kind and never also appears
	// in Media.
	Kinds []InteropMapping
	// Scopes maps this bundle's declared FamilyScope values to collection
	// tokens for the Libraries bound to that scope.
	Scopes []InteropMapping
}
```

InteropSpec maps plugin-owned values to opaque interop tokens. The tokens are plugin data: Core echoes them on its compatibility surfaces and compares them for equality, but never spells or interprets them. Values without a mapping have no implicit fallback: Core lists no item for an unmapped Media value or kind, and emits no collection token for an unmapped scope. A non-nil InteropSpec must declare at least one mapping.

## type ItemState

```go
type ItemState struct {
	Present     bool
	FeedURL     string
	GUID        string
	Played      bool
	HasProgress bool
	Progress    float64
	Starred     bool
}
```

ItemState is one imported serial item-state row keyed by feed URL + item GUID. It is a generic shape used by podcast importers today; the source plugin owns the source-system parsing.

## type LabelMapSpec

```go
type LabelMapSpec struct {
	// Label is the literal AI label key. Required, non-empty after
	// normalization, and never a pattern.
	Label string
	// MinConfidence drops a matched label whose model confidence is below this
	// floor. Zero keeps the capability-level fallback floor.
	MinConfidence float64

	// Exactly one target group: Tag, or Kind+Relation(+EntityName).
	Tag        string
	Kind       string
	Relation   string
	EntityName string
}
```

LabelMapSpec maps one literal AI label to one target in this plugin's vocabulary. Labels are matched by equality only after fixed normalization; matching beyond literal equality belongs in compiled first-party hooks, not this data.

## type LayoutSpec

```go
type LayoutSpec struct {
	// ID is a stable lowercase slug, unique within the bundle — the handle
	// additional Layouts stay addressable by on the wire.
	ID string
	// Role is one of the fixed LayoutRoles ("browse", "detail").
	Role string
	// Archetype optionally names this "detail" Layout's fixed shape from
	// LayoutArchetypes, letting clients pick a compiled-in rendering for it.
	// Invalid on any other role. At most one detail Layout per bundle may
	// declare a given Archetype.
	Archetype string
	// EntityKind optionally binds a "detail" Layout to one declared Entity
	// Kind so clients can pick the right detail Layout for an entity.
	// Invalid on any other role.
	EntityKind string
	Sections   []SectionSpec
}
```

LayoutSpec is one declarative Layout: an ordered set of Sections plus the role saying where clients render it (one of the fixed LayoutRoles).

## type LibraryDefaults

```go
type LibraryDefaults struct {
	// Restricted Libraries live behind the Reveal contract by default
	// (the adult plugin's normal posture).
	Restricted bool
	// Icon is the default Library icon for Libraries bound to this plugin, a
	// name from LibraryIcons(). Hosts also offer it to clients as the
	// placeholder glyph for this plugin's Media without artwork. Empty keeps
	// the host's media-class default.
	Icon string
}
```

LibraryDefaults are the creation-time defaults for plugin-bound Libraries.

## type LibraryFolderRange

```go
type LibraryFolderRange struct {
	Min int
	Max int
}
```

LibraryFolderRange bounds the server folders a setup takes. Max 0 means no upper bound; {0, 0} means the setup has no folder field.

### func (LibraryFolderRange) None

```go
func (r LibraryFolderRange) None() bool
```

None reports whether the setup takes no folders at all.

## type LibrarySetupApplier

```go
type LibrarySetupApplier interface {
	ApplyLibrarySetup(ctx context.Context, libraryID, typeID string, input LibrarySetupInput) (LibrarySetupResult, error)
}
```

LibrarySetupApplier is an optional plugin hook, discovered by type assertion, that core calls once the Library exists, with the non-secret input only. A refused value keeps the Library: the result names what was refused so the host can offer a retry against the same Library.

## type LibrarySetupError

```go
type LibrarySetupError struct {
	Refusals []LibrarySetupRefusal
}
```

LibrarySetupError carries the refusals of an invalid setup input. Its message names fields and codes only.

### func (*LibrarySetupError) Error

```go
func (e *LibrarySetupError) Error() string
```

## type LibrarySetupField

```go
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
```

LibrarySetupField declares one setup input.

### func (LibrarySetupField) IsList

```go
func (f LibrarySetupField) IsList() bool
```

IsList reports whether the field takes several values.

### func (LibrarySetupField) IsSecret

```go
func (f LibrarySetupField) IsSecret() bool
```

IsSecret reports whether the field's values are secret.

## type LibrarySetupHeader

```go
type LibrarySetupHeader struct {
	Name  string
	Value string
}
```

LibrarySetupHeader is one header-list entry. Value is secret, and Name is unvalidated owner input that may hold a misplaced secret: String, GoString, Format, LogValue and MarshalJSON print neither.

### func (LibrarySetupHeader) Format

```go
func (h LibrarySetupHeader) Format(f fmt.State, _ rune)
```

Format redacts like String for every verb fmt routes through Format.

### func (LibrarySetupHeader) GoString

```go
func (h LibrarySetupHeader) GoString() string
```

GoString redacts like String.

### func (LibrarySetupHeader) LogValue

```go
func (h LibrarySetupHeader) LogValue() slog.Value
```

LogValue redacts like String.

### func (LibrarySetupHeader) MarshalJSON

```go
func (h LibrarySetupHeader) MarshalJSON() ([]byte, error)
```

MarshalJSON encodes h with its value redacted.

### func (LibrarySetupHeader) String

```go
func (h LibrarySetupHeader) String() string
```

## type LibrarySetupInput

```go
type LibrarySetupInput struct {
	Folders []string
	Values  []LibrarySetupValue
}
```

LibrarySetupInput is the owner's whole setup input. It may carry secrets and its field names are unvalidated: String, GoString, Format, LogValue and MarshalJSON print counts only. Go's fmt does not call these methods for an unexported struct field, so never hold setup input in an unexported field of a value that is formatted or logged; log input.String() instead.

### func (LibrarySetupInput) Format

```go
func (in LibrarySetupInput) Format(f fmt.State, _ rune)
```

Format redacts like String for every verb fmt routes through Format.

### func (LibrarySetupInput) GoString

```go
func (in LibrarySetupInput) GoString() string
```

GoString redacts like String.

### func (LibrarySetupInput) LogValue

```go
func (in LibrarySetupInput) LogValue() slog.Value
```

LogValue redacts like String.

### func (LibrarySetupInput) MarshalJSON

```go
func (in LibrarySetupInput) MarshalJSON() ([]byte, error)
```

MarshalJSON encodes the redacted String form.

### func (LibrarySetupInput) NonSecret

```go
func (in LibrarySetupInput) NonSecret(spec LibrarySetupSpec) LibrarySetupInput
```

NonSecret returns a copy of in without the values of spec's secret fields.

### func (LibrarySetupInput) String

```go
func (in LibrarySetupInput) String() string
```

### func (LibrarySetupInput) Value

```go
func (in LibrarySetupInput) Value(name string) (LibrarySetupValue, bool)
```

Value returns the named field's input and whether it was given.

## type LibrarySetupRefusal

```go
type LibrarySetupRefusal struct {
	Field string
	Index int
	Code  string
}
```

LibrarySetupRefusal refuses one field, or one item of a list field when Index is 0 or more (-1 means the field as a whole). Field is always a declared field name, SetupFieldFolders or SetupFieldUnknown, and Code one of the SetupRefusal codes: a refusal carries no free text, so a host can forward it and render its own copy without risking a secret.

### func SanitizeLibrarySetupRefusals

```go
func SanitizeLibrarySetupRefusals(spec LibrarySetupSpec, refusals []LibrarySetupRefusal) []LibrarySetupRefusal
```

SanitizeLibrarySetupRefusals returns refusals fit to forward to a client: a refusal from a plugin hook whose Field is not declared in spec (or SetupFieldFolders or SetupFieldUnknown) becomes a SetupFieldUnknown refusal, a Code outside the SetupRefusal vocabulary becomes SetupRefusalRejected, and an Index below -1 becomes -1. Hosts call it on every LibrarySetupValidator and LibrarySetupApplier result, since those strings are plugin-controlled.

## type LibrarySetupResult

```go
type LibrarySetupResult struct {
	Refused []LibrarySetupRefusal `json:",omitempty"`
}
```

LibrarySetupResult reports what an applier refused.

## type LibrarySetupSpec

```go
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
```

LibrarySetupSpec declares a library type's setup step.

## type LibrarySetupValidator

```go
type LibrarySetupValidator interface {
	ValidateLibrarySetup(ctx context.Context, typeID string, input LibrarySetupInput) []LibrarySetupRefusal
}
```

LibrarySetupValidator is an optional plugin hook, discovered by type assertion, for semantic checks the declaration cannot express. Core calls it after ValidateLibrarySetupInput passes and before anything is stored. It receives secret values and must not log, store or echo them. For a CredentialScopeServer field the value is the one entered; when none is entered, it is the stored value if the store holds a configured one, and absent otherwise, so one check (a single signed call) covers both.

## type LibrarySetupValue

```go
type LibrarySetupValue struct {
	Name    string
	Value   string
	Values  []string
	Headers []LibrarySetupHeader
}
```

LibrarySetupValue is the owner's input for one field: Value for scalar fields, Values for url-list and text-list, Headers for header-list. Any of them may be secret, and Name is unvalidated owner input until ValidateLibrarySetupInput passes: String, GoString, Format, LogValue and MarshalJSON print shape counts only.

### func (LibrarySetupValue) Format

```go
func (v LibrarySetupValue) Format(f fmt.State, _ rune)
```

Format redacts like String for every verb fmt routes through Format.

### func (LibrarySetupValue) GoString

```go
func (v LibrarySetupValue) GoString() string
```

GoString redacts like String.

### func (LibrarySetupValue) LogValue

```go
func (v LibrarySetupValue) LogValue() slog.Value
```

LogValue redacts like String.

### func (LibrarySetupValue) MarshalJSON

```go
func (v LibrarySetupValue) MarshalJSON() ([]byte, error)
```

MarshalJSON encodes the redacted String form.

### func (LibrarySetupValue) String

```go
func (v LibrarySetupValue) String() string
```

## type LibraryTypeSpec

```go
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
```

LibraryTypeSpec declares one kind of Library a plugin offers.

### func EffectiveLibraryTypes

```go
func EffectiveLibraryTypes(bundle Bundle) []LibraryTypeSpec
```

EffectiveLibraryTypes returns the bundle's declared library types or, for a plugin that declares none, one synthesised folder type named after the plugin (ADR-0248 D6).

### func LibraryTypeByID

```go
func LibraryTypeByID(bundle Bundle, id string) (LibraryTypeSpec, bool)
```

LibraryTypeByID returns the bundle's effective library type with id.

## type LiveOrigin

```go
type LiveOrigin struct {
	// URL is the absolute http or https address of the feed. It must not
	// carry user information; send credentials in a header. URL is mutually
	// exclusive with PeerBindingID and RequestTarget.
	URL string
	// PeerBindingID is an opaque identifier Core issued while enrolling a
	// LAN peer. It is a reference, never an authorization credential. The SDK
	// validates only its shape; Core must require an unguessable, resolvable ID
	// issued in the calling server, plugin, Library and device scope. A bound
	// origin sets PeerBindingID and RequestTarget and leaves URL empty.
	PeerBindingID string
	// RequestTarget is the origin-form HTTP target Core sends only after the
	// actual stream connection satisfies PeerBindingID and the target matches
	// that binding's host-owned method/path/query policy. It cannot select a
	// scheme, authority, address, port, interface, redirect or proxy.
	RequestTarget string
	// Headers are request headers core sends to the origin, in order, such
	// as Authorization, User-Agent or Referer. At most MaxOriginHeaders.
	Headers []OriginHeader
}
```

LiveOrigin is what Resolve returns: the origin core opens for one tune. The URL and every header value are secret. Core never stores, logs or returns them to a client. A LiveOrigin redacts them itself under every fmt verb, encoding/json and log/slog, including as an exported field of another struct. Go cannot call methods through an unexported struct field, so a LiveOrigin held in one is printed raw by fmt: keep origins in local variables or exported fields.

### func (LiveOrigin) Format

```go
func (o LiveOrigin) Format(f fmt.State, _ rune)
```

Format writes String for every fmt verb and flag, so no verb (%v, %+v, %#v, %s, %q, %x, %d, ...) can print the URL or a header value.

### func (LiveOrigin) LogValue

```go
func (o LiveOrigin) LogValue() slog.Value
```

LogValue logs o as a group with the URL and header values redacted.

### func (LiveOrigin) MarshalJSON

```go
func (o LiveOrigin) MarshalJSON() ([]byte, error)
```

MarshalJSON encodes o with the URL and header values redacted.

### func (LiveOrigin) String

```go
func (o LiveOrigin) String() string
```

String describes o with the URL and header values redacted. Header names are kept for debugging.

### func (LiveOrigin) Validate

```go
func (o LiveOrigin) Validate() error
```

Validate reports whether core can open o. An origin selects exactly one route: an absolute HTTP(S) URL, or a valid PeerBindingID plus RequestTarget. There may be at most MaxOriginHeaders headers; each Name must be a header-name token that is not refused (see OriginHeader.Name), and each Value must be free of control characters other than tab. Errors wrap ErrInvalidLiveOrigin, identify a header by its position, and never contain the URL, peer-binding identifier, request target or a header value.

## type LiveSource

```go
type LiveSource struct {
	// Key is the provider's stable identity for the Live Source within the
	// Library. It must stay the same across refreshes so Schedule Slots
	// and viewer state stay attached; see ValidLiveSourceKey.
	Key string
	// Number is the display number shown beside the title ("7", "2.1").
	// Core orders lineups by it naturally, so "2" < "2.1" < "10"; empty
	// numbers sort last.
	Number string
	// Title is the display name of the Live Source.
	Title string
	// ArtworkRef is the address of the Live Source's artwork image, fetched
	// by the host through its own egress limits. Empty means none.
	ArtworkRef string
	// Locator is the provider's opaque handle for the feed, passed back to
	// Resolve at tune time. It must be non-empty printable UTF-8 of at most
	// MaxLocatorBytes with no spaces, and must not be an origin URL or carry a
	// credential: a value containing "://" or "@" is refused. Core stores it,
	// so anything secret stays in the plugin's secure store and is added only
	// by Resolve.
	Locator string
	// MaxTunes is the number of viewers the origin allows at once across
	// the Library; 0 means no limit. Core refuses a tune over the limit
	// with a typed refusal.
	MaxTunes int
}
```

LiveSource is one Live Source in a lineup.

### func (LiveSource) Validate

```go
func (s LiveSource) Validate() error
```

Validate returns ErrInvalidLiveSource, wrapped with a reason, when Key fails ValidLiveSourceKey or Locator fails ValidLiveSourceLocator, checking the key first as core does. The error names the key but never the locator.

## type LiveSourceProvider

```go
type LiveSourceProvider interface {
	// Lineup returns every Live Source the Library offers. Order does not
	// matter: core orders the lineup by display number, then title, then
	// key. Every entry must pass LiveSource.Validate and keys must be
	// unique; core refuses the whole lineup otherwise, so an ingest never
	// stores part of one.
	Lineup(ctx context.Context) ([]LiveSource, error)
	// Schedule returns the Schedule Slots that overlap window for the Live
	// Sources in the current lineup. Core drops slots with no duration or
	// an unknown SourceKey, clips slots to the window and lets a later start
	// truncate an overlapping earlier slot, so one bad entry never blanks
	// the schedule.
	Schedule(ctx context.Context, window ScheduleWindow) ([]ScheduleSlot, error)
	// Resolve turns a LiveSource.Locator into the origin core opens at tune
	// time. It returns ErrUnknownLocator, possibly wrapped, for a locator
	// it no longer recognizes. Its error text must never contain the
	// origin URL, a header value or a credential: core logs errors, and a
	// LiveOrigin is redacted only while it stays a LiveOrigin. Core
	// validates the result with LiveOrigin.Validate, opens it through its
	// egress gate, and keeps it only for the life of the tune.
	Resolve(ctx context.Context, locator string) (LiveOrigin, error)
}
```

LiveSourceProvider supplies one Library's live data. Each method must honour ctx and return its cancellation error promptly. Core treats every value as untrusted and normalizes it before storing (see the host bounds above).

## type LocaleString

```go
type LocaleString map[string]string
```

LocaleString is one display string in every language it ships: BCP-47 locale tag (lowercase: "en", "fr", "fr-ca") → translated value. English ("en") is the required fallback anchor on any non-empty map. A nil or empty map means "no string declared" (where an empty string was legal before).

### func L

```go
func L(value string) LocaleString
```

L is the shorthand constructor: L("…") ≡ LocaleString{"en": "…"}, the in-Go equivalent of the contract's plain-string shorthand. L("") is the absent string (nil).

### func (LocaleString) MarshalJSON

```go
func (s LocaleString) MarshalJSON() ([]byte, error)
```

MarshalJSON keeps the wire shorthand: an absent map is "", a map carrying only English is the plain string, anything else is the full locale-map object (keys sorted by encoding/json — deterministic).

### func (LocaleString) Resolve

```go
func (s LocaleString) Resolve(locale string) string
```

Resolve returns the best value for a BCP-47 locale: exact tag, then progressively truncated tags (fr-ca → fr), then the English fallback. The empty locale means English. Resolution is deterministic: a map with no usable match (no "en" entry) yields the value of the lexicographically smallest tag, and an absent map yields "".

### func (*LocaleString) UnmarshalJSON

```go
func (s *LocaleString) UnmarshalJSON(data []byte) error
```

UnmarshalJSON accepts both contract forms: the plain-string shorthand (≡ {"en": …}) and the full locale-map object.

## type LoginSpec

```go
type LoginSpec struct {
	// Path is appended to the scraper Endpoint; must start with "/".
	Path string
	// SecretField is the JSON body key carrying the secret ("apikey").
	SecretField string
	// TokenPath is the JSON path of the issued token ("data.token").
	TokenPath string
	// SecretFields adds further JSON body keys, each carrying the secret named
	// by its AuthRef value and resolved exactly like the scraper's AuthRef —
	// for example {"apikey": "tvdb-api-key"} beside a "pin" SecretField whose
	// AuthRef is the user's subscriber PIN. A missing one fails the exchange
	// like a missing AuthRef. Nil for a single-secret login.
	SecretFields map[string]string
}
```

LoginSpec declares the "login-bearer" token exchange as pure data (the TheTVDB v4 POST /login shape): the engine POSTs {SecretField: \<secret>} as JSON to Endpoint+Path and uses the string at TokenPath in the JSON response as the bearer token for subsequent requests.

## type MatchScorer

```go
type MatchScorer interface {
	Score(candidate Candidate, parsed ParsedMedia) float64
}
```

MatchScorer scores how confidently one identification Candidate matches a file's parsed guess. Score MUST return a value in \[0,1] (0 = no confidence, 1 = certain) and must be deterministic for the same inputs; NaN and out-of-range values are contract violations that sdktest.RunScoreConformance and sdktest.RunMatchCorpus fail loudly rather than pick on.

## type MediaFieldParser

```go
type MediaFieldParser interface {
	ParseMediaFields(path string, probe ParseProbe) []ParsedTextField
}
```

MediaFieldParser is an optional extension for parser hooks that can derive plugin-declared text Media fields from the same file-local metadata.

## type MediaFieldRoute

```go
type MediaFieldRoute struct {
	// Builtin is true for the bare BuiltinMediaFields keys.
	Builtin bool
	// CandidateSignal is true for the bare candidateSignalFields keys — a
	// scorer-only ranking input the consumer reads onto the Candidate and never
	// writes as Media metadata.
	CandidateSignal bool
	// MediaField is the declared MediaFields FieldSpec name a "media.<name>"
	// key targets (the prefix stripped). Empty for built-ins.
	MediaField string
	// Type is the declared FieldSpec type of MediaField (one of FieldTypes).
	// Empty for built-ins.
	Type string
}
```

MediaFieldRoute is one resolved FieldMap/ImpliedMediaFields key: whether it targets a core built-in or a plugin Media field, and (for plugin fields) the declared FieldSpec name and type the value parses against.

### func ClassifyMediaFieldKey

```go
func ClassifyMediaFieldKey(key string, mediaFields map[string]string) (MediaFieldRoute, error)
```

ClassifyMediaFieldKey resolves one FieldMap/ImpliedMediaFields key for a validated bundle's declared Media fields.

## type MediaSortSpec

```go
type MediaSortSpec struct {
	// Name is the identifier a host sort request names — a lowercase slug,
	// never localized, unique among the bundle's MediaSorts and MediaFields
	// (a host sort names either in one namespace).
	Name string
	// Label is the display label clients render for the sort (a locale map
	// with an "en" entry).
	Label LocaleString
	// Fields lists 1 to MaxMediaSortFields declared Sortable text
	// MediaFields by Name, in key order, each at most once.
	Fields []string
}
```

MediaSortSpec is a plugin-named order over its own Media fields (Bundle. MediaSorts): karaoke's "Disc order" sorts by brand, then disc, then track. Hosts order a Library browse by each field in turn, ignoring case, then by title; an item without a value for a key sorts after the items that have one, before the next key decides.

## type NamingPresetSpec

```go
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
```

NamingPresetSpec declares one plugin-owned file-naming template preset.

## type OriginHeader

```go
type OriginHeader struct {
	// Name is an HTTP header-name token. Hop-by-hop and framing headers
	// (Host, Content-Length, Transfer-Encoding, Connection, Upgrade, TE,
	// Trailer, Keep-Alive and any Proxy-*) are refused.
	Name string
	// Value may be empty and may not hold a control character other than
	// horizontal tab.
	Value string
}
```

OriginHeader is one request header core sends to a live origin. Its Value is secret and is redacted the same way a LiveOrigin is.

### func (OriginHeader) Format

```go
func (h OriginHeader) Format(f fmt.State, _ rune)
```

Format writes String for every fmt verb and flag.

### func (OriginHeader) LogValue

```go
func (h OriginHeader) LogValue() slog.Value
```

LogValue logs h as a group with its value redacted.

### func (OriginHeader) MarshalJSON

```go
func (h OriginHeader) MarshalJSON() ([]byte, error)
```

MarshalJSON encodes h with its value redacted.

### func (OriginHeader) String

```go
func (h OriginHeader) String() string
```

String describes h with its value redacted.

## type ParseContext

```go
type ParseContext struct {
	DirectoryMediaFileCount DirectoryMediaFileCount
	// FamilyScope is the Library's plugin-declared family scope (a Value from
	// Bundle.FamilyScopes), or "" when absent or unknown. It is opaque plugin
	// data stored on the Library row and forwarded verbatim by scan; parsers
	// MUST treat "" or unrecognized values as unknown and preserve their legacy
	// Parse fallback.
	FamilyScope string
}
```

ParseContext is bounded, scan-owned evidence that is not available from one file's path or probe alone. A zero ParseContext is absent context. Producers set a non-zero field only from complete evidence; parsers MUST treat absent or unrecognized values as unknown and preserve their legacy Parse fallback.

## type ParseHintSource

```go
type ParseHintSource string
```

ParseHintSource is the origin class of a ParsedMedia.ProviderIDs hint — the trust axis core ranks identification hints by (an NFO written by a prior manager outranks a folder tag; a sidecar the operator authored outranks both).

```go
const (
	// ParseHintSourceNone is the zero value: no hint carried.
	ParseHintSourceNone ParseHintSource = ""
	// ParseHintSourceFilename means the ID was parsed from the path itself
	// (folder or file name tags such as `{tmdb-123}` / `[imdbid-tt…]`).
	ParseHintSourceFilename ParseHintSource = "filename"
	// ParseHintSourceNFO means the ID came from an NFO document beside the
	// file (`<uniqueid type="…">`).
	ParseHintSourceNFO ParseHintSource = "nfo"
	// ParseHintSourceSidecar means the ID came from a non-NFO sidecar file the
	// operator or a prior tool authored.
	ParseHintSourceSidecar ParseHintSource = "sidecar"
)
```

## type ParseProbe

```go
type ParseProbe struct {
	HasVideo        bool
	HasAudio        bool
	DurationSeconds int
	Tags            map[string]string
}
```

ParseProbe is scan's view of the FFmpeg probe handed to the parser.

## type ParsedField

```go
type ParsedField struct {
	Name string
	Text string
	Date time.Time
}
```

ParsedField is a parser-derived Media field with the small typed vocabulary scan can safely persist absent-only. Exactly one of Text and Date carries the value: a text field sets Text and leaves Date zero; a date field sets Date and leaves Text empty. TypedMediaFieldParser yields these (its date-capable shape); the older MediaFieldParser yields text-only ParsedTextField values.

## type ParsedMedia

```go
type ParsedMedia struct {
	Title string
	Class string
	Year  int
	// Sequence is decimal-compatible text so plugins can carry fractional order
	// such as audiobook series position "4.5" without a second seam.
	Sequence  string
	Index     int
	IndexEnd  int
	PartGroup string
	// AbsoluteOrdinal is an optional absolute item-ordinal (shape-named, never
	// domain-named) for sources that number items continuously across a series
	// rather than resetting per season/volume (e.g. anime absolute episode
	// numbering). 0 = not carried. Unpopulated until an anime-numbering source
	// lands; present now so that source doesn't need a second seam change.
	AbsoluteOrdinal int
	// ProviderIDs carries external identification IDs the parser found in
	// file-local evidence — a `{tmdb-123}` folder tag, an NFO `<uniqueid>`, a
	// sidecar — keyed by provider name from the closed ProviderIDVocabulary:
	// "tmdb", "imdb", "tvdb", "anidb", "isbn", "asin", and "musicbrainz-<entity>" (any
	// lowercase entity suffix, e.g. "musicbrainz-release"). Values are the
	// provider's own ID text, verbatim. Nil means no hint was carried (the
	// legacy shape). Core treats a carried ID as an identification Parse Hint:
	// a lookup-by-ID short circuit ranked by HintSource trust, never
	// a silent override of the scored match. Unknown provider keys are a
	// contract violation (ValidProviderIDKey) that sdktest surfaces loudly.
	ProviderIDs map[string]string
	// HintSource names where ProviderIDs came from so core can rank trust:
	// one of ParseHintSources ("filename", "nfo", "sidecar"). Empty when
	// ProviderIDs is nil; required non-empty when ProviderIDs is populated.
	HintSource ParseHintSource
	// VersionLabel names which version of a title this file is when one title
	// ships as several files (shape-named: a resolution, cut or edition label
	// such as "1080p" or "Extended"). Empty means the file carries no version
	// label (the default version, and the legacy shape). Core groups the
	// non-part files of one directory that parse to the same title, year and
	// ordinals under one Media as Versions only when at least one of them
	// carries a label, and shows the label in every client's version picker.
	// Must satisfy ValidVersionLabel.
	VersionLabel string
	// Hints carries optional, plugin-chosen values for scraper searches.
	// Keys must satisfy ValidHintKey. A parse result may carry at most 16
	// entries, each at most 256 bytes. An empty value is treated as missing
	// during search. Hints do not use HintSource or ProviderIDVocabulary.
	Hints map[string]string `json:",omitempty"`
}
```

ParsedMedia is a filename parser's best guess for one unidentified file.

## type ParsedTextField

```go
type ParsedTextField struct {
	Name string
	Text string
}
```

ParsedTextField is a plugin parser's best-effort text Media field derived from file-local metadata.

## type PartyTerms

```go
type PartyTerms struct {
	// Party is the name of the session itself.
	Party LocaleString `json:",omitempty"`
	// Participant and Participants name one person taking turns, and several.
	Participant  LocaleString `json:",omitempty"`
	Participants LocaleString `json:",omitempty"`
	// Request and Requests name one queued item, and several.
	Request  LocaleString `json:",omitempty"`
	Requests LocaleString `json:",omitempty"`
	// Stage names the screen that shows the current turn.
	Stage LocaleString `json:",omitempty"`
}
```

PartyTerms names the parts of core's generic party session (ADR-0237) for one plugin, as locale maps: a karaoke plugin calls the party "Karaoke party", a participant a "Singer" and a request a "Song". Hosts use these nouns in their own copy and phrase counts themselves.

## type PermissionPolicy

```go
type PermissionPolicy struct {
	Label       LocaleString
	Description LocaleString
	HighRisk    bool
}
```

PermissionPolicy is the host-owned minimum presentation and risk policy for one permission kind. Plugins cannot replace its Label or Description, or lower its HighRisk classification.

### func PermissionPolicyFor

```go
func PermissionPolicyFor(kind string) (PermissionPolicy, bool)
```

PermissionPolicyFor returns the host-owned minimum policy for kind. Unknown kinds fail closed. Returned locale maps are copies.

## type PermissionSpec

```go
type PermissionSpec struct {
	Kind        string
	Label       LocaleString
	Description LocaleString
	Context     LocaleString
	HighRisk    bool
}
```

PermissionSpec declares one permission a plugin requests or needs for an action. Label and Description must equal PermissionPolicyFor(Kind); Context is the plugin's optional additive explanation. HighRisk cannot be lower than the host-owned classification.

## type PlayerSpec

```go
type PlayerSpec struct {
	SchemaVersion int    `json:"schemaVersion,omitempty"`
	ID            string `json:"id,omitempty"`
	// AppliesTo selects the plays the spec presents, by the plugin's own
	// EntityKinds names and MediaClasses. Absent selects every play.
	AppliesTo *PlayerSpecAppliesTo `json:"appliesTo,omitempty"`
	// Extends names the preset this spec inherits (PlayerSpecPresets).
	Extends string `json:"extends,omitempty"`
	// RequiredCapabilities lists PlayerSpecCapabilityIDs a client must render
	// to play at all; each must be used by the spec.
	RequiredCapabilities []string                   `json:"requiredCapabilities,omitzero"`
	Stage                string                     `json:"stage,omitempty"`
	AudioStage           *PlayerSpecAudioStage      `json:"audioStage,omitempty"`
	Transport            *PlayerSpecTransport       `json:"transport,omitempty"`
	Skip                 *PlayerSpecSkip            `json:"skip,omitempty"`
	Inputs               *PlayerSpecInputs          `json:"inputs,omitempty"`
	Sheet                *PlayerSpecSheet           `json:"sheet,omitempty"`
	PlaybackOptions      *PlayerSpecPlaybackOptions `json:"playbackOptions,omitempty"`
	Queue                *PlayerSpecQueue           `json:"queue,omitempty"`
	Markers              *PlayerSpecMarkers         `json:"markers,omitempty"`
	// More lists overflow-menu entries: PlayerSpecHostMoreActions, or
	// "action:<id>" naming one of the bundle's own Actions (at most 4).
	More []string `json:"more,omitzero"`
	// contains filtered or unexported fields
}
```

PlayerSpec is one plugin-declared player presentation (ADR-0246) in the declared form of the core-owned contract contracts/player-spec/v1/schema.json. Only SchemaVersion and ID are required; every other field is optional and an absent field inherits from the preset named by Extends (or from the stream-shape preset when Extends is empty). Pointer and nil-slice fields distinguish "absent, inherit" from an explicit value: a non-nil empty slice is declared as \[] and replaces the inherited list.

Every value is a closed shape-named vocabulary: see PlayerSpecControls, PlayerSpecTabs and the other PlayerSpec\* accessors. ValidateBundle rejects a bundle whose specs break the contract with a \*PlayerSpecError.

A PlayerSpec decoded from JSON that its typed fields cannot represent exactly (an unknown key, a mistyped value, a newer schemaVersion) keeps the declared bytes, so validation reports what was declared and a newer spec round-trips unchanged. Changing the typed fields of such a value does not change its JSON; build a new PlayerSpec instead.

### func (PlayerSpec) MarshalJSON

```go
func (s PlayerSpec) MarshalJSON() ([]byte, error)
```

MarshalJSON encodes the declared form. A value decoded from JSON its typed fields cannot represent re-encodes the declared bytes unchanged.

### func (*PlayerSpec) UnmarshalJSON

```go
func (s *PlayerSpec) UnmarshalJSON(data []byte) error
```

UnmarshalJSON decodes the declared form. It never fails on contract violations: those are ValidateBundle's to report, by name. It fails only on malformed JSON.

## type PlayerSpecAppliesTo

```go
type PlayerSpecAppliesTo struct {
	EntityKinds  []string `json:"entityKinds,omitzero"`
	MediaClasses []string `json:"mediaClasses,omitzero"`
}
```

PlayerSpecAppliesTo is a spec's selector.

## type PlayerSpecAudioStage

```go
type PlayerSpecAudioStage struct {
	ArtworkSlot  string `json:"artworkSlot,omitempty"`
	SubtitleLine string `json:"subtitleLine,omitempty"`
}
```

PlayerSpecAudioStage configures the audio-only stage.

## type PlayerSpecConditionalOffer

```go
type PlayerSpecConditionalOffer struct {
	Offered *PlayerSpecOfferCondition `json:"offered,omitempty"`
}
```

PlayerSpecConditionalOffer is an option the host offers only when a stream fact holds: quality takes PlayerSpecOfferWhenVideo and version PlayerSpecOfferWhenMultiple. Neither may be offered unconditionally.

## type PlayerSpecContext

```go
type PlayerSpecContext struct {
	EntityKinds  []string `json:"entityKinds,omitempty"`
	MediaClasses []string `json:"mediaClasses,omitempty"`
	Actions      []string `json:"actions,omitempty"`
}
```

PlayerSpecContext is what specs are validated against: the declaring bundle's own EntityKinds names, MediaClasses and Action IDs.

## type PlayerSpecDiagnostic

```go
type PlayerSpecDiagnostic struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Path     string `json:"path"`
	SpecID   string `json:"specId,omitempty"`
}
```

PlayerSpecDiagnostic is one validation finding: a code, its severity, the JSON path inside the spec (or "playerSpecs\[i]..." for bundle rules) and the declaring spec's id when it has one.

### func ValidatePlayerSpecs

```go
func ValidatePlayerSpecs(specs []json.RawMessage, ctx PlayerSpecContext) ([]string, []PlayerSpecDiagnostic)
```

ValidatePlayerSpecs validates every declared spec, then the bundle rules: unique ids, and no two specs selecting the same plays at the same specificity. It returns the ids of the specs a host may use, in declared order, and every diagnostic. Any error-severity diagnostic rejects all of them (accepted is nil); a spec with a newer schemaVersion only warns and is left out.

## type PlayerSpecError

```go
type PlayerSpecError struct {
	Diagnostics []PlayerSpecDiagnostic
}
```

PlayerSpecError reports the error-severity diagnostics that reject a bundle's Player Specs. errors.Is(err, ErrInvalidPlayerSpec) holds for it.

### func (*PlayerSpecError) Error

```go
func (e *PlayerSpecError) Error() string
```

### func (*PlayerSpecError) HasCode

```go
func (e *PlayerSpecError) HasCode(code string) bool
```

HasCode reports whether any diagnostic carries code.

### func (*PlayerSpecError) Unwrap

```go
func (e *PlayerSpecError) Unwrap() error
```

Unwrap returns ErrInvalidPlayerSpec.

## type PlayerSpecInputs

```go
type PlayerSpecInputs struct {
	Horizontal   string `json:"horizontal,omitempty"`
	NextPrevious string `json:"nextPrevious,omitempty"`
	Vertical     string `json:"vertical,omitempty"`
	SystemSkip   string `json:"systemSkip,omitempty"`
}
```

PlayerSpecInputs maps directional, next/previous and system-skip input.

## type PlayerSpecMarkers

```go
type PlayerSpecMarkers struct {
	Intro   string `json:"intro,omitempty"`
	Recap   string `json:"recap,omitempty"`
	Credits string `json:"credits,omitempty"`
	Ad      string `json:"ad,omitempty"`
}
```

PlayerSpecMarkers gives the affordance for each Marker segment kind.

## type PlayerSpecOfferCondition

```go
type PlayerSpecOfferCondition string
```

PlayerSpecOfferCondition is a conditional offer. The zero value, PlayerSpecOfferNever, serializes as false.

```go
const (
	PlayerSpecOfferNever        PlayerSpecOfferCondition = ""
	PlayerSpecOfferWhenVideo    PlayerSpecOfferCondition = "when-video"
	PlayerSpecOfferWhenMultiple PlayerSpecOfferCondition = "when-multiple"
)
```

Conditional offer values.

### func (PlayerSpecOfferCondition) MarshalJSON

```go
func (c PlayerSpecOfferCondition) MarshalJSON() ([]byte, error)
```

MarshalJSON encodes PlayerSpecOfferNever as false and any other value as its string.

### func (*PlayerSpecOfferCondition) UnmarshalJSON

```go
func (c *PlayerSpecOfferCondition) UnmarshalJSON(data []byte) error
```

UnmarshalJSON accepts false or a string.

## type PlayerSpecOption

```go
type PlayerSpecOption struct {
	Offered *bool `json:"offered,omitempty"`
}
```

PlayerSpecOption is an option with only an offered flag.

## type PlayerSpecPlaybackOptions

```go
type PlayerSpecPlaybackOptions struct {
	Speed       *PlayerSpecSpeedOption      `json:"speed,omitempty"`
	SleepTimer  *PlayerSpecSleepTimerOption `json:"sleep-timer,omitempty"`
	TrimSilence *PlayerSpecOption           `json:"trim-silence,omitempty"`
	KeyTempo    *PlayerSpecOption           `json:"key-tempo,omitempty"`
	Quality     *PlayerSpecConditionalOffer `json:"quality,omitempty"`
	Version     *PlayerSpecConditionalOffer `json:"version,omitempty"`
}
```

PlayerSpecPlaybackOptions declares which playback options the player offers.

## type PlayerSpecQueue

```go
type PlayerSpecQueue struct {
	UpNext           string `json:"upNext,omitempty"`
	AutoplayNext     *bool  `json:"autoplayNext,omitempty"`
	PostPlay         string `json:"postPlay,omitempty"`
	CountdownSeconds *int   `json:"countdownSeconds,omitempty"`
}
```

PlayerSpecQueue configures up-next and post-play.

## type PlayerSpecSheet

```go
type PlayerSpecSheet struct {
	Tabs []PlayerSpecSheetTab `json:"tabs,omitzero"`
}
```

PlayerSpecSheet lists the info sheet's tabs in order.

## type PlayerSpecSheetTab

```go
type PlayerSpecSheetTab struct {
	Tab  string `json:"tab"`
	When string `json:"when,omitempty"`
}
```

PlayerSpecSheetTab is one info sheet tab. An empty When means "always".

## type PlayerSpecSkip

```go
type PlayerSpecSkip struct {
	Back    *int `json:"back,omitempty"`
	Forward *int `json:"forward,omitempty"`
}
```

PlayerSpecSkip holds skip intervals in whole seconds.

## type PlayerSpecSleepTimerOption

```go
type PlayerSpecSleepTimerOption struct {
	Offered        *bool `json:"offered,omitempty"`
	PresetsMinutes []int `json:"presetsMinutes,omitzero"`
	EndOfItem      *bool `json:"endOfItem,omitempty"`
	EndOfChapter   *bool `json:"endOfChapter,omitempty"`
}
```

PlayerSpecSleepTimerOption configures the sleep timer.

## type PlayerSpecSpeedOption

```go
type PlayerSpecSpeedOption struct {
	Offered  *bool     `json:"offered,omitempty"`
	Steps    []float64 `json:"steps,omitzero"`
	Default  *float64  `json:"default,omitempty"`
	Remember string    `json:"remember,omitempty"`
}
```

PlayerSpecSpeedOption configures playback speed.

## type PlayerSpecTransport

```go
type PlayerSpecTransport struct {
	Primary   []string `json:"primary,omitzero"`
	Secondary []string `json:"secondary,omitzero"`
}
```

PlayerSpecTransport holds the ordered transport control rows. The host adds play-pause to the primary row when it is missing.

## type PresetRenderer

```go
type PresetRenderer struct {
	// contains filtered or unexported fields
}
```

PresetRenderer names a Media item with one preset and the presets its Alternatives reach. Hosts and sdktest share it so both pick the same name.

### func (*PresetRenderer) ConditionFields

```go
func (r *PresetRenderer) ConditionFields() []string
```

ConditionFields returns the names of the fields the candidates' AppliesWhen conditions read, sorted and each once. A field left out of the Context reads as absent, which can select another candidate.

### func (*PresetRenderer) Render

```go
func (r *PresetRenderer) Render(ctx filetemplate.Context) (filetemplate.RenderResult, bool)
```

Render returns the path of the first candidate that applies to ctx and renders with nothing missing. It reports false when there is none.

### func (*PresetRenderer) Selects

```go
func (r *PresetRenderer) Selects() bool
```

Selects reports whether the preset declares alternatives or conditions, so that an item can be left without a name.

### func (*PresetRenderer) Tokens

```go
func (r *PresetRenderer) Tokens() []filetemplate.Token
```

Tokens returns the tokens of every candidate's template. A host that loads only what rendering needs must also load ConditionFields.

## type ProducerCheckpoint

```go
type ProducerCheckpoint struct {
	SchemaVersion uint   `json:"schemaVersion"`
	FormatVersion uint   `json:"formatVersion"`
	BindingSHA256 string `json:"bindingSha256"`
	Value         string `json:"value"`
}
```

ProducerCheckpoint is a bounded producer-owned resume value. Core persists it atomically but does not interpret Value.

### func (ProducerCheckpoint) GoString

```go
func (ProducerCheckpoint) GoString() string
```

GoString redacts the worker-controlled checkpoint under %#v.

### func (ProducerCheckpoint) LogValue

```go
func (ProducerCheckpoint) LogValue() slog.Value
```

LogValue redacts the worker-controlled checkpoint under slog.

### func (ProducerCheckpoint) String

```go
func (ProducerCheckpoint) String() string
```

String redacts the worker-controlled checkpoint under fmt.

### func (ProducerCheckpoint) Validate

```go
func (c ProducerCheckpoint) Validate() error
```

Validate checks a checkpoint while leaving its value opaque.

## type ProducerJob

```go
type ProducerJob struct {
	SchemaVersion             uint         `json:"schemaVersion"`
	JobID                     string       `json:"jobId"`
	Kind                      string       `json:"kind"`
	Inputs                    []StagedFile `json:"inputs"`
	ArtifactStagingCapability string       `json:"artifactStagingCapability"`
	PublicationIntentSHA256   string       `json:"publicationIntentSha256"`
	CausationToken            string       `json:"causationToken"`
	// BindingSHA256 authenticates a Core-owned canonical job statement. Core
	// MUST bind at least the plugin, action, job identity, ordered staged input
	// metadata, generation plan, admitted provider/runtime revision,
	// publication destination and capability expiry. It is not worker-chosen.
	BindingSHA256 string              `json:"bindingSha256"`
	Checkpoint    *ProducerCheckpoint `json:"checkpoint,omitempty"`
}
```

ProducerJob is one capability-scoped invocation. PublicationIntentSHA256 is a non-secret digest of the Core-owned publication intent; Core never gives a worker the destination's bearer authority. ArtifactStagingCapability is a separate write-only capability confined to this job's private staging namespace. CausationToken binds every resulting mutation to Core's loop-containment chain.

### func (ProducerJob) GoString

```go
func (ProducerJob) GoString() string
```

GoString redacts job capabilities, causation and checkpoint under %#v.

### func (ProducerJob) LogValue

```go
func (ProducerJob) LogValue() slog.Value
```

LogValue redacts job capabilities, causation and checkpoint under slog.

### func (ProducerJob) String

```go
func (ProducerJob) String() string
```

String redacts job capabilities, causation and checkpoint under fmt.

### func (ProducerJob) Validate

```go
func (j ProducerJob) Validate() error
```

Validate checks one producer invocation without interpreting capabilities, causation or checkpoint values.

## type ProducerResult

```go
type ProducerResult struct {
	SchemaVersion           uint                `json:"schemaVersion"`
	JobID                   string              `json:"jobId"`
	PublicationIntentSHA256 string              `json:"publicationIntentSha256"`
	BindingSHA256           string              `json:"bindingSha256"`
	Artifacts               []GeneratedArtifact `json:"artifacts"`
}
```

ProducerResult binds completed artifacts back to the exact non-secret publication intent Core selected for their job. Publication authority stays server-side and is never sent to or echoed by a worker.

### func (ProducerResult) GoString

```go
func (ProducerResult) GoString() string
```

GoString redacts result capabilities and nested artifacts under %#v.

### func (ProducerResult) LogValue

```go
func (ProducerResult) LogValue() slog.Value
```

LogValue redacts result capabilities and nested artifacts under slog.

### func (ProducerResult) String

```go
func (ProducerResult) String() string
```

String redacts result capabilities and nested artifacts under fmt.

## type ProducerSpec

```go
type ProducerSpec struct {
	SchemaVersion uint
	JobKind       string
	Inputs        []StagedInputSpec
	Provider      ProviderRequirement
	Outputs       []GeneratedOutputSpec
}
```

ProducerSpec declares the bounded asynchronous producer behind an action. It is pure metadata; a host must separately implement and authorize every staging, job and publication capability.

### func (ProducerSpec) Validate

```go
func (s ProducerSpec) Validate() error
```

Validate checks the complete producer declaration independently of a Bundle. Bundle validation additionally checks action permissions.

### func (ProducerSpec) ValidateArtifact

```go
func (s ProducerSpec) ValidateArtifact(artifact GeneratedArtifact) error
```

ValidateArtifact checks a completed artifact against one declared output.

### func (ProducerSpec) ValidateJob

```go
func (s ProducerSpec) ValidateJob(job ProducerJob) error
```

ValidateJob checks an invocation against this declaration. It rejects unknown inputs and enforces each input's declared media type and byte limit.

### func (ProducerSpec) ValidateResult

```go
func (s ProducerSpec) ValidateResult(job ProducerJob, result ProducerResult) error
```

ValidateResult binds completed artifacts to their job and non-secret publication intent, then checks each against one distinct declared output.

## type ProvenanceNotice

```go
type ProvenanceNotice struct {
	Filename string `json:"filename"`
	SHA256   string `json:"sha256"`
}
```

ProvenanceNotice binds a license, model-card, dataset-card, NOTICE or other attribution artifact by a safe display filename and exact digest. Core owns the corresponding bytes in its provenance record keyed by component digest.

## type ProviderFetchClient

```go
type ProviderFetchClient interface {
	FetchProviderDocument(ctx context.Context, purpose string, parameters map[string]string) ([]byte, error)
}
```

ProviderFetchClient is an opaque, host-issued client for one provider capability. A plugin selects only a host-declared purpose and bounded non-secret parameters; it never receives the capability bearer, provider origin, request path, credentials, secret references, transport request or receipt.

Implementations must honor ctx, must not mutate or retain parameters, and must return no response bytes on failure. They own request validation, secret resolution, egress and peer policy, redirects, response limits, successful-response authority-reflection checks, admission, revocation, receipt validation and secret-blind diagnostics. An implementation must fail closed rather than fall back to a raw URL or plugin-owned transport.

## type ProviderRequirement

```go
type ProviderRequirement struct {
	TaskClass string
	Resources ResourceSpec
}
```

ProviderRequirement declares the task-shaped provider and maximum resources a producer job may consume. It conveys no model, device, network, shell, credential or filesystem authority.

### func (ProviderRequirement) Validate

```go
func (r ProviderRequirement) Validate() error
```

Validate checks a provider requirement and its bounded resource envelope.

## type Rating

```go
type Rating struct {
	// Present is true when the parser populated a rating for this item, so an
	// unrated item is distinguishable from a genuine 0-value rating.
	Present bool
	// Value is the rating on the source's native scale (e.g. 4 of a 5-star
	// scale, 8.5 of a 10-point scale).
	Value float64
	// Scale is the maximum value of the source's rating scale (e.g. 5, 10,
	// 100) — required whenever Present, since the handler cannot interpret
	// Value without knowing the scale it was recorded on.
	Scale float64
}
```

Rating is one imported per-Profile numeric rating ("Numeric or star ratings → per-Profile ratings"). It carries the value on the source's own scale rather than a pre-normalized number, so the handler rescales generically instead of the seam assuming any one source's 5-star/10-point/100-point convention (invariant #1 — generic by shape).

## type ReferenceDocument

```go
type ReferenceDocument struct {
	// Path is appended to the scraper Endpoint; must start with "/". It may
	// use {config.<name>} substitutions and no other placeholder.
	Path string
	// CacheHours is how long the engine reuses a fetched copy. Zero means
	// one week (168 hours), the usual guidance for static lookup endpoints;
	// it must not be negative or exceed 8760 (one year).
	CacheHours int
}
```

ReferenceDocument declares a static lookup document a scraper's map paths can read from (TheTVDB's /artwork/types): fetched with the scraper's authorization and cached by the engine, so ids that the source assigns are looked up instead of hard-coded.

## type RelationAttributeSpec

```go
type RelationAttributeSpec struct {
	// Name is the schema identifier the attribute value keys on — never
	// localized.
	Name string
	// Type is one of FieldTypes; the type the resolved attribute value parses
	// against at hydration.
	Type string
}
```

RelationAttributeSpec is one typed attribute a relation's rows may carry: a schema-identifier name plus a declared type (one of FieldTypes). It is the typed counterpart to RelationSpec.Attributes' bare strings.

## type RelationSpec

```go
type RelationSpec struct {
	Name   string
	ToKind string
	// Attributes names the render-only string attributes relation rows may
	// carry. Untyped: every value is a string. Use TypedAttributes to declare a
	// non-string type for an attribute.
	Attributes []string
	// TypedAttributes declares relation-row attributes carrying a parsed type
	// (a billing "number", an aired "date") rather than a bare string. Each
	// name must not also appear in Attributes; each Type is one of FieldTypes.
	// The value stays plugin data; the SDK records only the declared name+type.
	TypedAttributes []RelationAttributeSpec
	// Cardinality is one of RelationCardinalities; empty means "many". The
	// store enforces "one" on Media-targeted relations (a second source
	// entity replaces the first, never duplicates).
	Cardinality string
}
```

RelationSpec is a declared relation between kinds. Cast/credit-style links are relations with attributes, never entities. ToKind names a declared kind or MediaKindName.

## type ResourceSpec

```go
type ResourceSpec struct {
	CPUUnits        int
	MemoryBytes     int64
	ScratchBytes    int64
	WallTimeSeconds int64
	GPU             string
}
```

ResourceSpec is a producer's maximum resource envelope. CPUUnits is the maximum logical CPU concurrency, while memory, scratch and wall time are hard ceilings. GPU is one of GPUPostures.

### func (ResourceSpec) Validate

```go
func (r ResourceSpec) Validate() error
```

Validate checks that every resource ceiling is explicit and host-bounded.

## type ScheduleSlot

```go
type ScheduleSlot struct {
	// SourceKey is the LiveSource.Key the slot belongs to.
	SourceKey string
	// Start is when the slot begins.
	Start time.Time
	// End is when the slot ends, exclusive. A slot whose End is not after
	// Start is dropped.
	End time.Time
	// Title, Subtitle and Summary are display text.
	Title    string
	Subtitle string
	Summary  string
	// Tags are free-form plugin labels for the slot; core trims them,
	// removes duplicates and keeps the first 16.
	Tags []string
	// ArtworkRef is the address of the slot's artwork image, fetched by the
	// host through its own egress limits. Empty means none.
	ArtworkRef string
	// Rating is the slot's content rating. When the bundle declares a
	// CertificationScale, use one of its values so a managed profile's
	// ceiling applies: core then returns a slot above the ceiling withheld,
	// with its time span but no text or artwork.
	Rating string
}
```

ScheduleSlot is one Schedule Slot on a Live Source: what airs on it from Start until End. Slots are schedule rows, not Media.

## type ScheduleWindow

```go
type ScheduleWindow struct {
	From time.Time
	To   time.Time
}
```

ScheduleWindow is the half-open span \[From, To) that core keeps Schedule Slots for and asks a provider to fill.

### func (ScheduleWindow) Validate

```go
func (w ScheduleWindow) Validate() error
```

Validate returns ErrInvalidScheduleWindow unless To is after From and the window is at most MaxScheduleWindow long.

## type ScraperSpec

```go
type ScraperSpec struct {
	ID string
	// DisplayName is the optional human source name shown in scraper selection
	// surfaces (a locale map). Absent means clients fall back to ID.
	DisplayName LocaleString
	// Attribution is the credit the data source's terms require wherever its
	// metadata is shown; nil when the source requires none.
	Attribution *Attribution
	Kind        string
	// Endpoint is the base URL (https required outside tests).
	Endpoint string
	// AuthRef names the config/secret-store entry holding credentials.
	AuthRef string
	// OptionalAuth permits a scraper with an AuthRef to be omitted from the
	// active scraper set when that credential is unset.
	OptionalAuth bool
	// AuthStyle says how the AuthRef secret is presented — one of the fixed
	// AuthStyleForms. Empty means "bearer". Styles only make sense with an
	// AuthRef.
	AuthStyle string
	// CredentialHelp tells clients what the owner enters for AuthRef and
	// where to get it ("Subscriber PIN", "Subscribe at thetvdb.com"), so a
	// credential that is not an API key is not presented as one. Nil keeps
	// the default key presentation. Ignored without an AuthRef.
	CredentialHelp *CredentialHelp
	// ClientAuth declares an optional second credential the engine sends
	// beside AuthRef on every request: a per-owner personal key that some
	// sources accept next to the project key (fanart.tv's client_key beside
	// its api_key). The engine omits it while the owner has not set it; a
	// missing personal key never fails a request. Requires AuthRef. Nil
	// means the scraper presents one credential.
	ClientAuth *ClientAuthSpec `json:",omitempty"`
	// Login declares the "login-bearer" style's token exchange; nil for
	// every other style.
	Login *LoginSpec
	// ReferenceDocuments names static lookup documents (name → declaration)
	// that FieldMap, ArtworkMap, SearchFieldMap and SearchArtworkMap paths
	// may read through a {ref.<name>:<path>} placeholder: the placeholder is
	// replaced by the scalar at <path> in the named document before the map
	// path resolves, so data.artworks[type={ref.artwork-types:data[slug=background,recordType=series].id}].image
	// selects artwork by the source's own type id. A placeholder that does
	// not resolve leaves its map path unresolved (omitted, never an error).
	// Names follow the config-field slug shape. http-json scrapers only.
	ReferenceDocuments map[string]ReferenceDocument
	// Signature declares the "signature:<name>" style's per-request-signature
	// archetype; nil for every other style. The declared Archetype must be one
	// of SignatureArchetypes and must match the AuthStyle's <name> suffix.
	Signature *SignatureSpec
	// LookupTemplate builds the per-item request: path (http-json), GraphQL
	// query body (http-graphql), or feed URL template (rss). Substitutions:
	// {id}, the fingerprint variables {phash}, {oshash}, {duration}
	// (content-identity lookups), the parsed ordinals {sequence} and {index}
	// (ParsedMedia.Sequence and ParsedMedia.Index of the looked-up Media), and
	// {config.<name>} for a declared Bundle.ConfigFields entry. Fingerprint
	// and ordinal values the engine does not know substitute as the empty
	// string — placeholders never reach a remote API literally. On a scraper
	// that declares at least two Children levels it may also name {parent}:
	// the Key of the row the operator chose at the penultimate child level
	// (the row whose children the final level lists), so a recording lookup
	// can name the chosen release ("/recording/{id}?release={parent}"). Such a
	// scraper is manual-only: the host never auto-identifies with it and
	// refuses a lookup that has no parent. {parent} is a validation error on a
	// scraper with fewer than two Children levels.
	LookupTemplate string
	// ItemLookupTemplate optionally fetches a per-item document after the
	// LookupTemplate document: the same {id} plus {sequence} and {index}
	// address one item inside the looked-up container
	// ("/tv/{id}/season/{sequence}/episode/{index}"). ItemFieldMap and
	// ItemArtworkMap map that document, and their values override the
	// FieldMap/ArtworkMap values for the same field or slot; Transforms apply
	// by field name as usual. A template naming {sequence} or {index} the host
	// does not know skips the item fetch, and a failed item fetch leaves the
	// main mapping unchanged. It may name {parent} under LookupTemplate's
	// rule: only with at least two Children levels, making the scraper
	// manual-only. http-json only; requires LookupTemplate and must contain
	// {id}.
	ItemLookupTemplate string
	// ItemFieldMap maps core field names to ItemLookupTemplate document paths
	// (FieldMap's addressing and vocabulary, including the {sequence},
	// {index} and {parent} predicate values). Requires ItemLookupTemplate.
	ItemFieldMap map[string]string
	// ItemArtworkMap maps artwork slots to ItemLookupTemplate document paths
	// (ArtworkMap's addressing and vocabulary, including the {sequence},
	// {index} and {parent} predicate values). Requires ItemLookupTemplate.
	ItemArtworkMap map[string]string
	// LookupByIDTemplate optionally resolves a ParsedMedia.ProviderIDs hint
	// without a search round-trip: provider key (ProviderIDVocabulary) →
	// request template in LookupTemplate's shape, with {id} substituting the
	// hinted provider ID (TMDB's "/find/{id}?external_source=imdb_id" for an
	// "imdb" hint, "/movie/{id}" for "tmdb"). The fetched document is the
	// lookup document: FieldMap/ArtworkMap/EntityMaps resolve against it.
	// Nil or absent for a provider means the hint cannot short-circuit this
	// scraper and identification runs the ordinary search path. Each key must
	// pass ValidProviderIDKey and each template must contain {id}
	// (ValidateLookupByIDTemplates). It may also use LookupTemplate's
	// {config.<name>} substitutions. Network kinds only.
	LookupByIDTemplate map[string]string
	// LookupByIDRecordIDPaths turns chosen LookupByIDTemplate entries into
	// resolvers, keyed by the same provider: the document that provider's
	// template fetches is read only for this scraper's own record id at the
	// path, and the result is the ordinary LookupTemplate lookup of that id.
	// A source whose external-id endpoint answers with a summary record
	// (TheTVDB's /search/remoteid/{id} → data[0].series.id) then yields the
	// same full record as a search match. Providers without an entry map the
	// fetched document directly. http-json only; requires LookupTemplate, and
	// every key must name a LookupByIDTemplate provider.
	LookupByIDRecordIDPaths map[string]string
	// SearchTemplate builds the free-text identification request; {query},
	// {query.lucene}, and the fingerprint variables substitute (a
	// fingerprint-driven search queries by content identity instead of free
	// text). {query.lucene} escapes the free-text query for Apache Lucene query
	// parser syntax (prefixing \, +, -, !, (, ), :, ^, [, ], ", {, }, ~, *, ?,
	// |, &, and / with \) before applying the same transport escaping as
	// {query} (net/url.QueryEscape in a URL query, path-escaping in a URL path,
	// or GraphQL string escaping in http-graphql); it is only valid in
	// SearchTemplate. {page} substitutes
	// the one-based search page; {config.<name>} substitutes a declared
	// Bundle.ConfigFields entry. {year} substitutes the year identification
	// parsed or knows for the item; when the year is unknown, a query
	// parameter whose whole value is {year} is dropped from the request
	// rather than sent empty. Within the URL query, {hint.<key>} substitutes
	// the value from ParsedMedia.Hints (key must satisfy ValidHintKey). The host
	// escapes each value with net/url.QueryEscape and substitutes an empty
	// string when the hint is missing or empty. GraphQL request bodies reject
	// hint placeholders until the SDK defines GraphQL value binding. Requires
	// CandidatesPath. Not valid on rss.
	SearchTemplate string
	// RequiredSearchHints lists hint keys referenced by SearchTemplate that
	// must have non-empty values. The host skips this scraper for that search
	// if any is missing or empty. Independent lookups are unaffected. Keys
	// must be unique, and at most 16 may be required.
	RequiredSearchHints []string `json:",omitempty"`
	// MaxPages caps the number of search pages the engine may fetch. Zero
	// means one page, preserving existing scrapers.
	MaxPages int
	// CandidatesPath is the response path of the search results array
	// ("results" for TMDB, "data" for TVDB, the root field for GraphQL);
	// FieldMap/ArtworkMap then apply per array element.
	// Use "$" for a bare response array or append "[?key=value,...]" to an
	// array key or "$" to keep every matching row in response order. A
	// filter-all predicate must end the path. Both forms are list-only
	// syntax shared with ChildListing.ItemsPath.
	CandidatesPath string
	// CandidateIDPath is the element-relative path of a candidate's id —
	// the value a chosen candidate feeds back into LookupTemplate's {id}.
	// Required when both templates are declared.
	CandidateIDPath string
	// Children declares up to three child listing levels below a search
	// candidate, walked in order by a manager picking a container and item
	// (ADR-0068 amendment H). Empty means the scraper offers no child listing.
	Children []ChildListing `json:",omitempty"`
	// FieldMap maps core field names (title, sortTitle, summary, year, …) to response
	// paths (dotted JSON path, GraphQL selection path, or RSS element). A JSON
	// path may use a name[key=value] predicate segment to select the first
	// array element whose key equals value; value may be a literal or a
	// {config.<name>} reference. Example:
	// release_dates.results[iso_3166_1={config.region}].release_dates.0.certification.
	// A leading $[key=value].path tests the root object before resolving
	// path. For example, $[cover-art-archive.front=true].id returns the ID
	// only when the root document advertises front artwork.
	// Both predicate forms may hold several comma-separated key=value
	// conditions, all of which must match ([slug=background,recordType=series]).
	// Each condition tries a literal row key first, then a row-relative
	// dotted path. Values compare as strings: JSON numbers use their numeric
	// string form (integral values omit the decimal point) and booleans use
	// "true" or "false". Null, missing values, arrays and objects never match.
	// A path may list alternatives separated by "||": the first alternative that
	// resolves wins, so a translated value can fall back to the original
	// (data.translations.nameTranslations[language={config.language}].name||data.name).
	// A predicate value may also name {sequence}, {index} or {parent} — the
	// looked-up Media's parsed ordinals and the chosen penultimate child row's
	// Key (LookupTemplate) — so one release document yields one track:
	// media[position={sequence}].tracks[position={index}].title. A value the
	// host does not know leaves the path unresolved (omitted, never an error).
	// Paths resolve against the lookup document, and — when no SearchFieldMap
	// is declared — against one search candidate element too.
	FieldMap map[string]string
	// ArtworkMap maps artwork slots to response paths carrying image URLs,
	// with FieldMap's addressing ({sequence}, {index} and {parent} predicate
	// values included). Like FieldMap, it serves search candidates only when
	// no SearchArtworkMap is declared.
	ArtworkMap map[string]string
	// CandidateArtworkSlots declares which of this scraper's mapped artwork
	// slots retain every scraped candidate rather than only the applied
	// winner ("Artwork Slots retain candidates... kept and
	// browsable in a picker"). Each entry must name a slot the scraper maps
	// via ArtworkMap or SearchArtworkMap. Declarative only: the SDK records
	// which slots keep a candidate pool, the core store owns candidate
	// persistence and the picker. A mapped slot absent from this list keeps
	// today's single-winner behavior.
	CandidateArtworkSlots []string
	// FieldTypes optionally declares the type of mapped fields using the
	// FieldTypes vocabulary. Undeclared fields stay text for compatibility.
	FieldTypes map[string]string
	// SearchFieldMap, when non-nil, replaces FieldMap for search candidate
	// elements — for sources whose search-element shape diverges from the
	// lookup document. Nil falls back to FieldMap (same-shape sources keep
	// one map). Requires a SearchTemplate.
	SearchFieldMap map[string]string
	// SearchArtworkMap is SearchFieldMap's artwork twin: non-nil replaces
	// ArtworkMap for search candidates, nil falls back. Same slot
	// vocabulary as ArtworkMap. Requires a SearchTemplate.
	SearchArtworkMap map[string]string
	// Transforms post-processes mapped field values: field name → one of
	// the fixed TransformKinds. One vocabulary for both templates — a
	// transform applies to its core field name wherever the value resolved
	// from (lookup document or search element); there is no search-scoped
	// transform map. A value the transform cannot parse is omitted, like an
	// unresolved path.
	Transforms map[string]string
	// ArtworkBaseURL is prefixed onto site-relative ArtworkMap values
	// (TMDB's "/abc.jpg" poster_path → https://image.tmdb.org/t/p/original
	// + path). Absolute URLs pass through untouched. https required.
	ArtworkBaseURL string
	// ArtworkURLTemplates render non-URL artwork IDs into absolute URLs:
	// slot → HTTPS template containing {value}. The value is the scalar
	// resolved by ArtworkMap or SearchArtworkMap for the same slot.
	ArtworkURLTemplates map[string]string
	// EntityMaps declare lookup-document → Entity hydration (a
	// "field → Entity Kind relation" mapping): applying an identification
	// creates one Entity of the declared Kind per value at Path and links
	// each to the identified Media through the declared Relation. Each map may
	// also populate the Entity's typed fields (FieldMap), its artwork
	// (ArtworkPath), and a same-Kind parent link (ParentNamePath/
	// ParentRelation) for hierarchical kinds. A Container map instead hydrates
	// the existing container Entity holding the Media (EntityMap.Container).
	// JSON documents only (http-json, http-graphql); requires a LookupTemplate.
	EntityMaps []EntityMap
	// ImpliedMediaFields declares the Media field values a successful
	// identification through this scraper implies: declared MediaFields name
	// → value. The choice of scraper carries the information — a bundle that
	// subdivides its Media declares one scraper per subdivision, each
	// implying the conventional "class" field's value. Keys must name a
	// declared text MediaField; values are plugin data, written verbatim.
	ImpliedMediaFields map[string]string
	// MinRequestIntervalMS is the minimum spacing, in milliseconds, between
	// any two engine requests for this scraper — declarative rate-limit
	// etiquette for sources that throttle clients (MusicBrainz: ~1 req/s).
	// Zero means unthrottled. Must not be negative.
	MinRequestIntervalMS int
	// ArchiveBackfill opts an "rss" scraper into archive backfill:
	// identifying every item the feed lists, not only new items since
	// the last poll. Requires ArchiveBackfillGUIDPath. Only valid on "rss"
	// scrapers; false means the engine polls new items only, today's
	// behavior. Declarative only: the SDK records the backfill intent, the
	// core ingest engine owns the actual archive walk.
	ArchiveBackfill bool
	// ArchiveBackfillGUIDPath names the per-item feed-element response path
	// resolving the item's GUID ("guid" for a standard RSS 2.0 item) — the
	// dedupe/refresh key ArchiveBackfill identifies archive items by, rather
	// than file path or the enclosure URL a DAI can rewrite freely.
	// Required when ArchiveBackfill is set; ignored otherwise.
	// Declarative only: the SDK records the guid source, core writes the
	// resolved value as the item's External ID at apply time.
	ArchiveBackfillGUIDPath string
	// DocumentMap declares the remote documents a feed item links for its
	// Media item, keyed by document kind (one of DocumentKinds): which item
	// element carries the link and, for a transcript, which declared text
	// MediaField receives its plain text so the transcript is searchable.
	// The host fetches each linked document inside its egress protections
	// and size limits; the plugin only names elements. "rss" scrapers only.
	DocumentMap map[string]DocumentMapping
	// EntityEnrichment makes the scraper an entity-keyed enricher. After
	// identification, and again on the host's refresh interval, the host
	// looks up each Entity of the declared Kind in the plugin's own
	// libraries by the value of its KeyField, through this scraper's own
	// LookupTemplate, Endpoint, AuthRef, ClientAuth and
	// MinRequestIntervalMS, and fills that Entity's fields and artwork slots
	// from the lookup document. An enrichment scraper never identifies
	// Media, so it declares no SearchTemplate, LookupByIDTemplate, FieldMap,
	// ArtworkMap, EntityMaps or item lookup. With OptionalAuth and no
	// credential set, the host skips it without failing a scan. Nil means an
	// ordinary scraper.
	EntityEnrichment *EntityEnrichmentSpec `json:",omitempty"`
}
```

ScraperSpec is a declarative fetch-and-map definition: URL templates plus mappings from response paths to core fields and artwork slots. No code, no secrets — AuthRef names a config secret, never holds it.

A scraper declares a SearchTemplate (free text → candidate list), a LookupTemplate (one id → one document), or both — identification is scraper search → candidates → lookup. FieldMap/ArtworkMap paths resolve against the lookup document, and against ONE element of the CandidatesPath array during search; sources whose search-element and lookup-document shapes diverge declare SearchFieldMap/SearchArtworkMap so each template gets the map that fits its shape (TVDB's top-level search elements vs its data.-enveloped details, StashDB's element-relative searchScene vs its findScene.-rooted lookup).

## type ScrobbleMatchSpec

```go
type ScrobbleMatchSpec struct {
	ArtistConfirm []string
	AlbumTieBreak []string
}
```

ScrobbleMatchSpec carries the bare, unqualified relation slugs the scrobble matcher uses. ArtistConfirm names the relation(s) that connect a credited Entity to a Track Media for artist confirmation; AlbumTieBreak names the Media-targeted relation(s) whose related Entity title disambiguates several artist-confirmed candidates by album. Only relations that target Media (queryable from a Media) belong here; the names must match the bare relation slugs the store persists.

## type ScrobbleRecord

```go
type ScrobbleRecord struct {
	// Present is true when the parser populated a scrobble for this item, so a
	// zero-timestamp scrobble is still distinguishable from "no scrobble".
	Present bool
	// Artist is the recorded performing artist — the required disambiguator on
	// a title match (two libraries can share a track title across artists).
	Artist string
	// Track is the recorded track title — the metadata match-chain key.
	// Required; an empty Track cannot be matched and is recorded unmatched.
	Track string
	// Album is the recorded album title; an optional tiebreaker when more than
	// one artist-matched candidate survives. Empty when the export omits it.
	Album string
	// PlayedAt is the true historical instant of the latest recorded play —
	// the last-played timestamp the apply advances toward. Zero when the export
	// recorded none (last-played then stays unset; the play still counts).
	PlayedAt time.Time
	// PlayCount is the exact number of plays represented by a present record.
	// Zero preserves the legacy single play. Core rejects negative counts.
	PlayCount int `json:",omitempty"`
}
```

ScrobbleRecord represents one or more metadata-keyed plays recorded without a file path. The handler resolves it to a core Media by metadata (track title, confirmed by artist; album is a tiebreaker) and applies the plays (increment count + advance last-played) to the importing Profile's engagement. It is plain media vocab (artist/ track/album — invariant #1), never a domain term.

## type ScrobbleTargetMapping

```go
type ScrobbleTargetMapping struct {
	Value string
	Hint  scrobble.TargetHint
}
```

ScrobbleTargetMapping maps one exact, plugin-owned Media field value to a bounded target hint. Values are compared as opaque data; no normalization or fallback is implied by this declaration.

## type ScrobbleTargetSpec

```go
type ScrobbleTargetSpec struct {
	Default    scrobble.TargetHint
	MediaField string
	Mappings   []ScrobbleTargetMapping
}
```

ScrobbleTargetSpec selects a bounded scrobble target shape without exposing plugin-owned domain vocabulary to Core. Exactly one mode must be declared: Default alone, or MediaField plus one or more Mappings.

## type SectionSpec

```go
type SectionSpec struct {
	ID   string
	Kind string
	// Title is a display string and therefore an optional locale map:
	// declare L("…") for English-only, a full map to ship
	// translations.
	Title LocaleString
	// Subtitle is an optional secondary display label for the Section header.
	Subtitle LocaleString `json:",omitempty"`
	// CardStyle selects an optional card style from CardStyles().
	CardStyle string `json:",omitempty"`
	// Limit bounds the number of rows rendered in the section window (0 = host default, otherwise 1..100).
	Limit int `json:",omitempty"`
	// HideWhenEmpty requests omitting the Section when its Source yields zero items.
	HideWhenEmpty bool `json:",omitempty"`
	ArtworkSlot   string
	Source        SourceSpec
	// ProgressFilter selects one of GridProgressFilters on a grid Section.
	// Empty and "any" both include all playback progress states.
	ProgressFilter string `json:",omitempty"`
	// ProgressFilterOptions lists the GridProgressFilters the listener can
	// select. When the list is nonempty, ProgressFilter must be empty.
	ProgressFilterOptions []string `json:",omitempty"`
	// DefaultProgressFilter must be one of ProgressFilterOptions when the
	// list is nonempty and must be empty otherwise.
	DefaultProgressFilter string `json:",omitempty"`
	// SortKey selects one of GridSortKeys on a grid Section.
	// "person-relation" uses the name of a related person with SortCreditRole.
	// "ordered-container-position" uses the resolved child position in a
	// container whose kind declares OrderedChildren.
	// Empty preserves the Source's default order.
	SortKey string `json:",omitempty"`
	// SortCreditRole names a Bundle.CreditRoles ID. Required for a
	// "person-relation" sort and empty for every other sort key.
	SortCreditRole string `json:",omitempty"`
	// SortKeyOptions lists the sorts the listener can select. When the list
	// is nonempty, SortKey and SortCreditRole must be empty.
	SortKeyOptions []SortKeySpec `json:",omitempty"`
	// DefaultSortKey must match one of SortKeyOptions by key and credit role
	// when the list is nonempty and must be nil otherwise.
	DefaultSortKey *SortKeySpec `json:",omitempty"`
	// FilterOptions declares a "filter-bar" Section's selectable filter
	// affordances: each option, when selected, narrows the adjacent
	// Section's Source by equality on one declared text Media field —
	// the same FieldFilters mechanism, chosen at view time instead of
	// declaration time. Valid only on filter-bar Sections; the values are
	// plugin data, never core vocabulary.
	FilterOptions []FilterOption
	// PlaybackAffordances declares which playbackInfo-derived controls a
	// playback-affordances Section renders.
	PlaybackAffordances []string
}
```

SectionSpec is one Section: a fixed-kind client primitive parameterized by title, artwork slot, and Source.

## type SetupCredential

```go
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
```

SetupCredential declares a LibrarySetupField of type secret, with Secret set, as an API credential. ValidateBundle refuses an invalid declaration with a \*SetupCredentialError.

For a server-scoped field, Required means the Library cannot be created while the store holds no value for Ref; an optional one is skipped and Degraded tells the owner what that costs.

### func (SetupCredential) EffectiveScope

```go
func (c SetupCredential) EffectiveScope() CredentialScope
```

EffectiveScope returns Scope, with empty read as CredentialScopeLibrary.

## type SetupCredentialError

```go
type SetupCredentialError struct {
	// Code is one of the SetupCredentialRefusal codes.
	Code   string
	Reason string
}
```

SetupCredentialError is ValidateBundle's refusal of one LibrarySetupField.Credential declaration; errors.As finds it in the returned error.

### func (*SetupCredentialError) Error

```go
func (e *SetupCredentialError) Error() string
```

## type SignatureSpec

```go
type SignatureSpec struct {
	// Archetype names the fixed signing recipe from SignatureArchetypes
	// ("podcast-index-sha1"). Must match the owning AuthStyle's <name> suffix.
	Archetype string
	// HeaderName is the request header the computed signature is sent on
	// ("Authorization" for Podcast Index). Must be non-empty.
	HeaderName string
}
```

SignatureSpec declares the "signature:\<name>" AuthStyle's per-request signature as pure data: which archetype computes the signature, and which header carries the computed value. The signing inputs themselves (the AuthRef key/secret, the current timestamp, the request path) are archetype- compiled — core reads only Archetype and HeaderName; it never evaluates plugin-supplied signing logic (there is none to evaluate).

## type SmartCollection

```go
type SmartCollection struct {
	// Present is true when the parser populated a smart collection for this item,
	// so an empty-name collection is still distinguishable from "no collection".
	Present bool
	// Identity is the source's opaque stable identity for this collection. It is
	// required whenever Present and remains stable across renames and replays.
	// Core treats it only as an identity component; it is never display text.
	Identity string
	// Name is the source's title for the collection — display text only, never a
	// match key or a domain term. Required whenever Present.
	Name string
	// CurrentMembersPresent is true when the source explicitly supplied the
	// current-member snapshot. It distinguishes an intentionally empty snapshot
	// from an older/count-only producer that cannot safely claim fidelity.
	CurrentMembersPresent bool
	// CurrentMembers carries the current members in source order. Each entry is
	// the existing generic match input shape; handlers inspect only its identity
	// fields (ExternalIDs, Path, and Scrobble metadata fallback), never its
	// behavioral-state fields.
	CurrentMembers []ForeignItem
	// MemberCount is the number of current members captured in the static
	// snapshot at import time. A handler verifies it equals len(CurrentMembers)
	// before reporting the collection as imported.
	MemberCount int
}
```

SmartCollection is one imported smart collection/playlist: a rule-driven container the source auto-maintained. Beamfall imports it as a STATIC snapshot of its current members ("a smart collection imports its current members, statically") because the seam carries no rule/predicate representation, so the imported collection will not auto-update. The handler counts it toward the report's distinct smart-collection→static warning line so the operator sees the silent behavioral downgrade explicitly. It is generic by shape: an opaque stable identity, display name, and ordered member identities, never a source-system or domain term.

## type SortKeySpec

```go
type SortKeySpec struct {
	// SortKey must be one of GridSortKeys.
	SortKey string
	// SortCreditRole must name a declared Bundle.CreditRoles ID for
	// "person-relation" and be empty for every other sort key.
	SortCreditRole string `json:",omitempty"`
}
```

SortKeySpec is a selectable grid sort. The key and role together identify the choice.

## type Source

```go
type Source interface {
	// Categories returns the data categories the items carry, from the fixed
	// vocabulary. The handler applies a category's state only when it appears
	// here.
	Categories() []string
	// Items yields every foreign item the source holds for the run.
	//
	// Deprecated: implement StreamingSource.Stream. Items is retained only for
	// source compatibility with pre-streaming consumers.
	Items(ctx context.Context) ([]ForeignItem, error)
}
```

Source is the legacy per-run parser seam. Categories reports which data categories this source carries for the run.

Deprecated: implement StreamingSource in addition to Source during the 0.x compatibility window. Items remains temporarily required by existing consumers, but it necessarily materializes the complete import and is not suitable for large sources. New consumers should call StreamSource, which prefers StreamingSource and falls back to this interface.

## type SourceSpec

```go
type SourceSpec struct {
	Kind string
	// EntityKind names the declared Entity Kind an "entity-items" Source
	// lists (the browse-grid case); empty for every other Source kind.
	EntityKind string
	// CreditRole narrows an "entity-items" Source for a declared person
	// archetype to people with a credit matching an ID in Bundle.CreditRoles.
	// Empty leaves the source unfiltered by role.
	CreditRole string `json:",omitempty"`
	// FieldFilters narrows a catalog feed by declared Bundle.MediaFields.
	// Equality values use the field's native shape: string for text/url,
	// JSON number for number, RFC3339/date string or time.Time for date,
	// and bool for flag. Range values are map[string]any objects with
	// "gte" and/or "lte" bounds, valid only for number and date fields.
	// Only the catalog feeds in FilterableSourceKinds accept filters; the
	// engagement feeds are per-Profile event projections and the entity
	// feeds are scoped by their entity, not by Media fields.
	FieldFilters map[string]any
	// EntityFilter narrows a catalog feed to the Media related to one named
	// entity of a declared Entity Kind ("the items linked to the kind-K
	// entity named N in this Library") — the declarative per-category shelf.
	// Like FieldFilters it rides only the FilterableSourceKinds and travels
	// the manifest wire for clients to echo back on sourceItems. Nil means
	// unfiltered.
	EntityFilter *EntityFilter
	// Seed parameterizes the "random" Source kind: the same seed yields the
	// same shuffle order, so a declared seed pins a stable rail and a
	// client-rotated seed (echoed back on sourceItems) reshuffles on demand.
	// Empty is a valid seed (the empty-string permutation). A non-empty Seed
	// is REJECTED by bundle validation on every other kind — like
	// FieldFilters and EntityFilter, it is an error there, not ignored.
	Seed string
	// Value selects the closed vocabulary entry for a valued Source
	// (ValuedSourceKinds): a predicate band or directory query shape. Required
	// and validated on those kinds. On OptionalValueSourceKinds it is optional
	// and validated when set (the "next-up" media class). Rejected on every
	// other kind, like Seed.
	Value string
}
```

SourceSpec is the canonical declarative Source reference.

## type StagedFile

```go
type StagedFile struct {
	Name       string `json:"name"`
	Capability string `json:"capability"`
	Filename   string `json:"filename"`
	MediaType  string `json:"mediaType"`
	SizeBytes  int64  `json:"sizeBytes"`
	SHA256     string `json:"sha256"`
}
```

StagedFile is the authenticated metadata Core supplies for one staged input. Capability is opaque and expiring. Filename is display metadata only and is never a host path.

### func (StagedFile) GoString

```go
func (StagedFile) GoString() string
```

GoString redacts the staged read capability under %#v.

### func (StagedFile) LogValue

```go
func (StagedFile) LogValue() slog.Value
```

LogValue redacts the staged read capability under slog.

### func (StagedFile) String

```go
func (StagedFile) String() string
```

String redacts the staged read capability under fmt.

### func (StagedFile) Validate

```go
func (f StagedFile) Validate() error
```

Validate checks staged-file metadata without interpreting or echoing its capability.

## type StagedInputSpec

```go
type StagedInputSpec struct {
	Name       string
	Required   bool
	MaxBytes   int64
	MediaTypes []string
}
```

StagedInputSpec declares one file input Core may stage for a producer.

## type StreamingSource

```go
type StreamingSource interface {
	Categories() []string
	Stream(
		ctx context.Context,
		checkpoint string,
		emit func(context.Context, []ForeignItem, string) error,
	) error
}
```

StreamingSource is the bounded, cancellable Migration Wizard importer seam. During the Source compatibility window an importer implements both interfaces; consumers discover this interface with a type assertion.

checkpoint is an opaque exclusive continuation token returned by a previous successful emit callback. The empty checkpoint starts at the first item. Every non-empty page carries a non-empty next checkpoint and contains at most MaxImportPageItems items. For unchanged input, a source must produce the same ordered items and checkpoints from the same starting checkpoint.

emit is synchronous. It must atomically apply the page and persist its next checkpoint before returning nil. If emit returns an error, Stream must stop and return that error without emitting another page; the caller resumes from the last checkpoint whose callback returned nil. Implementations must check ctx before reading or emitting more work and return its cancellation error promptly.

## type Subscription

```go
type Subscription struct {
	// Present is true when the parser populated a subscription for this item,
	// so an empty title/root is still distinguishable from "no subscription".
	Present bool
	FeedURL string
	Root    string
	Title   string
}
```

Subscription is one imported feed subscription: a feed URL, optional title, and optional target root. The run payload supplies the target Library; Root here overrides the payload root only when the parser has a per-feed download root.

## type SurfacePresentation

```go
type SurfacePresentation struct {
	Density     string `json:"density,omitempty"`
	CardStyle   string `json:"cardStyle,omitempty"`
	Emphasis    string `json:"emphasis,omitempty"`
	ArtworkSlot string `json:"artworkSlot,omitempty"`
	IconToken   string `json:"iconToken,omitempty"`
}
```

SurfacePresentation selects closed host presentation tokens for a surface.

## type SurfaceSlotBinding

```go
type SurfaceSlotBinding struct {
	Slot        string       `json:"slot"`
	Kind        string       `json:"kind"`
	Title       LocaleString `json:"title,omitempty"`
	Copy        LocaleString `json:"copy,omitempty"`
	Source      *SourceSpec  `json:"source,omitempty"`
	ActionIDs   []string     `json:"actionIDs,omitempty"`
	ConfigGroup string       `json:"configGroup,omitempty"`
	Limit       int          `json:"limit,omitempty"`
}
```

SurfaceSlotBinding binds typed plugin data to one named template slot.

## type SurfaceSlotSchema

```go
type SurfaceSlotSchema struct {
	Slot         string
	AllowedKinds []string
	Min          int
	Max          int
}
```

SurfaceSlotSchema describes one named slot exposed by a built-in template version.

## type SurfaceSpec

```go
type SurfaceSpec struct {
	ID                 string               `json:"id"`
	Placement          string               `json:"placement"`
	TemplateID         string               `json:"templateID"`
	TemplateVersionMin string               `json:"templateVersionMin"`
	TemplateVersionMax string               `json:"templateVersionMax"`
	EntityKind         string               `json:"entityKind,omitempty"`
	Order              int                  `json:"order,omitempty"`
	Title              LocaleString         `json:"title,omitempty"`
	Slots              []SurfaceSlotBinding `json:"slots"`
	Presentation       *SurfacePresentation `json:"presentation,omitempty"`
}
```

SurfaceSpec declares one host-rendered template surface inside a closed placement and fixed major.minor template range.

## type SurfaceTemplateDef

```go
type SurfaceTemplateDef struct {
	ID                string
	Versions          []string
	AllowedPlacements []string
	Slots             []SurfaceSlotSchema
}
```

SurfaceTemplateDef describes a Beamfall-owned declarative surface template and its allowed placements, supported major.minor versions, and named slots.

### func SurfaceTemplateDefinitions

```go
func SurfaceTemplateDefinitions() []SurfaceTemplateDef
```

SurfaceTemplateDefinitions returns copies of the Beamfall-owned built-in surface template definitions.

## type TagFieldMappingSpec

```go
type TagFieldMappingSpec struct {
	Source     string            `json:"source"`
	FormatKeys map[string]string `json:"formatKeys"`
	MultiValue string            `json:"multiValue,omitempty"`
	Writable   bool              `json:"writable,omitempty"`
}
```

TagFieldMappingSpec maps one template token source onto per-format tag keys.

## type TagWritebackSpec

```go
type TagWritebackSpec struct {
	Formats          []string              `json:"formats"`
	FieldMappings    []TagFieldMappingSpec `json:"fieldMappings,omitempty"`
	EmbedArtworkSlot string                `json:"embedArtworkSlot,omitempty"`
	SidecarWASMHook  bool                  `json:"sidecarWASMHook,omitempty"`
}
```

TagWritebackSpec declares embedded and sidecar tag-writeback capabilities.

## type TypedMediaFieldParser

```go
type TypedMediaFieldParser interface {
	ParseTypedMediaFields(path string, probe ParseProbe) []ParsedField
}
```

TypedMediaFieldParser is the typed extension of MediaFieldParser for hooks that need date fields from local metadata without turning them into text. Each returned ParsedField sets exactly one of Text or Date (see ParsedField).

## type WatchState

```go
type WatchState struct {
	// Present is true when the parser populated watch-state for this item; a
	// zero-position-but-watched record is meaningful, so a flag distinguishes
	// "no data" from "watched at position 0".
	Present bool
	// PositionSeconds is the resume offset; 0 for a completed or never-resumed
	// item.
	PositionSeconds int
	// DurationSeconds is the item's total runtime when the source knew it; 0
	// when unknown (the engagement threshold then can't fire on duration, so
	// Watched must carry completion).
	DurationSeconds int
	// Watched is the source's completion flag.
	Watched bool
	// OccurredAt is the true historical instant the source last played the
	// item; zero when the source recorded none (the handler then leaves the
	// historical timestamp unset, and the event time is the import instant).
	OccurredAt time.Time
}
```

WatchState is a foreign item's playback history: the resume position, the completion flag, and the true historical instant the source last recorded play. The handler writes it through the import-provenance engagement path so it keeps its real timestamp without masquerading as a fresh play.

