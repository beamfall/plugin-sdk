# package wasmguest

`import "github.com/beamfall/plugin-sdk/wasmguest"`

Package wasmguest preserves the original Go guest API. Run, Dispatch and the host helpers translate between these Go values and Core's ABI v1. For direct JSON encoding or full access to wire fields use wasmguest/abiv1.

## Constants

```go
const (
	// ABIVersion is the ABI v1 envelope version exchanged over WASI stdin/stdout.
	ABIVersion = 1

	// Operation names dispatched inside ABIRequest.Operation.
	OpParseFilename        = "parse_filename"
	OpParseFilenameBatch   = "parse_filename_batch"
	OpScoreCandidate       = "score_candidate"
	OpScoreCandidateBatch  = "score_candidate_batch"
	OpRunAction            = "run_action"
	OpFormatWebhook        = "format_webhook"
	OpSurfaceQuery         = "surface_query"
	OpSurfaceAction        = "surface_action"
	OpHandleExtension      = "handle_extension"
	OpSubtitleSearch       = "subtitle_search"
	OpSubtitleDownload     = "subtitle_download"
	OpRunScheduledTask     = "run_scheduled_task"
	OpOnEvent              = "on_event"
	OpMetadataSearch       = "metadata_search"
	OpMetadataFetch        = "metadata_fetch"
	OpWriteSidecar         = "write_sidecar"
	OpValidateLibrarySetup = "validate_library_setup"
	OpApplyLibrarySetup    = "apply_library_setup"
	OpLiveLineup           = "live_lineup"
	OpLiveSchedule         = "live_schedule"
	OpLiveResolve          = "live_resolve"
	OpScrobbleSubmit       = "scrobble_submit"
	OpImportItems          = "import_items"

	// Host RPC method names dispatched through beamfall_host.host_call.
	MethodLog                       = "log"
	MethodHTTPRequest               = "http.request"
	MethodStateGet                  = "state.get"
	MethodStatePut                  = "state.put"
	MethodStateDelete               = "state.delete"
	MethodStateList                 = "state.list"
	MethodLookupExternalIDs         = "catalog.lookup_external_ids"
	MethodExtensionList             = "extension.list"
	MethodExtensionInvoke           = "extension.invoke"
	MethodCatalogSearch             = "catalog.search"
	MethodCatalogGetMedia           = "catalog.get_media"
	MethodCatalogWriteMetadata      = "catalog.write_metadata"
	MethodCatalogCreateCollection   = "catalog.create_collection"
	MethodCatalogAddCollectionMedia = "catalog.add_collection_media"
	MethodCatalogSetArtwork         = "catalog.set_artwork"
	MethodCatalogWriteMarkers       = "catalog.write_markers"
	MethodPlaybackReadState         = "playback.read_state"
	MethodPlaybackSetWatched        = "playback.set_watched"

	// Closed UI tone values for Viewer surfaces.
	ActionToneDefault = "default"
	ActionTonePrimary = "primary"
	ActionToneDanger  = "danger"

	BadgeToneNeutral = "neutral"
	BadgeToneAccent  = "accent"
	BadgeToneSuccess = "success"
	BadgeToneWarning = "warning"
	BadgeToneDanger  = "danger"

	// Closed HintSource values for ParsedMedia.HintSource.
	ParseHintSourceNone     = ""
	ParseHintSourceFilename = "filename"
	ParseHintSourceNFO      = "nfo"
	ParseHintSourceSidecar  = "sidecar"

	// Closed DirectoryMediaFileCount values for ParseContext.DirectoryMediaFileCount.
	DirectoryMediaFileCountUnknown  = ""
	DirectoryMediaFileCountSingle   = "single"
	DirectoryMediaFileCountMultiple = "multiple"

	// Closed externally writable skip-segment kinds for MarkerWrite.SegmentKind.
	SegmentKindIntro   = "intro"
	SegmentKindRecap   = "recap"
	SegmentKindCredits = "credits"
)
```

## Variables

```go
var ErrHostUnavailable = errors.New("wasmguest: beamfall_host is unavailable outside wasip1/wasm")
```

ErrHostUnavailable reports that a beamfall\_host call was attempted outside the wasip1/wasm guest runtime without an installed SetTestHostCall stub.

## func CatalogAddCollectionMedia

```go
func CatalogAddCollectionMedia(collectionID string, mediaIDs []string) error
```

CatalogAddCollectionMedia appends visible Media items to an existing collection in the same Library ("catalog.add\_collection\_media", requires write-collections).

## func CatalogCreateCollection

```go
func CatalogCreateCollection(libraryID, name, description string) (string, error)
```

CatalogCreateCollection creates a collection in a visible Library and returns its assigned collectionID ("catalog.create\_collection", requires write-collections).

## func CatalogSetArtwork

```go
func CatalogSetArtwork(mediaID, slot string, image []byte) error
```

CatalogSetArtwork imports artwork bytes into a named slot on a visible Media item ("catalog.set\_artwork", requires write-artwork). Locked artwork slots are never replaced by Core.

## func CatalogWriteMarkers

```go
func CatalogWriteMarkers(mediaID, method string, markers []MarkerWrite) error
```

CatalogWriteMarkers persists plugin-detected timeline point or range markers on a visible Media item ("catalog.write\_markers", requires write-markers). Manual user markers always win in Core and are never overwritten.

## func CatalogWriteMetadata

```go
func CatalogWriteMetadata(mediaID string, fields []MetadataFieldWrite) error
```

CatalogWriteMetadata applies undoable typed metadata field edits on one visible Media item ("catalog.write\_metadata", requires write-metadata). Core enforces Reveal scope and never overwrites user-locked fields.

## func Dispatch

```go
func Dispatch(raw []byte, h Handler) []byte
```

Dispatch adapts legacy callbacks to ABI v1.

## func InvokeExtension

```go
func InvokeExtension(childPluginID, extensionPointID, iface string, input json.RawMessage) (json.RawMessage, error)
```

InvokeExtension brokers a Core-mediated call into an active bound child extension provider via "extension.invoke".

## func Log

```go
func Log(level, message string, fields map[string]any) error
```

Log emits a structured log event through the beamfall\_host "log" RPC.

## func LookupExternalIDs

```go
func LookupExternalIDs(profileID string, queries []ExternalIDQuery) (map[string]string, error)
```

LookupExternalIDs resolves external catalog identifiers against Core Libraries visible under the plugin's grant and the acting profile's Reveal scope ("catalog.lookup\_external\_ids").

## func PlaybackSetWatched

```go
func PlaybackSetWatched(profileID, mediaID string, watched bool) error
```

PlaybackSetWatched marks one visible Media item watched or unwatched for one approved Profile ("playback.set\_watched", requires write-watch-state).

## func Run

```go
func Run(h Handler)
```

Run reads one ABIRequest JSON envelope from os.Stdin, dispatches it to h, and writes the resulting ABIResponse JSON envelope to os.Stdout.

## func SetTestHostCall

```go
func SetTestHostCall(fn func([]byte) ([]byte, error)) (restore func())
```

SetTestHostCall installs a thread-safe host\_call handler for native unit tests (\`go test\`) and returns an idempotent restore function that reverts to the previous handler.

## func StateDelete

```go
func StateDelete(key string) error
```

StateDelete removes a plugin-scoped KV entry by key ("state.delete").

## func StatePut

```go
func StatePut(key string, value json.RawMessage) error
```

StatePut creates or replaces a plugin-scoped JSON KV entry ("state.put").

## func WireDispatch

```go
func WireDispatch(raw []byte, h WireHandler) []byte
```

WireDispatch decodes one raw ABIRequest JSON payload, invokes the matching callback on h, and returns the encoded ABIResponse JSON payload.

## func WireRun

```go
func WireRun(h WireHandler)
```

WireRun reads one ABIRequest JSON envelope from os.Stdin, dispatches it to h, and writes the resulting ABIResponse JSON envelope to os.Stdout.

## type ABIRequest

```go
type ABIRequest struct {
	ABIVersion int               `json:"abiVersion"`
	Operation  string            `json:"operation"`
	Config     map[string]string `json:"config,omitempty"`
	Payload    json.RawMessage   `json:"payload"`
}
```

ABIRequest is written as a single JSON payload to the WASI module's stdin.

## type ABIResponse

```go
type ABIResponse struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}
```

ABIResponse is written as a single JSON payload to the WASI module's stdout.

## type ApplyLibrarySetupRequest

```go
type ApplyLibrarySetupRequest struct {
	LibraryID string            `json:"libraryID"`
	TypeID    string            `json:"typeID"`
	Input     LibrarySetupInput `json:"input"`
}
```

ApplyLibrarySetupRequest encodes inputs for OpApplyLibrarySetup.

## type ApplyLibrarySetupResponse

```go
type ApplyLibrarySetupResponse struct {
	Refused []LibrarySetupRefusal `json:"refused,omitempty"`
}
```

ApplyLibrarySetupResponse encodes outputs for OpApplyLibrarySetup.

## type CallerContext

```go
type CallerContext struct {
	ProfileID   string `json:"profileID"`
	ProfileName string `json:"profileName,omitempty"`
	IsOwner     bool   `json:"isOwner"`
	IsAdmin     bool   `json:"isAdmin"`
	Locale      string `json:"locale,omitempty"`
}
```

CallerContext carries server-verified acting Profile and privilege facts stamped by Core before dispatching Viewer surface requests.

## type Candidate

```go
type Candidate struct {
	ID              string
	Title           string
	Summary         string
	Year            int
	Artwork         map[string]string
	Sequence        int
	Index           int
	SequencePresent bool
	IndexPresent    bool
	Popularity      float64
}
```

Candidate mirrors sdk.Candidate over the ABI v1 wire format.

## type CatalogAddCollectionMediaRequest

```go
type CatalogAddCollectionMediaRequest struct {
	CollectionID string   `json:"collectionID"`
	MediaIDs     []string `json:"mediaIDs"`
}
```

CatalogAddCollectionMediaRequest encodes inputs for "catalog.add\_collection\_media".

## type CatalogCollection

```go
type CatalogCollection struct {
	ID        string `json:"id"`
	LibraryID string `json:"libraryID"`
	Name      string `json:"name"`
	ItemCount int    `json:"itemCount,omitempty"`
}
```

CatalogCollection represents a created or updated Collection returned by "catalog.create\_collection" and "catalog.add\_collection\_media".

## type CatalogCreateCollectionRequest

```go
type CatalogCreateCollectionRequest struct {
	LibraryID   string `json:"libraryID"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}
```

CatalogCreateCollectionRequest encodes inputs for "catalog.create\_collection".

## type CatalogCreateCollectionResponse

```go
type CatalogCreateCollectionResponse struct {
	CollectionID string `json:"collectionID"`
	ID           string `json:"id,omitempty"`
}
```

CatalogCreateCollectionResponse encodes outputs from "catalog.create\_collection".

## type CatalogGetMediaRequest

```go
type CatalogGetMediaRequest struct {
	MediaID   string `json:"mediaID"`
	ProfileID string `json:"profileID,omitempty"`
}
```

CatalogGetMediaRequest encodes inputs for "catalog.get\_media".

## type CatalogMediaDetail

```go
type CatalogMediaDetail struct {
	MediaID         string            `json:"mediaID"`
	LibraryID       string            `json:"libraryID,omitempty"`
	Title           string            `json:"title"`
	Year            int               `json:"year,omitempty"`
	Summary         string            `json:"summary,omitempty"`
	MediaClass      string            `json:"mediaClass,omitempty"`
	DurationSeconds int               `json:"durationSeconds,omitempty"`
	Sequence        string            `json:"sequence,omitempty"`
	Index           int               `json:"index,omitempty"`
	ExternalIDs     map[string]string `json:"externalIDs,omitempty"`
	Fields          map[string]any    `json:"fields,omitempty"`
	Tags            []string          `json:"tags,omitempty"`
}
```

CatalogMediaDetail represents Reveal-filtered metadata for one Media item returned by "catalog.get\_media".

### func CatalogGetMedia

```go
func CatalogGetMedia(mediaID, profileID string) (*CatalogMediaDetail, error)
```

CatalogGetMedia returns a visible media item or nil if not found.

## type CatalogMediaSummary

```go
type CatalogMediaSummary struct {
	MediaID         string            `json:"mediaID"`
	LibraryID       string            `json:"libraryID,omitempty"`
	Title           string            `json:"title"`
	Year            int               `json:"year,omitempty"`
	MediaClass      string            `json:"mediaClass,omitempty"`
	DurationSeconds int               `json:"durationSeconds,omitempty"`
	Sequence        string            `json:"sequence,omitempty"`
	Index           int               `json:"index,omitempty"`
	ExternalIDs     map[string]string `json:"externalIDs,omitempty"`
}
```

CatalogMediaSummary represents one Reveal-filtered catalog item returned by "catalog.search".

### func CatalogSearch

```go
func CatalogSearch(query, libraryID, profileID string, limit int) ([]CatalogMediaSummary, error)
```

CatalogSearch returns Reveal-filtered catalog matches.

## type CatalogMetadataField

```go
type CatalogMetadataField = MetadataFieldWrite
```

CatalogMetadataField is an alias for MetadataFieldWrite matching Core's wasmrt.CatalogMetadataField wire representation.

## type CatalogSearchRequest

```go
type CatalogSearchRequest struct {
	Query     string `json:"query,omitempty"`
	LibraryID string `json:"libraryID,omitempty"`
	ProfileID string `json:"profileID,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}
```

CatalogSearchRequest encodes inputs for "catalog.search".

## type CatalogSetArtworkRequest

```go
type CatalogSetArtworkRequest struct {
	MediaID string `json:"mediaID"`
	Slot    string `json:"slot"`
	Image   []byte `json:"image"`
}
```

CatalogSetArtworkRequest encodes inputs for "catalog.set\_artwork". Image carries raw artwork bytes (base64-encoded in JSON). Locked artwork slots are never overwritten by Core.

## type CatalogWriteMarkersRequest

```go
type CatalogWriteMarkersRequest struct {
	MediaID string        `json:"mediaID"`
	Method  string        `json:"method"`
	Markers []MarkerWrite `json:"markers"`
}
```

CatalogWriteMarkersRequest encodes inputs for "catalog.write\_markers".

## type CatalogWriteMetadataRequest

```go
type CatalogWriteMetadataRequest struct {
	MediaID string               `json:"mediaID"`
	Fields  []MetadataFieldWrite `json:"fields"`
}
```

CatalogWriteMetadataRequest encodes inputs for "catalog.write\_metadata".

## type EventRequest

```go
type EventRequest struct {
	EventKind       string            `json:"eventKind"`
	MediaID         string            `json:"mediaID,omitempty"`
	LibraryID       string            `json:"libraryID,omitempty"`
	ProfileID       string            `json:"profileID,omitempty"`
	Title           string            `json:"title,omitempty"`
	Year            int               `json:"year,omitempty"`
	PositionSeconds int               `json:"positionSeconds,omitempty"`
	DurationSeconds int               `json:"durationSeconds,omitempty"`
	Watched         bool              `json:"watched,omitempty"`
	ExternalIDs     map[string]string `json:"externalIDs,omitempty"`
	OccurredAt      time.Time         `json:"occurredAt,omitempty"`
}
```

EventRequest encodes inputs for OpOnEvent (server lifecycle and playback events such as media.added, playback.started, playback.progress, playback.stopped, and media.watched).

## type EventResponse

```go
type EventResponse struct {
	Handled bool   `json:"handled"`
	Summary string `json:"summary,omitempty"`
}
```

EventResponse encodes outputs for OpOnEvent.

## type ExtensionDescriptor

```go
type ExtensionDescriptor struct {
	PluginID         string `json:"pluginID"`
	ExtensionPointID string `json:"extensionPointID"`
	Interface        string `json:"interface"`
	InterfaceVersion string `json:"interfaceVersion"`
	Title            string `json:"title,omitempty"`
}
```

ExtensionDescriptor describes one active child extension binding exposed to a parent plugin.

### func ListExtensions

```go
func ListExtensions(extensionPointID string) ([]ExtensionDescriptor, error)
```

ListExtensions lists the calling parent's bindings at the requested point, or all its bindings for an empty point.

## type ExtensionInvokeRequest

```go
type ExtensionInvokeRequest struct {
	ChildPluginID    string          `json:"childPluginID"`
	ExtensionPointID string          `json:"extensionPointID"`
	Operation        string          `json:"operation,omitempty"`
	Payload          json.RawMessage `json:"payload,omitempty"`
}
```

ExtensionInvokeRequest encodes inputs for "extension.invoke".

## type ExtensionInvokeResponse

```go
type ExtensionInvokeResponse struct {
	OK           bool            `json:"ok"`
	Error        string          `json:"error,omitempty"`
	Output       json.RawMessage `json:"output,omitempty"`
	DurationMS   int64           `json:"durationMS,omitempty"`
	CapabilityOK bool            `json:"capabilityOK,omitempty"`
}
```

ExtensionInvokeResponse encodes outputs from "extension.invoke".

## type ExtensionListRequest

```go
type ExtensionListRequest struct {
	ExtensionPointID string `json:"extensionPointID,omitempty"`
}
```

ExtensionListRequest encodes inputs for "extension.list".

## type ExtensionListResult

```go
type ExtensionListResult struct {
	Extensions []ExtensionDescriptor `json:"extensions"`
}
```

ExtensionListResult encodes outputs from "extension.list".

## type ExternalIDLookupRequest

```go
type ExternalIDLookupRequest struct {
	ProfileID string            `json:"profileID,omitempty"`
	IDs       []ExternalIDQuery `json:"ids"`
}
```

ExternalIDLookupRequest encodes inputs for "catalog.lookup\_external\_ids".

## type ExternalIDLookupResponse

```go
type ExternalIDLookupResponse struct {
	Matches map[string]string `json:"matches"`
}
```

ExternalIDLookupResponse encodes outputs from "catalog.lookup\_external\_ids".

## type ExternalIDQuery

```go
type ExternalIDQuery struct {
	Scheme string `json:"scheme"`
	Value  string `json:"value"`
}
```

ExternalIDQuery identifies a catalog item by scheme and provider ID value for Reveal-filtered "catalog.lookup\_external\_ids" lookups.

## type FilterOption

```go
type FilterOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count *int   `json:"count,omitempty"`
}
```

FilterOption defines one selectable filter pill returned on a Viewer surface.

## type FormatWebhookRequest

```go
type FormatWebhookRequest struct {
	Event   string         `json:"event"`
	Title   string         `json:"title,omitempty"`
	Summary string         `json:"summary,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
}
```

FormatWebhookRequest encodes inputs for OpFormatWebhook.

## type FormatWebhookResponse

```go
type FormatWebhookResponse struct {
	ContentType string            `json:"contentType,omitempty"`
	Body        string            `json:"body"`
	Headers     map[string]string `json:"headers,omitempty"`
}
```

FormatWebhookResponse encodes outputs for OpFormatWebhook. Delivery URL and HTTP method remain owned by the Core host.

## type HTTPRequest

```go
type HTTPRequest struct {
	Method        string              `json:"method"`
	URL           string              `json:"url"`
	Headers       map[string][]string `json:"headers,omitempty"`
	SecretHeaders map[string]string   `json:"secretHeaders,omitempty"`
	SecretQuery   map[string]string   `json:"secretQuery,omitempty"`
	Body          []byte              `json:"body,omitempty"`
}
```

HTTPRequest describes an outbound HTTP request executed by Core's outbound proxy on behalf of the addon. SecretHeaders maps header names to Core secret key names (for example, {"X-Api-Key": "api-key"}), and SecretQuery maps query parameter names to Core secret key names so secret values never cross into WASM linear memory.

## type HTTPResponse

```go
type HTTPResponse struct {
	StatusCode int                 `json:"statusCode"`
	Header     map[string][]string `json:"header,omitempty"`
	Body       []byte              `json:"body,omitempty"`
}
```

HTTPResponse holds the bounded HTTP response returned by Core's proxy.

### func HTTPRequestCall

```go
func HTTPRequestCall(req HTTPRequest) (HTTPResponse, error)
```

HTTPRequestCall sends text as UTF-8 and binary bodies as base64. ABI v1 permits one value per header; repeated values return an error.

## type HandleExtensionRequest

```go
type HandleExtensionRequest struct {
	ParentPluginID   string          `json:"parentPluginID,omitempty"`
	ExtensionPointID string          `json:"extensionPointID"`
	Operation        string          `json:"operation,omitempty"`
	Payload          json.RawMessage `json:"payload,omitempty"`
}
```

HandleExtensionRequest encodes inputs for a child extension provider's OpHandleExtension invocation.

## type HandleExtensionResponse

```go
type HandleExtensionResponse struct {
	Payload json.RawMessage `json:"payload,omitempty"`
}
```

HandleExtensionResponse encodes outputs for OpHandleExtension.

## type Handler

```go
type Handler struct {
	ParseFilename        func(cfg map[string]string, req ParseFilenameRequest) (ParseFilenameResponse, error)
	ParseFilenameBatch   func(cfg map[string]string, req ParseFilenameBatchRequest) (ParseFilenameBatchResponse, error)
	ScoreCandidate       func(cfg map[string]string, req ScoreCandidateRequest) (ScoreCandidateResponse, error)
	ScoreCandidateBatch  func(cfg map[string]string, req ScoreCandidateBatchRequest) (ScoreCandidateBatchResponse, error)
	RunAction            func(cfg map[string]string, req RunActionRequest) (RunActionResponse, error)
	FormatWebhook        func(cfg map[string]string, req FormatWebhookRequest) (FormatWebhookResponse, error)
	QuerySurface         func(cfg map[string]string, req SurfaceQueryRequest) (SurfaceQueryResponse, error)
	InvokeSurfaceAction  func(cfg map[string]string, req SurfaceActionRequest) (SurfaceActionResponse, error)
	HandleExtension      func(cfg map[string]string, req HandleExtensionRequest) (HandleExtensionResponse, error)
	SubtitleSearch       func(cfg map[string]string, req SubtitleSearchRequest) (SubtitleSearchResponse, error)
	SubtitleDownload     func(cfg map[string]string, req SubtitleDownloadRequest) (SubtitleDownloadResponse, error)
	RunScheduledTask     func(cfg map[string]string, req ScheduledTaskRequest) (ScheduledTaskResponse, error)
	OnEvent              func(cfg map[string]string, req EventRequest) (EventResponse, error)
	MetadataSearch       func(cfg map[string]string, req MetadataSearchRequest) (MetadataSearchResponse, error)
	MetadataFetch        func(cfg map[string]string, req MetadataFetchRequest) (MetadataFetchResponse, error)
	WriteSidecar         func(cfg map[string]string, req WriteSidecarRequest) (WriteSidecarResponse, error)
	ValidateLibrarySetup func(cfg map[string]string, req ValidateLibrarySetupRequest) (ValidateLibrarySetupResponse, error)
	ApplyLibrarySetup    func(cfg map[string]string, req ApplyLibrarySetupRequest) (ApplyLibrarySetupResponse, error)
	LiveLineup           func(cfg map[string]string, req LiveLineupRequest) (LiveLineupResponse, error)
	LiveSchedule         func(cfg map[string]string, req LiveScheduleRequest) (LiveScheduleResponse, error)
	LiveResolve          func(cfg map[string]string, req LiveResolveRequest) (LiveResolveResponse, error)
	ScrobbleSubmit       func(cfg map[string]string, req ScrobbleSubmitRequest) (ScrobbleSubmitResponse, error)
	ImportItems          func(cfg map[string]string, req ImportItemsRequest) (ImportItemsResponse, error)
}
```

Handler defines the optional operation callbacks for a Beamfall WASM addon. Unset callbacks return an unsupported-operation ABI error, except batch scan handlers (ParseFilenameBatch and ScoreCandidateBatch) which automatically fall back to looping the corresponding single-item handler when set.

## type HeaderToggle

```go
type HeaderToggle struct {
	ID          string          `json:"id"`
	Label       string          `json:"label"`
	Description string          `json:"description,omitempty"`
	Checked     bool            `json:"checked"`
	ActionID    string          `json:"actionID"`
	Payload     json.RawMessage `json:"payload,omitempty"`
}
```

HeaderToggle renders one host-managed toggle control in a surface header.

## type HostCallRequest

```go
type HostCallRequest struct {
	Method  string          `json:"method"`
	Payload json.RawMessage `json:"payload,omitempty"`
}
```

HostCallRequest is the JSON-RPC envelope passed to beamfall\_host.host\_call.

## type HostCallResponse

```go
type HostCallResponse struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}
```

HostCallResponse is the JSON-RPC reply returned via beamfall\_host.host\_read.

## type ImportItemsRequest

```go
type ImportItemsRequest struct {
	ImporterID    string   `json:"importerID"`
	Input         string   `json:"input,omitempty"`
	Categories    []string `json:"categories,omitempty"`
	CredentialRef string   `json:"credentialRef,omitempty"`
	ExportData    []byte   `json:"exportData,omitempty"`
	ExportBody    string   `json:"exportBody,omitempty"`
	SourceURL     string   `json:"sourceURL,omitempty"`
	Conflict      string   `json:"conflict,omitempty"`
	Cursor        string   `json:"cursor,omitempty"`
}
```

ImportItemsRequest encodes inputs for OpImportItems (matching ImporterSpec).

## type ImportItemsResponse

```go
type ImportItemsResponse struct {
	Items      []ImportedItem `json:"items"`
	NextCursor string         `json:"nextCursor,omitempty"`
	Warnings   []string       `json:"warnings,omitempty"`
}
```

ImportItemsResponse encodes outputs for OpImportItems.

## type ImportedItem

```go
type ImportedItem struct {
	Category        string            `json:"category"`
	Path            string            `json:"path,omitempty"`
	ExternalIDs     map[string]string `json:"externalIDs,omitempty"`
	Title           string            `json:"title,omitempty"`
	Year            int               `json:"year,omitempty"`
	MediaClass      string            `json:"mediaClass,omitempty"`
	Watched         *bool             `json:"watched,omitempty"`
	PositionSeconds float64           `json:"positionSeconds,omitempty"`
	WatchedAt       *time.Time        `json:"watchedAt,omitempty"`
	Rating          *float64          `json:"rating,omitempty"`
	CollectionName  string            `json:"collectionName,omitempty"`
	CollectionOrder int               `json:"collectionOrder,omitempty"`
	SubscriptionURL string            `json:"subscriptionURL,omitempty"`
	FeedURL         string            `json:"feedURL,omitempty"`
	GUID            string            `json:"guid,omitempty"`
	Played          *bool             `json:"played,omitempty"`
}
```

ImportedItem encodes one behavioral-state record emitted by OpImportItems.

## type ItemAction

```go
type ItemAction struct {
	ID                string          `json:"id"`
	Label             string          `json:"label"`
	Tone              string          `json:"tone,omitempty"`
	Disabled          bool            `json:"disabled,omitempty"`
	ConfirmMessage    string          `json:"confirmMessage,omitempty"`
	PromptLabel       string          `json:"promptLabel,omitempty"`
	PromptPlaceholder string          `json:"promptPlaceholder,omitempty"`
	Payload           json.RawMessage `json:"payload,omitempty"`
}
```

ItemAction renders one host-managed interactive button on a surface card or header.

## type LibrarySetupHeader

```go
type LibrarySetupHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
```

LibrarySetupHeader mirrors sdk.LibrarySetupHeader over the ABI v1 wire format.

## type LibrarySetupInput

```go
type LibrarySetupInput struct {
	Folders []string            `json:"folders,omitempty"`
	Values  []LibrarySetupValue `json:"values,omitempty"`
}
```

LibrarySetupInput mirrors sdk.LibrarySetupInput over the ABI v1 wire format.

## type LibrarySetupRefusal

```go
type LibrarySetupRefusal struct {
	Field string `json:"field"`
	Index int    `json:"index"`
	Code  string `json:"code"`
}
```

LibrarySetupRefusal mirrors sdk.LibrarySetupRefusal over the ABI v1 wire format.

## type LibrarySetupValue

```go
type LibrarySetupValue struct {
	Name    string               `json:"name"`
	Value   string               `json:"value,omitempty"`
	Values  []string             `json:"values,omitempty"`
	Headers []LibrarySetupHeader `json:"headers,omitempty"`
}
```

LibrarySetupValue mirrors sdk.LibrarySetupValue over the ABI v1 wire format.

## type LiveLineupRequest

```go
type LiveLineupRequest struct {
	LibraryID string `json:"libraryID,omitempty"`
}
```

LiveLineupRequest encodes inputs for OpLiveLineup.

## type LiveLineupResponse

```go
type LiveLineupResponse struct {
	Sources []LiveSource `json:"sources"`
}
```

LiveLineupResponse encodes outputs for OpLiveLineup.

## type LiveOrigin

```go
type LiveOrigin struct {
	URL           string         `json:"url,omitempty"`
	PeerBindingID string         `json:"peerBindingID,omitempty"`
	RequestTarget string         `json:"requestTarget,omitempty"`
	Headers       []OriginHeader `json:"headers,omitempty"`
}
```

LiveOrigin mirrors sdk.LiveOrigin over the ABI v1 wire format.

## type LiveResolveRequest

```go
type LiveResolveRequest struct {
	LibraryID string `json:"libraryID,omitempty"`
	Locator   string `json:"locator"`
}
```

LiveResolveRequest encodes inputs for OpLiveResolve.

## type LiveResolveResponse

```go
type LiveResolveResponse struct {
	Origin LiveOrigin `json:"origin"`
}
```

LiveResolveResponse encodes outputs for OpLiveResolve.

## type LiveScheduleRequest

```go
type LiveScheduleRequest struct {
	LibraryID string         `json:"libraryID,omitempty"`
	Window    ScheduleWindow `json:"window"`
}
```

LiveScheduleRequest encodes inputs for OpLiveSchedule.

## type LiveScheduleResponse

```go
type LiveScheduleResponse struct {
	Slots []ScheduleSlot `json:"slots"`
}
```

LiveScheduleResponse encodes outputs for OpLiveSchedule.

## type LiveSource

```go
type LiveSource struct {
	Key        string `json:"key"`
	Number     string `json:"number,omitempty"`
	Title      string `json:"title"`
	ArtworkRef string `json:"artworkRef,omitempty"`
	Locator    string `json:"locator"`
	MaxTunes   int    `json:"maxTunes,omitempty"`
}
```

LiveSource mirrors sdk.LiveSource over the ABI v1 wire format.

## type LogRequest

```go
type LogRequest struct {
	Level   string         `json:"level"`
	Message string         `json:"message"`
	Fields  map[string]any `json:"fields,omitempty"`
}
```

LogRequest carries structured log records for the host "log" method.

## type MarkerWrite

```go
type MarkerWrite struct {
	Title        string   `json:"title,omitempty"`
	StartSeconds float64  `json:"startSeconds"`
	EndSeconds   *float64 `json:"endSeconds,omitempty"`
	SegmentKind  string   `json:"segmentKind,omitempty"`
	Confidence   float64  `json:"confidence,omitempty"`
	Tags         []string `json:"tags,omitempty"`
}
```

MarkerWrite describes one detected timeline point or range marker written via "catalog.write\_markers". EndSeconds is nil for point markers and must exceed StartSeconds for range markers. Manual user markers always win in Core and are never overwritten by plugin-detected markers.

## type MetaField

```go
type MetaField struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
```

MetaField displays one bounded plain-text key/value badge on a surface card.

## type MetadataArtwork

```go
type MetadataArtwork struct {
	Slot     string `json:"slot"`
	URL      string `json:"url,omitempty"`
	Language string `json:"language,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}
```

MetadataArtwork describes one artwork candidate returned by OpMetadataFetch. Core fetches approved HTTPS URLs itself without overwriting locked slots.

## type MetadataCandidate

```go
type MetadataCandidate struct {
	ExternalID  string            `json:"externalID"`
	Title       string            `json:"title"`
	Year        int               `json:"year,omitempty"`
	Summary     string            `json:"summary,omitempty"`
	MediaClass  string            `json:"mediaClass,omitempty"`
	ArtworkURL  string            `json:"artworkURL,omitempty"`
	Confidence  float64           `json:"confidence,omitempty"`
	ExternalIDs map[string]string `json:"externalIDs,omitempty"`
}
```

MetadataCandidate describes one candidate match returned by OpMetadataSearch.

## type MetadataFetchRequest

```go
type MetadataFetchRequest struct {
	ExternalID string `json:"externalID"`
	MediaClass string `json:"mediaClass,omitempty"`
	Locale     string `json:"locale,omitempty"`
}
```

MetadataFetchRequest encodes inputs for OpMetadataFetch.

## type MetadataFetchResponse

```go
type MetadataFetchResponse struct {
	Title       string            `json:"title,omitempty"`
	Year        int               `json:"year,omitempty"`
	Summary     string            `json:"summary,omitempty"`
	Fields      map[string]any    `json:"fields,omitempty"`
	ExternalIDs map[string]string `json:"externalIDs,omitempty"`
	Artwork     []MetadataArtwork `json:"artwork,omitempty"`
}
```

MetadataFetchResponse encodes outputs for OpMetadataFetch.

## type MetadataFieldWrite

```go
type MetadataFieldWrite struct {
	Name   string     `json:"name"`
	Type   string     `json:"type"`
	Text   string     `json:"text,omitempty"`
	Number float64    `json:"number,omitempty"`
	Flag   bool       `json:"flag,omitempty"`
	Date   *time.Time `json:"date,omitempty"`
}
```

MetadataFieldWrite describes one typed field edit for "catalog.write\_metadata". Type is one of "text", "url", "number", "flag", or "date", matching Core's FieldTypes vocabulary; the value field matching Type is used. User-locked fields are never overwritten by Core.

## type MetadataSearchRequest

```go
type MetadataSearchRequest struct {
	Query       string            `json:"query,omitempty"`
	Year        int               `json:"year,omitempty"`
	MediaClass  string            `json:"mediaClass,omitempty"`
	Sequence    string            `json:"sequence,omitempty"`
	Index       int               `json:"index,omitempty"`
	ExternalIDs map[string]string `json:"externalIDs,omitempty"`
	Locale      string            `json:"locale,omitempty"`
}
```

MetadataSearchRequest encodes inputs for OpMetadataSearch.

## type MetadataSearchResponse

```go
type MetadataSearchResponse struct {
	Candidates []MetadataCandidate `json:"candidates"`
}
```

MetadataSearchResponse encodes outputs for OpMetadataSearch.

## type OriginHeader

```go
type OriginHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
```

OriginHeader mirrors sdk.OriginHeader over the ABI v1 wire format.

## type ParseContext

```go
type ParseContext struct {
	DirectoryMediaFileCount string `json:"directoryMediaFileCount,omitempty"`
	FamilyScope             string `json:"familyScope,omitempty"`
}
```

ParseContext mirrors sdk.ParseContext over the ABI v1 wire format.

## type ParseFilenameBatchRequest

```go
type ParseFilenameBatchRequest struct {
	Items []ParseFilenameRequest `json:"items"`
}
```

ParseFilenameBatchRequest encodes a batch of filename parse inputs for OpParseFilenameBatch.

## type ParseFilenameBatchResponse

```go
type ParseFilenameBatchResponse struct {
	Items []ParseFilenameResponse `json:"items"`
}
```

ParseFilenameBatchResponse encodes outputs for OpParseFilenameBatch.

## type ParseFilenameRequest

```go
type ParseFilenameRequest struct {
	Path    string       `json:"path"`
	Probe   ParseProbe   `json:"probe"`
	Context ParseContext `json:"context,omitzero"`
}
```

ParseFilenameRequest encodes inputs for OpParseFilename.

## type ParseFilenameResponse

```go
type ParseFilenameResponse struct {
	Matched          bool              `json:"matched"`
	Parsed           ParsedMedia       `json:"parsed"`
	MediaFields      []ParsedTextField `json:"mediaFields,omitempty"`
	TypedMediaFields []ParsedField     `json:"typedMediaFields,omitempty"`
}
```

ParseFilenameResponse encodes outputs for OpParseFilename.

## type ParseProbe

```go
type ParseProbe struct {
	HasVideo        bool
	HasAudio        bool
	DurationSeconds int
	Tags            map[string]string
}
```

ParseProbe mirrors sdk.ParseProbe over the ABI v1 wire format.

## type ParsedField

```go
type ParsedField struct {
	Name string    `json:"name"`
	Text string    `json:"text,omitempty"`
	Date time.Time `json:"date,omitzero"`
}
```

ParsedField mirrors sdk.ParsedField over the ABI v1 wire format. Exactly one of Text and Date carries the value.

## type ParsedMedia

```go
type ParsedMedia struct {
	Title           string
	Class           string
	Year            int
	Sequence        string
	Index           int
	IndexEnd        int
	PartGroup       string
	AbsoluteOrdinal int
	ProviderIDs     map[string]string
	HintSource      string
	VersionLabel    string
	Hints           map[string]string `json:",omitempty"`
}
```

ParsedMedia mirrors sdk.ParsedMedia over the ABI v1 wire format.

## type ParsedTextField

```go
type ParsedTextField struct {
	Name string `json:"name"`
	Text string `json:"text"`
}
```

ParsedTextField mirrors sdk.ParsedTextField over the ABI v1 wire format.

## type PlaybackReadStateRequest

```go
type PlaybackReadStateRequest struct {
	ProfileID string `json:"profileID,omitempty"`
	MediaID   string `json:"mediaID"`
}
```

PlaybackReadStateRequest encodes inputs for "playback.read\_state".

## type PlaybackSetWatchedRequest

```go
type PlaybackSetWatchedRequest struct {
	ProfileID string `json:"profileID,omitempty"`
	MediaID   string `json:"mediaID"`
	Watched   bool   `json:"watched"`
}
```

PlaybackSetWatchedRequest encodes inputs for "playback.set\_watched".

## type PlaybackState

```go
type PlaybackState struct {
	MediaID         string    `json:"mediaID"`
	Found           bool      `json:"found"`
	PositionSeconds int       `json:"positionSeconds"`
	DurationSeconds int       `json:"durationSeconds"`
	Watched         bool      `json:"watched"`
	PlayCount       int       `json:"playCount"`
	UpdatedAt       time.Time `json:"updatedAt,omitempty"`
}
```

PlaybackState carries one Profile's playback progress and watched state for a visible Media item returned by "playback.read\_state".

### func PlaybackReadState

```go
func PlaybackReadState(profileID, mediaID string) (*PlaybackState, error)
```

PlaybackReadState reads one Profile's playback progress and watched state for a visible Media item ("playback.read\_state", requires read-playback-state). Returns (nil, nil) when no playback state is returned.

## type RunActionRequest

```go
type RunActionRequest struct {
	ActionID string            `json:"actionID"`
	Inputs   map[string]string `json:"inputs,omitempty"`
}
```

RunActionRequest encodes inputs for OpRunAction.

## type RunActionResponse

```go
type RunActionResponse struct {
	Summary string         `json:"summary,omitempty"`
	Outputs map[string]any `json:"outputs,omitempty"`
}
```

RunActionResponse encodes outputs for OpRunAction.

## type RunScheduledTaskRequest

```go
type RunScheduledTaskRequest struct {
	ScheduleID  string          `json:"scheduleID"`
	TriggeredAt time.Time       `json:"triggeredAt"`
	Payload     json.RawMessage `json:"payload,omitempty"`
}
```

RunScheduledTaskRequest encodes inputs for OpRunScheduledTask.

## type RunScheduledTaskResponse

```go
type RunScheduledTaskResponse struct {
	OK             bool   `json:"ok"`
	Summary        string `json:"summary,omitempty"`
	ItemsProcessed int    `json:"itemsProcessed,omitempty"`
}
```

RunScheduledTaskResponse encodes outputs for OpRunScheduledTask.

## type ScheduleSlot

```go
type ScheduleSlot struct {
	SourceKey  string    `json:"sourceKey"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Title      string    `json:"title"`
	Subtitle   string    `json:"subtitle,omitempty"`
	Summary    string    `json:"summary,omitempty"`
	Tags       []string  `json:"tags,omitempty"`
	ArtworkRef string    `json:"artworkRef,omitempty"`
	Rating     string    `json:"rating,omitempty"`
}
```

ScheduleSlot mirrors sdk.ScheduleSlot over the ABI v1 wire format.

## type ScheduleWindow

```go
type ScheduleWindow struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}
```

ScheduleWindow mirrors sdk.ScheduleWindow over the ABI v1 wire format.

## type ScheduledTaskRequest

```go
type ScheduledTaskRequest struct {
	TaskID      string    `json:"taskID"`
	ScheduledAt time.Time `json:"scheduledAt,omitempty"`
	Manual      bool      `json:"manual,omitempty"`
}
```

ScheduledTaskRequest encodes inputs for OpRunScheduledTask.

## type ScheduledTaskResponse

```go
type ScheduledTaskResponse struct {
	Summary        string         `json:"summary,omitempty"`
	ItemsProcessed int            `json:"itemsProcessed,omitempty"`
	Outputs        map[string]any `json:"outputs,omitempty"`
}
```

ScheduledTaskResponse encodes outputs for OpRunScheduledTask.

## type ScoreCandidateBatchRequest

```go
type ScoreCandidateBatchRequest struct {
	Items []ScoreCandidateRequest `json:"items"`
}
```

ScoreCandidateBatchRequest encodes a batch of match scoring inputs for OpScoreCandidateBatch.

## type ScoreCandidateBatchResponse

```go
type ScoreCandidateBatchResponse struct {
	Items []ScoreCandidateResponse `json:"items"`
}
```

ScoreCandidateBatchResponse encodes outputs for OpScoreCandidateBatch.

## type ScoreCandidateRequest

```go
type ScoreCandidateRequest struct {
	Candidate Candidate   `json:"candidate"`
	Parsed    ParsedMedia `json:"parsed"`
}
```

ScoreCandidateRequest encodes inputs for OpScoreCandidate.

## type ScoreCandidateResponse

```go
type ScoreCandidateResponse struct {
	Score float64 `json:"score"`
}
```

ScoreCandidateResponse encodes outputs for OpScoreCandidate.

## type ScrobbleExternalID

```go
type ScrobbleExternalID struct {
	Scheme string `json:"scheme"`
	Value  string `json:"value"`
}
```

ScrobbleExternalID mirrors scrobble.ExternalID over the ABI v1 wire format.

## type ScrobbleMusicMetadata

```go
type ScrobbleMusicMetadata struct {
	Artist      string `json:"artist,omitempty"`
	Album       string `json:"album,omitempty"`
	ArtistMBID  string `json:"artistMBID,omitempty"`
	ReleaseMBID string `json:"releaseMBID,omitempty"`
}
```

ScrobbleMusicMetadata mirrors scrobble.MusicMetadata over the ABI v1 wire format.

## type ScrobbleSubmitRequest

```go
type ScrobbleSubmitRequest struct {
	Service      string               `json:"service,omitempty"`
	Event        ScrobbleWatchedEvent `json:"event"`
	Identity     ScrobbleExternalID   `json:"identity"`
	Secret       string               `json:"secret,omitempty"`
	AccountLabel string               `json:"accountLabel,omitempty"`
}
```

ScrobbleSubmitRequest encodes inputs for OpScrobbleSubmit (matching scrobble.Adapter).

## type ScrobbleSubmitResponse

```go
type ScrobbleSubmitResponse struct {
	Accepted bool   `json:"accepted"`
	Message  string `json:"message,omitempty"`
}
```

ScrobbleSubmitResponse encodes outputs for OpScrobbleSubmit.

## type ScrobbleWatchedEvent

```go
type ScrobbleWatchedEvent struct {
	ProfileID   string                `json:"profileID,omitempty"`
	MediaID     string                `json:"mediaID,omitempty"`
	LibraryID   string                `json:"libraryID,omitempty"`
	Class       string                `json:"class,omitempty"`
	TargetHint  string                `json:"targetHint,omitempty"`
	Title       string                `json:"title,omitempty"`
	Year        int                   `json:"year,omitempty"`
	ExternalIDs []ScrobbleExternalID  `json:"externalIDs,omitempty"`
	Music       ScrobbleMusicMetadata `json:"music,omitempty"`
	WatchedAt   time.Time             `json:"watchedAt,omitempty"`
}
```

ScrobbleWatchedEvent mirrors scrobble.WatchedEvent over the ABI v1 wire format.

## type StateDeleteRequest

```go
type StateDeleteRequest struct {
	Key string `json:"key"`
}
```

StateDeleteRequest encodes inputs for "state.delete".

## type StateEntry

```go
type StateEntry struct {
	Key       string          `json:"key"`
	Value     json.RawMessage `json:"value"`
	UpdatedAt time.Time       `json:"updatedAt"`
}
```

StateEntry holds one plugin-scoped KV JSON record stored via state.\* methods.

### func StateGet

```go
func StateGet(key string) (*StateEntry, error)
```

StateGet reads a plugin-scoped KV JSON entry by key ("state.get"). Returns (nil, nil) when the key does not exist.

### func StateList

```go
func StateList(prefix string, limit int) ([]StateEntry, error)
```

StateList lists plugin-scoped KV entries matching prefix up to limit ("state.list").

## type StateGetRequest

```go
type StateGetRequest struct {
	Key string `json:"key"`
}
```

StateGetRequest encodes inputs for "state.get".

## type StateGetResponse

```go
type StateGetResponse struct {
	Found bool        `json:"found"`
	Entry *StateEntry `json:"entry,omitempty"`
}
```

StateGetResponse encodes the envelope returned by "state.get".

## type StateListRequest

```go
type StateListRequest struct {
	Prefix string `json:"prefix,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}
```

StateListRequest encodes inputs for "state.list".

## type StatePutRequest

```go
type StatePutRequest struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"`
}
```

StatePutRequest encodes inputs for "state.put".

## type SubtitleDownloadRequest

```go
type SubtitleDownloadRequest struct {
	FileID string `json:"fileID"`
}
```

SubtitleDownloadRequest encodes inputs for OpSubtitleDownload.

## type SubtitleDownloadResponse

```go
type SubtitleDownloadResponse struct {
	ContentType string `json:"contentType,omitempty"`
	Format      string `json:"format,omitempty"`
	Language    string `json:"language,omitempty"`
	Data        []byte `json:"data,omitempty"`
	Body        string `json:"body,omitempty"`
}
```

SubtitleDownloadResponse encodes outputs for OpSubtitleDownload. Guests may populate Data (raw bytes, base64-encoded in JSON) or Body (UTF-8 subtitle text such as SRT, WebVTT, or ASS) alongside ContentType.

## type SubtitleResult

```go
type SubtitleResult struct {
	FileID          string  `json:"fileID"`
	Language        string  `json:"language"`
	Format          string  `json:"format,omitempty"`
	Name            string  `json:"name,omitempty"`
	Uploader        string  `json:"uploader,omitempty"`
	DownloadCount   int     `json:"downloadCount,omitempty"`
	HashMatched     bool    `json:"hashMatched,omitempty"`
	HearingImpaired bool    `json:"hearingImpaired,omitempty"`
	Forced          bool    `json:"forced,omitempty"`
	Score           float64 `json:"score,omitempty"`
}
```

SubtitleResult describes one candidate subtitle file returned by OpSubtitleSearch.

## type SubtitleSearchRequest

```go
type SubtitleSearchRequest struct {
	OSHash    string   `json:"osHash,omitempty"`
	ByteSize  int64    `json:"byteSize,omitempty"`
	Title     string   `json:"title,omitempty"`
	Year      int      `json:"year,omitempty"`
	Sequence  string   `json:"sequence,omitempty"`
	Index     int      `json:"index,omitempty"`
	Languages []string `json:"languages,omitempty"`
}
```

SubtitleSearchRequest encodes inputs for OpSubtitleSearch.

## type SubtitleSearchResponse

```go
type SubtitleSearchResponse struct {
	Results []SubtitleResult `json:"results"`
}
```

SubtitleSearchResponse encodes outputs for OpSubtitleSearch.

## type SubtitleSearchResult

```go
type SubtitleSearchResult struct {
	FileID    string  `json:"fileId"`
	Language  string  `json:"language"`
	Release   string  `json:"release,omitempty"`
	Rating    float64 `json:"rating,omitempty"`
	Downloads int     `json:"downloads,omitempty"`
	HashMatch bool    `json:"hashMatch,omitempty"`
	SDH       bool    `json:"sdh,omitempty"`
	Forced    bool    `json:"forced,omitempty"`
}
```

SubtitleSearchResult describes one candidate subtitle file returned by OpSubtitleSearch.

## type SurfaceActionRequest

```go
type SurfaceActionRequest struct {
	SurfaceID string          `json:"surfaceID"`
	ActionID  string          `json:"actionID"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Note      string          `json:"note,omitempty"`
	MediaID   string          `json:"mediaID,omitempty"`
	EntityID  string          `json:"entityID,omitempty"`
	Caller    CallerContext   `json:"caller"`
}
```

SurfaceActionRequest encodes inputs for OpSurfaceAction. MediaID and EntityID are populated for contextual entity-detail surfaces.

## type SurfaceActionResponse

```go
type SurfaceActionResponse struct {
	OK      bool         `json:"ok"`
	Message string       `json:"message,omitempty"`
	Refresh bool         `json:"refresh"`
	Item    *SurfaceItem `json:"item,omitempty"`
}
```

SurfaceActionResponse encodes outputs for OpSurfaceAction.

## type SurfaceItem

```go
type SurfaceItem struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Subtitle    string       `json:"subtitle,omitempty"`
	Description string       `json:"description,omitempty"`
	ImageURL    string       `json:"imageURL,omitempty"`
	BadgeLabel  string       `json:"badgeLabel,omitempty"`
	BadgeTone   string       `json:"badgeTone,omitempty"`
	MediaID     string       `json:"mediaID,omitempty"`
	Meta        []MetaField  `json:"meta,omitempty"`
	Actions     []ItemAction `json:"actions,omitempty"`
}
```

SurfaceItem represents one plain-text card rendered by the host UI.

## type SurfaceQueryRequest

```go
type SurfaceQueryRequest struct {
	SurfaceID string        `json:"surfaceID"`
	Query     string        `json:"query,omitempty"`
	Filter    string        `json:"filter,omitempty"`
	Limit     int           `json:"limit,omitempty"`
	MediaID   string        `json:"mediaID,omitempty"`
	EntityID  string        `json:"entityID,omitempty"`
	Caller    CallerContext `json:"caller"`
}
```

SurfaceQueryRequest encodes inputs for OpSurfaceQuery. MediaID and EntityID are populated for contextual entity-detail surfaces.

## type SurfaceQueryResponse

```go
type SurfaceQueryResponse struct {
	Title             string         `json:"title,omitempty"`
	EmptyMessage      string         `json:"emptyMessage,omitempty"`
	WorkflowSurfaceID string         `json:"workflowSurfaceID,omitempty"`
	Filters           []FilterOption `json:"filters,omitempty"`
	HeaderToggles     []HeaderToggle `json:"headerToggles,omitempty"`
	HeaderActions     []ItemAction   `json:"headerActions,omitempty"`
	Items             []SurfaceItem  `json:"items"`
}
```

SurfaceQueryResponse encodes host-sanitized surface state for OpSurfaceQuery.

## type ValidateLibrarySetupRequest

```go
type ValidateLibrarySetupRequest struct {
	TypeID string            `json:"typeID"`
	Input  LibrarySetupInput `json:"input"`
}
```

ValidateLibrarySetupRequest encodes inputs for OpValidateLibrarySetup.

## type ValidateLibrarySetupResponse

```go
type ValidateLibrarySetupResponse struct {
	Refusals []LibrarySetupRefusal `json:"refusals,omitempty"`
}
```

ValidateLibrarySetupResponse encodes outputs for OpValidateLibrarySetup.

## type WireCandidate

```go
type WireCandidate struct {
	ID              string
	Title           string
	Summary         string
	Year            int
	Artwork         map[string]string
	Sequence        int
	Index           int
	SequencePresent bool
	IndexPresent    bool
	Popularity      float64
	OriginCountries []string
	SeasonCount     int
}
```

WireCandidate mirrors sdk.Candidate over the ABI v1 wire format.

## type WireCatalogCreateCollectionResponse

```go
type WireCatalogCreateCollectionResponse struct {
	Collection   *CatalogCollection `json:"collection,omitempty"`
	CollectionID string             `json:"collectionID,omitempty"`
	ID           string             `json:"id,omitempty"`
}
```

WireCatalogCreateCollectionResponse encodes outputs from "catalog.create\_collection".

## type WireCatalogMediaDetail

```go
type WireCatalogMediaDetail struct {
	ID              string            `json:"id,omitempty"`
	MediaID         string            `json:"mediaID,omitempty"`
	LibraryID       string            `json:"libraryID,omitempty"`
	Title           string            `json:"title"`
	Year            int               `json:"year,omitempty"`
	Summary         string            `json:"summary,omitempty"`
	MediaClass      string            `json:"mediaClass,omitempty"`
	DurationSeconds int               `json:"durationSeconds,omitempty"`
	Sequence        string            `json:"sequence,omitempty"`
	Index           int               `json:"index,omitempty"`
	ExternalIDs     map[string]string `json:"externalIDs,omitempty"`
	Fields          map[string]any    `json:"fields,omitempty"`
	Tags            []string          `json:"tags,omitempty"`
}
```

WireCatalogMediaDetail represents Reveal-filtered metadata for one Media item returned by "catalog.get\_media".

### func WireCatalogGetMedia

```go
func WireCatalogGetMedia(mediaID, profileID string) (*WireCatalogMediaDetail, error)
```

WireCatalogGetMedia fetches Reveal-filtered metadata for one Media item ("catalog.get\_media"). Returns (nil, nil) when the item is missing or hidden by the acting profile's Reveal scope.

## type WireCatalogMediaSummary

```go
type WireCatalogMediaSummary struct {
	ID              string            `json:"id,omitempty"`
	MediaID         string            `json:"mediaID,omitempty"`
	LibraryID       string            `json:"libraryID,omitempty"`
	Title           string            `json:"title"`
	Year            int               `json:"year,omitempty"`
	MediaClass      string            `json:"mediaClass,omitempty"`
	DurationSeconds int               `json:"durationSeconds,omitempty"`
	Sequence        string            `json:"sequence,omitempty"`
	Index           int               `json:"index,omitempty"`
	ExternalIDs     map[string]string `json:"externalIDs,omitempty"`
	Fields          map[string]any    `json:"fields,omitempty"`
}
```

WireCatalogMediaSummary represents one Reveal-filtered catalog item returned by "catalog.search".

### func WireCatalogSearch

```go
func WireCatalogSearch(query, libraryID, profileID string, limit int) ([]WireCatalogMediaSummary, error)
```

WireCatalogSearch searches Reveal-filtered catalog items visible under the plugin's approved read-catalog grant ("catalog.search").

## type WireCatalogSetArtworkRequest

```go
type WireCatalogSetArtworkRequest struct {
	MediaID string `json:"mediaID"`
	Slot    string `json:"slot"`
	Image   []byte `json:"imageBase64"`
}
```

WireCatalogSetArtworkRequest encodes inputs for "catalog.set\_artwork". Image carries raw artwork bytes (base64-encoded in JSON). Locked artwork slots are never overwritten by Core.

## type WireEventRequest

```go
type WireEventRequest struct {
	Event      string         `json:"event"`
	OccurredAt time.Time      `json:"occurredAt"`
	MediaID    string         `json:"mediaID,omitempty"`
	LibraryID  string         `json:"libraryID,omitempty"`
	ProfileID  string         `json:"profileID,omitempty"`
	Payload    map[string]any `json:"payload,omitempty"`
}
```

WireEventRequest encodes inputs for OpOnEvent (server lifecycle and playback events: library.scanned, media.added, media.removed, media.updated, playback.started, playback.stopped, and playback.watched).

## type WireEventResponse

```go
type WireEventResponse struct {
	OK      bool   `json:"ok"`
	Handled bool   `json:"handled,omitempty"`
	Summary string `json:"summary,omitempty"`
}
```

WireEventResponse encodes outputs for OpOnEvent.

## type WireExtensionDescriptor

```go
type WireExtensionDescriptor struct {
	PluginID         string `json:"pluginID,omitempty"`
	ChildPluginID    string `json:"childPluginID,omitempty"`
	ParentPluginID   string `json:"parentPluginID,omitempty"`
	ExtensionPointID string `json:"extensionPointID"`
	Interface        string `json:"interface"`
	InterfaceVersion string `json:"interfaceVersion"`
	Title            string `json:"title,omitempty"`
}
```

WireExtensionDescriptor describes one active child extension binding exposed to a parent plugin.

### func WireListExtensions

```go
func WireListExtensions(extensionPointID string) ([]WireExtensionDescriptor, error)
```

WireListExtensions discovers active child extensions bound to extensionPointID (or all active bindings for the calling parent plugin when extensionPointID is empty) via "extension.list".

## type WireExtensionInvokeRequest

```go
type WireExtensionInvokeRequest struct {
	ChildPluginID    string          `json:"childPluginID"`
	ExtensionPointID string          `json:"extensionPointID"`
	Interface        string          `json:"interface,omitempty"`
	Input            json.RawMessage `json:"input,omitempty"`
}
```

WireExtensionInvokeRequest encodes inputs for "extension.invoke".

## type WireExtensionListResult

```go
type WireExtensionListResult struct {
	Extensions []WireExtensionDescriptor `json:"extensions"`
}
```

WireExtensionListResult encodes outputs from "extension.list".

## type WireExternalIDLookupRequest

```go
type WireExternalIDLookupRequest struct {
	ProfileID string            `json:"profileID,omitempty"`
	Queries   []ExternalIDQuery `json:"queries"`
}
```

WireExternalIDLookupRequest encodes inputs for "catalog.lookup\_external\_ids".

## type WireHTTPRequest

```go
type WireHTTPRequest struct {
	Method        string            `json:"method"`
	URL           string            `json:"url"`
	Headers       map[string]string `json:"headers,omitempty"`
	SecretHeaders map[string]string `json:"secretHeaders,omitempty"`
	SecretQuery   map[string]string `json:"secretQuery,omitempty"`
	Body          string            `json:"body,omitempty"`
	BodyBase64    string            `json:"bodyBase64,omitempty"`
}
```

WireHTTPRequest describes an outbound HTTP request executed by Core's outbound proxy on behalf of the addon. SecretHeaders maps header names to Core secret key names (for example, {"X-Api-Key": "api-key"}), and SecretQuery maps query parameter names to Core secret key names so secret values never cross into WASM linear memory.

## type WireHTTPResponse

```go
type WireHTTPResponse struct {
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       string            `json:"body,omitempty"`
	BodyBase64 string            `json:"bodyBase64,omitempty"`
}
```

WireHTTPResponse holds the bounded HTTP response returned by Core's proxy.

### func WireHTTPRequestCall

```go
func WireHTTPRequestCall(req WireHTTPRequest) (WireHTTPResponse, error)
```

WireHTTPRequestCall performs an outbound HTTP request through Core's SSRF-hardened outbound proxy for an operator-approved public HTTPS or LAN origin, injecting any declared SecretHeaders or SecretQuery secrets inside Core before dialing.

## type WireHandleExtensionRequest

```go
type WireHandleExtensionRequest struct {
	ParentPluginID   string          `json:"parentPluginID"`
	ExtensionPointID string          `json:"extensionPointID"`
	Interface        string          `json:"interface,omitempty"`
	InterfaceVersion string          `json:"interfaceVersion,omitempty"`
	Input            json.RawMessage `json:"input"`
}
```

WireHandleExtensionRequest encodes inputs for a child extension provider's OpHandleExtension invocation.

## type WireHandleExtensionResponse

```go
type WireHandleExtensionResponse struct {
	OK     bool            `json:"ok"`
	Error  string          `json:"error,omitempty"`
	Output json.RawMessage `json:"output,omitempty"`
}
```

WireHandleExtensionResponse encodes outputs for OpHandleExtension.

## type WireHandler

```go
type WireHandler struct {
	ParseFilename        func(cfg map[string]string, req ParseFilenameRequest) (ParseFilenameResponse, error)
	ParseFilenameBatch   func(cfg map[string]string, req ParseFilenameBatchRequest) (WireParseFilenameBatchResponse, error)
	ScoreCandidate       func(cfg map[string]string, req WireScoreCandidateRequest) (ScoreCandidateResponse, error)
	ScoreCandidateBatch  func(cfg map[string]string, req WireScoreCandidateBatchRequest) (WireScoreCandidateBatchResponse, error)
	RunAction            func(cfg map[string]string, req RunActionRequest) (RunActionResponse, error)
	FormatWebhook        func(cfg map[string]string, req FormatWebhookRequest) (FormatWebhookResponse, error)
	QuerySurface         func(cfg map[string]string, req SurfaceQueryRequest) (SurfaceQueryResponse, error)
	InvokeSurfaceAction  func(cfg map[string]string, req SurfaceActionRequest) (SurfaceActionResponse, error)
	HandleExtension      func(cfg map[string]string, req WireHandleExtensionRequest) (WireHandleExtensionResponse, error)
	SubtitleSearch       func(cfg map[string]string, req WireSubtitleSearchRequest) (WireSubtitleSearchResponse, error)
	SubtitleDownload     func(cfg map[string]string, req WireSubtitleDownloadRequest) (WireSubtitleDownloadResponse, error)
	RunScheduledTask     func(cfg map[string]string, req RunScheduledTaskRequest) (RunScheduledTaskResponse, error)
	OnEvent              func(cfg map[string]string, req WireEventRequest) (WireEventResponse, error)
	MetadataSearch       func(cfg map[string]string, req WireMetadataSearchRequest) (WireMetadataSearchResponse, error)
	MetadataFetch        func(cfg map[string]string, req WireMetadataFetchRequest) (WireMetadataFetchResponse, error)
	WriteSidecar         func(cfg map[string]string, req WriteSidecarRequest) (WriteSidecarResponse, error)
	ValidateLibrarySetup func(cfg map[string]string, req ValidateLibrarySetupRequest) (ValidateLibrarySetupResponse, error)
	ApplyLibrarySetup    func(cfg map[string]string, req ApplyLibrarySetupRequest) (ApplyLibrarySetupResponse, error)
	LiveLineup           func(cfg map[string]string, req LiveLineupRequest) (LiveLineupResponse, error)
	LiveSchedule         func(cfg map[string]string, req LiveScheduleRequest) (LiveScheduleResponse, error)
	LiveResolve          func(cfg map[string]string, req LiveResolveRequest) (LiveResolveResponse, error)
	ScrobbleSubmit       func(cfg map[string]string, req ScrobbleSubmitRequest) (ScrobbleSubmitResponse, error)
	ImportItems          func(cfg map[string]string, req ImportItemsRequest) (ImportItemsResponse, error)
}
```

WireHandler defines the optional operation callbacks for a Beamfall WASM addon. Unset callbacks return an unsupported-operation ABI error, except batch scan handlers (ParseFilenameBatch and ScoreCandidateBatch) which automatically fall back to looping the corresponding single-item handler when set.

## type WireMetadataCandidate

```go
type WireMetadataCandidate struct {
	ExternalID string         `json:"externalID"`
	Scheme     string         `json:"scheme,omitempty"`
	Title      string         `json:"title"`
	Year       int            `json:"year,omitempty"`
	Summary    string         `json:"summary,omitempty"`
	ImageURL   string         `json:"imageURL,omitempty"`
	Score      float64        `json:"score,omitempty"`
	Fields     map[string]any `json:"fields,omitempty"`
}
```

WireMetadataCandidate describes one candidate match returned by OpMetadataSearch.

## type WireMetadataFetchRequest

```go
type WireMetadataFetchRequest struct {
	ExternalID string `json:"externalID"`
	Scheme     string `json:"scheme,omitempty"`
	MediaID    string `json:"mediaID,omitempty"`
	Locale     string `json:"locale,omitempty"`
}
```

WireMetadataFetchRequest encodes inputs for OpMetadataFetch.

## type WireMetadataFetchResponse

```go
type WireMetadataFetchResponse struct {
	ExternalID  string                 `json:"externalID,omitempty"`
	Title       string                 `json:"title,omitempty"`
	Year        int                    `json:"year,omitempty"`
	Summary     string                 `json:"summary,omitempty"`
	ImageURL    string                 `json:"imageURL,omitempty"`
	ExternalIDs map[string]string      `json:"externalIDs,omitempty"`
	Fields      []CatalogMetadataField `json:"fields,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
}
```

WireMetadataFetchResponse encodes outputs for OpMetadataFetch.

## type WireMetadataSearchRequest

```go
type WireMetadataSearchRequest struct {
	Query       string            `json:"query"`
	Year        int               `json:"year,omitempty"`
	MediaClass  string            `json:"mediaClass,omitempty"`
	ExternalIDs map[string]string `json:"externalIDs,omitempty"`
	Limit       int               `json:"limit,omitempty"`
}
```

WireMetadataSearchRequest encodes inputs for OpMetadataSearch.

## type WireMetadataSearchResponse

```go
type WireMetadataSearchResponse struct {
	Candidates []WireMetadataCandidate `json:"candidates"`
}
```

WireMetadataSearchResponse encodes outputs for OpMetadataSearch.

## type WireParseFilenameBatchResponse

```go
type WireParseFilenameBatchResponse struct {
	Results []ParseFilenameResponse `json:"results"`
}
```

WireParseFilenameBatchResponse encodes outputs for OpParseFilenameBatch.

## type WireScoreCandidateBatchRequest

```go
type WireScoreCandidateBatchRequest struct {
	Items []WireScoreCandidateRequest `json:"items"`
}
```

WireScoreCandidateBatchRequest encodes a batch of match scoring inputs for OpScoreCandidateBatch.

## type WireScoreCandidateBatchResponse

```go
type WireScoreCandidateBatchResponse struct {
	Scores []float64 `json:"scores"`
}
```

WireScoreCandidateBatchResponse encodes outputs for OpScoreCandidateBatch.

## type WireScoreCandidateRequest

```go
type WireScoreCandidateRequest struct {
	Candidate WireCandidate `json:"candidate"`
	Parsed    ParsedMedia   `json:"parsed"`
}
```

WireScoreCandidateRequest encodes inputs for OpScoreCandidate.

## type WireSubtitleDownloadRequest

```go
type WireSubtitleDownloadRequest struct {
	FileID string `json:"fileId"`
}
```

WireSubtitleDownloadRequest encodes inputs for OpSubtitleDownload.

## type WireSubtitleDownloadResponse

```go
type WireSubtitleDownloadResponse struct {
	Content       string `json:"content,omitempty"`
	ContentBase64 string `json:"contentBase64,omitempty"`
	Format        string `json:"format,omitempty"`
}
```

WireSubtitleDownloadResponse encodes outputs for OpSubtitleDownload. Either Content (UTF-8 text) or ContentBase64 (base64-encoded UTF-8 text) may be populated.

## type WireSubtitleSearchRequest

```go
type WireSubtitleSearchRequest struct {
	OSHash    string   `json:"osHash,omitempty"`
	ByteSize  int64    `json:"byteSize,omitempty"`
	Title     string   `json:"title,omitempty"`
	Year      int      `json:"year,omitempty"`
	Sequence  int      `json:"sequence,omitempty"`
	Index     int      `json:"index,omitempty"`
	Languages []string `json:"languages,omitempty"`
}
```

WireSubtitleSearchRequest encodes inputs for OpSubtitleSearch.

## type WireSubtitleSearchResponse

```go
type WireSubtitleSearchResponse struct {
	Results []SubtitleSearchResult `json:"results"`
}
```

WireSubtitleSearchResponse encodes outputs for OpSubtitleSearch.

## type WriteSidecarRequest

```go
type WriteSidecarRequest struct {
	MediaID         string            `json:"mediaID,omitempty"`
	MediaClass      string            `json:"mediaClass,omitempty"`
	Format          string            `json:"format,omitempty"`
	Title           string            `json:"title,omitempty"`
	Year            int               `json:"year,omitempty"`
	Summary         string            `json:"summary,omitempty"`
	Fields          map[string]any    `json:"fields,omitempty"`
	ExternalIDs     map[string]string `json:"externalIDs,omitempty"`
	ExistingContent string            `json:"existingContent,omitempty"`
	Locale          string            `json:"locale,omitempty"`
}
```

WriteSidecarRequest encodes inputs for OpWriteSidecar when a plugin enables TagWritebackSpec.SidecarWASMHook.

## type WriteSidecarResponse

```go
type WriteSidecarResponse struct {
	Filename    string `json:"filename,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Format      string `json:"format,omitempty"`
	Data        []byte `json:"data,omitempty"`
	Body        string `json:"body,omitempty"`
}
```

WriteSidecarResponse encodes outputs for OpWriteSidecar. Guests may populate Data (raw bytes, base64-encoded in JSON) or Body (UTF-8 sidecar text) alongside Filename, Format, and ContentType.

# package abiv1

`import "github.com/beamfall/plugin-sdk/wasmguest/abiv1"`

Package abiv1 provides the pure-stdlib portable guest SDK for Beamfall wasm-wasi-v1 addons (ABI v1) and the beamfall\_host WASI host-call bridge.

Guest modules import only this package and the Go standard library so they compile cleanly with GOOS=wasip1 GOARCH=wasm without external dependencies.

## Constants

```go
const (
	// ABIVersion is the ABI v1 envelope version exchanged over WASI stdin/stdout.
	ABIVersion = wasmguest.ABIVersion

	// Operation names dispatched inside ABIRequest.Operation.
	OpParseFilename        = wasmguest.OpParseFilename
	OpParseFilenameBatch   = wasmguest.OpParseFilenameBatch
	OpScoreCandidate       = wasmguest.OpScoreCandidate
	OpScoreCandidateBatch  = wasmguest.OpScoreCandidateBatch
	OpRunAction            = wasmguest.OpRunAction
	OpFormatWebhook        = wasmguest.OpFormatWebhook
	OpSurfaceQuery         = wasmguest.OpSurfaceQuery
	OpSurfaceAction        = wasmguest.OpSurfaceAction
	OpHandleExtension      = wasmguest.OpHandleExtension
	OpSubtitleSearch       = wasmguest.OpSubtitleSearch
	OpSubtitleDownload     = wasmguest.OpSubtitleDownload
	OpRunScheduledTask     = wasmguest.OpRunScheduledTask
	OpOnEvent              = wasmguest.OpOnEvent
	OpMetadataSearch       = wasmguest.OpMetadataSearch
	OpMetadataFetch        = wasmguest.OpMetadataFetch
	OpWriteSidecar         = wasmguest.OpWriteSidecar
	OpValidateLibrarySetup = wasmguest.OpValidateLibrarySetup
	OpApplyLibrarySetup    = wasmguest.OpApplyLibrarySetup
	OpLiveLineup           = wasmguest.OpLiveLineup
	OpLiveSchedule         = wasmguest.OpLiveSchedule
	OpLiveResolve          = wasmguest.OpLiveResolve
	OpScrobbleSubmit       = wasmguest.OpScrobbleSubmit
	OpImportItems          = wasmguest.OpImportItems

	// Host RPC method names dispatched through beamfall_host.host_call.
	MethodLog                       = wasmguest.MethodLog
	MethodHTTPRequest               = wasmguest.MethodHTTPRequest
	MethodStateGet                  = wasmguest.MethodStateGet
	MethodStatePut                  = wasmguest.MethodStatePut
	MethodStateDelete               = wasmguest.MethodStateDelete
	MethodStateList                 = wasmguest.MethodStateList
	MethodLookupExternalIDs         = wasmguest.MethodLookupExternalIDs
	MethodExtensionList             = wasmguest.MethodExtensionList
	MethodExtensionInvoke           = wasmguest.MethodExtensionInvoke
	MethodCatalogSearch             = wasmguest.MethodCatalogSearch
	MethodCatalogGetMedia           = wasmguest.MethodCatalogGetMedia
	MethodCatalogWriteMetadata      = wasmguest.MethodCatalogWriteMetadata
	MethodCatalogCreateCollection   = wasmguest.MethodCatalogCreateCollection
	MethodCatalogAddCollectionMedia = wasmguest.MethodCatalogAddCollectionMedia
	MethodCatalogSetArtwork         = wasmguest.MethodCatalogSetArtwork
	MethodCatalogWriteMarkers       = wasmguest.MethodCatalogWriteMarkers
	MethodPlaybackReadState         = wasmguest.MethodPlaybackReadState
	MethodPlaybackSetWatched        = wasmguest.MethodPlaybackSetWatched

	// Closed UI tone values for Viewer surfaces.
	ActionToneDefault = wasmguest.ActionToneDefault
	ActionTonePrimary = wasmguest.ActionTonePrimary
	ActionToneDanger  = wasmguest.ActionToneDanger

	BadgeToneNeutral = wasmguest.BadgeToneNeutral
	BadgeToneAccent  = wasmguest.BadgeToneAccent
	BadgeToneSuccess = wasmguest.BadgeToneSuccess
	BadgeToneWarning = wasmguest.BadgeToneWarning
	BadgeToneDanger  = wasmguest.BadgeToneDanger

	// Closed HintSource values for ParsedMedia.HintSource.
	ParseHintSourceNone     = wasmguest.ParseHintSourceNone
	ParseHintSourceFilename = wasmguest.ParseHintSourceFilename
	ParseHintSourceNFO      = wasmguest.ParseHintSourceNFO
	ParseHintSourceSidecar  = wasmguest.ParseHintSourceSidecar

	// Closed DirectoryMediaFileCount values for ParseContext.DirectoryMediaFileCount.
	DirectoryMediaFileCountUnknown  = wasmguest.DirectoryMediaFileCountUnknown
	DirectoryMediaFileCountSingle   = wasmguest.DirectoryMediaFileCountSingle
	DirectoryMediaFileCountMultiple = wasmguest.DirectoryMediaFileCountMultiple

	// Closed externally writable skip-segment kinds for MarkerWrite.SegmentKind.
	SegmentKindIntro   = wasmguest.SegmentKindIntro
	SegmentKindRecap   = wasmguest.SegmentKindRecap
	SegmentKindCredits = wasmguest.SegmentKindCredits
)
```

## Variables

```go
var ErrHostUnavailable = wasmguest.ErrHostUnavailable
```

ErrHostUnavailable reports that no native test host is installed.

## func CatalogAddCollectionMedia

```go
func CatalogAddCollectionMedia(collectionID string, mediaIDs []string) error
```

CatalogAddCollectionMedia appends visible Media items to an existing collection in the same Library ("catalog.add\_collection\_media", requires write-collections).

## func CatalogCreateCollection

```go
func CatalogCreateCollection(libraryID, name, description string) (string, error)
```

CatalogCreateCollection creates a collection in a visible Library and returns its assigned collectionID ("catalog.create\_collection", requires write-collections).

## func CatalogSetArtwork

```go
func CatalogSetArtwork(mediaID, slot string, image []byte) error
```

CatalogSetArtwork imports artwork bytes into a named slot on a visible Media item ("catalog.set\_artwork", requires write-artwork). Locked artwork slots are never replaced by Core.

## func CatalogWriteMarkers

```go
func CatalogWriteMarkers(mediaID, method string, markers []MarkerWrite) error
```

CatalogWriteMarkers persists plugin-detected timeline point or range markers on a visible Media item ("catalog.write\_markers", requires write-markers). Manual user markers always win in Core and are never overwritten.

## func CatalogWriteMetadata

```go
func CatalogWriteMetadata(mediaID string, fields []MetadataFieldWrite) error
```

CatalogWriteMetadata applies undoable typed metadata field edits on one visible Media item ("catalog.write\_metadata", requires write-metadata). Core enforces Reveal scope and never overwrites user-locked fields.

## func Dispatch

```go
func Dispatch(raw []byte, h Handler) []byte
```

Dispatch decodes one raw ABIRequest JSON payload, invokes the matching callback on h, and returns the encoded ABIResponse JSON payload.

## func InvokeExtension

```go
func InvokeExtension(childPluginID, extensionPointID, iface string, input json.RawMessage) (json.RawMessage, error)
```

InvokeExtension brokers a Core-mediated call into an active bound child extension provider via "extension.invoke".

## func Log

```go
func Log(level, message string, fields map[string]any) error
```

Log emits a structured log event through the beamfall\_host "log" RPC.

## func LookupExternalIDs

```go
func LookupExternalIDs(profileID string, queries []ExternalIDQuery) (map[string]string, error)
```

LookupExternalIDs resolves external catalog identifiers against Core Libraries visible under the plugin's grant and the acting profile's Reveal scope ("catalog.lookup\_external\_ids").

## func PlaybackSetWatched

```go
func PlaybackSetWatched(profileID, mediaID string, watched bool) error
```

PlaybackSetWatched marks one visible Media item watched or unwatched for one approved Profile ("playback.set\_watched", requires write-watch-state).

## func Run

```go
func Run(h Handler)
```

Run reads one ABIRequest JSON envelope from os.Stdin, dispatches it to h, and writes the resulting ABIResponse JSON envelope to os.Stdout.

## func SetTestHostCall

```go
func SetTestHostCall(fn func([]byte) ([]byte, error)) (restore func())
```

SetTestHostCall installs a native test host shared with wasmguest.

## func StateDelete

```go
func StateDelete(key string) error
```

StateDelete removes a plugin-scoped KV entry by key ("state.delete").

## func StatePut

```go
func StatePut(key string, value json.RawMessage) error
```

StatePut creates or replaces a plugin-scoped JSON KV entry ("state.put").

## type ABIRequest

```go
type ABIRequest = wasmguest.ABIRequest
```

ABIRequest is written as a single JSON payload to the WASI module's stdin.

## type ABIResponse

```go
type ABIResponse = wasmguest.ABIResponse
```

ABIResponse is written as a single JSON payload to the WASI module's stdout.

## type ApplyLibrarySetupRequest

```go
type ApplyLibrarySetupRequest = wasmguest.ApplyLibrarySetupRequest
```

ApplyLibrarySetupRequest encodes inputs for OpApplyLibrarySetup.

## type ApplyLibrarySetupResponse

```go
type ApplyLibrarySetupResponse = wasmguest.ApplyLibrarySetupResponse
```

ApplyLibrarySetupResponse encodes outputs for OpApplyLibrarySetup.

## type CallerContext

```go
type CallerContext = wasmguest.CallerContext
```

CallerContext carries server-verified acting Profile and privilege facts stamped by Core before dispatching Viewer surface requests.

## type Candidate

```go
type Candidate = wasmguest.WireCandidate
```

Candidate mirrors sdk.Candidate over the ABI v1 wire format.

## type CatalogAddCollectionMediaRequest

```go
type CatalogAddCollectionMediaRequest = wasmguest.CatalogAddCollectionMediaRequest
```

CatalogAddCollectionMediaRequest encodes inputs for "catalog.add\_collection\_media".

## type CatalogCollection

```go
type CatalogCollection = wasmguest.CatalogCollection
```

CatalogCollection represents a created or updated Collection returned by "catalog.create\_collection" and "catalog.add\_collection\_media".

## type CatalogCreateCollectionRequest

```go
type CatalogCreateCollectionRequest = wasmguest.CatalogCreateCollectionRequest
```

CatalogCreateCollectionRequest encodes inputs for "catalog.create\_collection".

## type CatalogCreateCollectionResponse

```go
type CatalogCreateCollectionResponse = wasmguest.WireCatalogCreateCollectionResponse
```

CatalogCreateCollectionResponse encodes outputs from "catalog.create\_collection".

## type CatalogGetMediaRequest

```go
type CatalogGetMediaRequest = wasmguest.CatalogGetMediaRequest
```

CatalogGetMediaRequest encodes inputs for "catalog.get\_media".

## type CatalogMediaDetail

```go
type CatalogMediaDetail = wasmguest.WireCatalogMediaDetail
```

CatalogMediaDetail represents Reveal-filtered metadata for one Media item returned by "catalog.get\_media".

### func CatalogGetMedia

```go
func CatalogGetMedia(mediaID, profileID string) (*CatalogMediaDetail, error)
```

CatalogGetMedia fetches Reveal-filtered metadata for one Media item ("catalog.get\_media"). Returns (nil, nil) when the item is missing or hidden by the acting profile's Reveal scope.

## type CatalogMediaSummary

```go
type CatalogMediaSummary = wasmguest.WireCatalogMediaSummary
```

CatalogMediaSummary represents one Reveal-filtered catalog item returned by "catalog.search".

### func CatalogSearch

```go
func CatalogSearch(query, libraryID, profileID string, limit int) ([]CatalogMediaSummary, error)
```

CatalogSearch searches Reveal-filtered catalog items visible under the plugin's approved read-catalog grant ("catalog.search").

## type CatalogMetadataField

```go
type CatalogMetadataField = wasmguest.CatalogMetadataField
```

CatalogMetadataField is an alias for MetadataFieldWrite matching Core's wasmrt.CatalogMetadataField wire representation.

## type CatalogSearchRequest

```go
type CatalogSearchRequest = wasmguest.CatalogSearchRequest
```

CatalogSearchRequest encodes inputs for "catalog.search".

## type CatalogSetArtworkRequest

```go
type CatalogSetArtworkRequest = wasmguest.WireCatalogSetArtworkRequest
```

CatalogSetArtworkRequest encodes inputs for "catalog.set\_artwork". Image carries raw artwork bytes (base64-encoded in JSON). Locked artwork slots are never overwritten by Core.

## type CatalogWriteMarkersRequest

```go
type CatalogWriteMarkersRequest = wasmguest.CatalogWriteMarkersRequest
```

CatalogWriteMarkersRequest encodes inputs for "catalog.write\_markers".

## type CatalogWriteMetadataRequest

```go
type CatalogWriteMetadataRequest = wasmguest.CatalogWriteMetadataRequest
```

CatalogWriteMetadataRequest encodes inputs for "catalog.write\_metadata".

## type EventRequest

```go
type EventRequest = wasmguest.WireEventRequest
```

EventRequest encodes inputs for OpOnEvent (server lifecycle and playback events: library.scanned, media.added, media.removed, media.updated, playback.started, playback.stopped, and playback.watched).

## type EventResponse

```go
type EventResponse = wasmguest.WireEventResponse
```

EventResponse encodes outputs for OpOnEvent.

## type ExtensionDescriptor

```go
type ExtensionDescriptor = wasmguest.WireExtensionDescriptor
```

ExtensionDescriptor describes one active child extension binding exposed to a parent plugin.

### func ListExtensions

```go
func ListExtensions(extensionPointID string) ([]ExtensionDescriptor, error)
```

ListExtensions discovers active child extensions bound to extensionPointID (or all active bindings for the calling parent plugin when extensionPointID is empty) via "extension.list".

## type ExtensionInvokeRequest

```go
type ExtensionInvokeRequest = wasmguest.WireExtensionInvokeRequest
```

ExtensionInvokeRequest encodes inputs for "extension.invoke".

## type ExtensionInvokeResponse

```go
type ExtensionInvokeResponse = wasmguest.ExtensionInvokeResponse
```

ExtensionInvokeResponse encodes outputs from "extension.invoke".

## type ExtensionListRequest

```go
type ExtensionListRequest = wasmguest.ExtensionListRequest
```

ExtensionListRequest encodes inputs for "extension.list".

## type ExtensionListResult

```go
type ExtensionListResult = wasmguest.WireExtensionListResult
```

ExtensionListResult encodes outputs from "extension.list".

## type ExternalIDLookupRequest

```go
type ExternalIDLookupRequest = wasmguest.WireExternalIDLookupRequest
```

ExternalIDLookupRequest encodes inputs for "catalog.lookup\_external\_ids".

## type ExternalIDLookupResponse

```go
type ExternalIDLookupResponse = wasmguest.ExternalIDLookupResponse
```

ExternalIDLookupResponse encodes outputs from "catalog.lookup\_external\_ids".

## type ExternalIDQuery

```go
type ExternalIDQuery = wasmguest.ExternalIDQuery
```

ExternalIDQuery identifies a catalog item by scheme and provider ID value for Reveal-filtered "catalog.lookup\_external\_ids" lookups.

## type FilterOption

```go
type FilterOption = wasmguest.FilterOption
```

FilterOption defines one selectable filter pill returned on a Viewer surface.

## type FormatWebhookRequest

```go
type FormatWebhookRequest = wasmguest.FormatWebhookRequest
```

FormatWebhookRequest encodes inputs for OpFormatWebhook.

## type FormatWebhookResponse

```go
type FormatWebhookResponse = wasmguest.FormatWebhookResponse
```

FormatWebhookResponse encodes outputs for OpFormatWebhook. Delivery URL and HTTP method remain owned by the Core host.

## type HTTPRequest

```go
type HTTPRequest = wasmguest.WireHTTPRequest
```

HTTPRequest describes an outbound HTTP request executed by Core's outbound proxy on behalf of the addon. SecretHeaders maps header names to Core secret key names (for example, {"X-Api-Key": "api-key"}), and SecretQuery maps query parameter names to Core secret key names so secret values never cross into WASM linear memory.

## type HTTPResponse

```go
type HTTPResponse = wasmguest.WireHTTPResponse
```

HTTPResponse holds the bounded HTTP response returned by Core's proxy.

### func HTTPRequestCall

```go
func HTTPRequestCall(req HTTPRequest) (HTTPResponse, error)
```

HTTPRequestCall performs an outbound HTTP request through Core's SSRF-hardened outbound proxy for an operator-approved public HTTPS or LAN origin, injecting any declared SecretHeaders or SecretQuery secrets inside Core before dialing.

## type HandleExtensionRequest

```go
type HandleExtensionRequest = wasmguest.WireHandleExtensionRequest
```

HandleExtensionRequest encodes inputs for a child extension provider's OpHandleExtension invocation.

## type HandleExtensionResponse

```go
type HandleExtensionResponse = wasmguest.WireHandleExtensionResponse
```

HandleExtensionResponse encodes outputs for OpHandleExtension.

## type Handler

```go
type Handler = wasmguest.WireHandler
```

Handler defines the optional operation callbacks for a Beamfall WASM addon. Unset callbacks return an unsupported-operation ABI error, except batch scan handlers (ParseFilenameBatch and ScoreCandidateBatch) which automatically fall back to looping the corresponding single-item handler when set.

## type HeaderToggle

```go
type HeaderToggle = wasmguest.HeaderToggle
```

HeaderToggle renders one host-managed toggle control in a surface header.

## type HostCallRequest

```go
type HostCallRequest = wasmguest.HostCallRequest
```

HostCallRequest is the JSON-RPC envelope passed to beamfall\_host.host\_call.

## type HostCallResponse

```go
type HostCallResponse = wasmguest.HostCallResponse
```

HostCallResponse is the JSON-RPC reply returned via beamfall\_host.host\_read.

## type ImportItemsRequest

```go
type ImportItemsRequest = wasmguest.ImportItemsRequest
```

ImportItemsRequest encodes inputs for OpImportItems (matching ImporterSpec).

## type ImportItemsResponse

```go
type ImportItemsResponse = wasmguest.ImportItemsResponse
```

ImportItemsResponse encodes outputs for OpImportItems.

## type ImportedItem

```go
type ImportedItem = wasmguest.ImportedItem
```

ImportedItem encodes one behavioral-state record emitted by OpImportItems.

## type ItemAction

```go
type ItemAction = wasmguest.ItemAction
```

ItemAction renders one host-managed interactive button on a surface card or header.

## type LibrarySetupHeader

```go
type LibrarySetupHeader = wasmguest.LibrarySetupHeader
```

LibrarySetupHeader mirrors sdk.LibrarySetupHeader over the ABI v1 wire format.

## type LibrarySetupInput

```go
type LibrarySetupInput = wasmguest.LibrarySetupInput
```

LibrarySetupInput mirrors sdk.LibrarySetupInput over the ABI v1 wire format.

## type LibrarySetupRefusal

```go
type LibrarySetupRefusal = wasmguest.LibrarySetupRefusal
```

LibrarySetupRefusal mirrors sdk.LibrarySetupRefusal over the ABI v1 wire format.

## type LibrarySetupValue

```go
type LibrarySetupValue = wasmguest.LibrarySetupValue
```

LibrarySetupValue mirrors sdk.LibrarySetupValue over the ABI v1 wire format.

## type LiveLineupRequest

```go
type LiveLineupRequest = wasmguest.LiveLineupRequest
```

LiveLineupRequest encodes inputs for OpLiveLineup.

## type LiveLineupResponse

```go
type LiveLineupResponse = wasmguest.LiveLineupResponse
```

LiveLineupResponse encodes outputs for OpLiveLineup.

## type LiveOrigin

```go
type LiveOrigin = wasmguest.LiveOrigin
```

LiveOrigin mirrors sdk.LiveOrigin over the ABI v1 wire format.

## type LiveResolveRequest

```go
type LiveResolveRequest = wasmguest.LiveResolveRequest
```

LiveResolveRequest encodes inputs for OpLiveResolve.

## type LiveResolveResponse

```go
type LiveResolveResponse = wasmguest.LiveResolveResponse
```

LiveResolveResponse encodes outputs for OpLiveResolve.

## type LiveScheduleRequest

```go
type LiveScheduleRequest = wasmguest.LiveScheduleRequest
```

LiveScheduleRequest encodes inputs for OpLiveSchedule.

## type LiveScheduleResponse

```go
type LiveScheduleResponse = wasmguest.LiveScheduleResponse
```

LiveScheduleResponse encodes outputs for OpLiveSchedule.

## type LiveSource

```go
type LiveSource = wasmguest.LiveSource
```

LiveSource mirrors sdk.LiveSource over the ABI v1 wire format.

## type LogRequest

```go
type LogRequest = wasmguest.LogRequest
```

LogRequest carries structured log records for the host "log" method.

## type MarkerWrite

```go
type MarkerWrite = wasmguest.MarkerWrite
```

MarkerWrite describes one detected timeline point or range marker written via "catalog.write\_markers". EndSeconds is nil for point markers and must exceed StartSeconds for range markers. Manual user markers always win in Core and are never overwritten by plugin-detected markers.

## type MetaField

```go
type MetaField = wasmguest.MetaField
```

MetaField displays one bounded plain-text key/value badge on a surface card.

## type MetadataCandidate

```go
type MetadataCandidate = wasmguest.WireMetadataCandidate
```

MetadataCandidate describes one candidate match returned by OpMetadataSearch.

## type MetadataFetchRequest

```go
type MetadataFetchRequest = wasmguest.WireMetadataFetchRequest
```

MetadataFetchRequest encodes inputs for OpMetadataFetch.

## type MetadataFetchResponse

```go
type MetadataFetchResponse = wasmguest.WireMetadataFetchResponse
```

MetadataFetchResponse encodes outputs for OpMetadataFetch.

## type MetadataFieldWrite

```go
type MetadataFieldWrite = wasmguest.MetadataFieldWrite
```

MetadataFieldWrite describes one typed field edit for "catalog.write\_metadata". Type is one of "text", "url", "number", "flag", or "date", matching Core's FieldTypes vocabulary; the value field matching Type is used. User-locked fields are never overwritten by Core.

## type MetadataSearchRequest

```go
type MetadataSearchRequest = wasmguest.WireMetadataSearchRequest
```

MetadataSearchRequest encodes inputs for OpMetadataSearch.

## type MetadataSearchResponse

```go
type MetadataSearchResponse = wasmguest.WireMetadataSearchResponse
```

MetadataSearchResponse encodes outputs for OpMetadataSearch.

## type OriginHeader

```go
type OriginHeader = wasmguest.OriginHeader
```

OriginHeader mirrors sdk.OriginHeader over the ABI v1 wire format.

## type ParseContext

```go
type ParseContext = wasmguest.ParseContext
```

ParseContext mirrors sdk.ParseContext over the ABI v1 wire format.

## type ParseFilenameBatchRequest

```go
type ParseFilenameBatchRequest = wasmguest.ParseFilenameBatchRequest
```

ParseFilenameBatchRequest encodes a batch of filename parse inputs for OpParseFilenameBatch.

## type ParseFilenameBatchResponse

```go
type ParseFilenameBatchResponse = wasmguest.WireParseFilenameBatchResponse
```

ParseFilenameBatchResponse encodes outputs for OpParseFilenameBatch.

## type ParseFilenameRequest

```go
type ParseFilenameRequest = wasmguest.ParseFilenameRequest
```

ParseFilenameRequest encodes inputs for OpParseFilename.

## type ParseFilenameResponse

```go
type ParseFilenameResponse = wasmguest.ParseFilenameResponse
```

ParseFilenameResponse encodes outputs for OpParseFilename.

## type ParseProbe

```go
type ParseProbe = wasmguest.ParseProbe
```

ParseProbe mirrors sdk.ParseProbe over the ABI v1 wire format.

## type ParsedField

```go
type ParsedField = wasmguest.ParsedField
```

ParsedField mirrors sdk.ParsedField over the ABI v1 wire format. Exactly one of Text and Date carries the value.

## type ParsedMedia

```go
type ParsedMedia = wasmguest.ParsedMedia
```

ParsedMedia mirrors sdk.ParsedMedia over the ABI v1 wire format.

## type ParsedTextField

```go
type ParsedTextField = wasmguest.ParsedTextField
```

ParsedTextField mirrors sdk.ParsedTextField over the ABI v1 wire format.

## type PlaybackReadStateRequest

```go
type PlaybackReadStateRequest = wasmguest.PlaybackReadStateRequest
```

PlaybackReadStateRequest encodes inputs for "playback.read\_state".

## type PlaybackSetWatchedRequest

```go
type PlaybackSetWatchedRequest = wasmguest.PlaybackSetWatchedRequest
```

PlaybackSetWatchedRequest encodes inputs for "playback.set\_watched".

## type PlaybackState

```go
type PlaybackState = wasmguest.PlaybackState
```

PlaybackState carries one Profile's playback progress and watched state for a visible Media item returned by "playback.read\_state".

### func PlaybackReadState

```go
func PlaybackReadState(profileID, mediaID string) (*PlaybackState, error)
```

PlaybackReadState reads one Profile's playback progress and watched state for a visible Media item ("playback.read\_state", requires read-playback-state). Returns (nil, nil) when no playback state is returned.

## type RunActionRequest

```go
type RunActionRequest = wasmguest.RunActionRequest
```

RunActionRequest encodes inputs for OpRunAction.

## type RunActionResponse

```go
type RunActionResponse = wasmguest.RunActionResponse
```

RunActionResponse encodes outputs for OpRunAction.

## type RunScheduledTaskRequest

```go
type RunScheduledTaskRequest = wasmguest.RunScheduledTaskRequest
```

RunScheduledTaskRequest encodes inputs for OpRunScheduledTask.

## type RunScheduledTaskResponse

```go
type RunScheduledTaskResponse = wasmguest.RunScheduledTaskResponse
```

RunScheduledTaskResponse encodes outputs for OpRunScheduledTask.

## type ScheduleSlot

```go
type ScheduleSlot = wasmguest.ScheduleSlot
```

ScheduleSlot mirrors sdk.ScheduleSlot over the ABI v1 wire format.

## type ScheduleWindow

```go
type ScheduleWindow = wasmguest.ScheduleWindow
```

ScheduleWindow mirrors sdk.ScheduleWindow over the ABI v1 wire format.

## type ScoreCandidateBatchRequest

```go
type ScoreCandidateBatchRequest = wasmguest.WireScoreCandidateBatchRequest
```

ScoreCandidateBatchRequest encodes a batch of match scoring inputs for OpScoreCandidateBatch.

## type ScoreCandidateBatchResponse

```go
type ScoreCandidateBatchResponse = wasmguest.WireScoreCandidateBatchResponse
```

ScoreCandidateBatchResponse encodes outputs for OpScoreCandidateBatch.

## type ScoreCandidateRequest

```go
type ScoreCandidateRequest = wasmguest.WireScoreCandidateRequest
```

ScoreCandidateRequest encodes inputs for OpScoreCandidate.

## type ScoreCandidateResponse

```go
type ScoreCandidateResponse = wasmguest.ScoreCandidateResponse
```

ScoreCandidateResponse encodes outputs for OpScoreCandidate.

## type ScrobbleExternalID

```go
type ScrobbleExternalID = wasmguest.ScrobbleExternalID
```

ScrobbleExternalID mirrors scrobble.ExternalID over the ABI v1 wire format.

## type ScrobbleMusicMetadata

```go
type ScrobbleMusicMetadata = wasmguest.ScrobbleMusicMetadata
```

ScrobbleMusicMetadata mirrors scrobble.MusicMetadata over the ABI v1 wire format.

## type ScrobbleSubmitRequest

```go
type ScrobbleSubmitRequest = wasmguest.ScrobbleSubmitRequest
```

ScrobbleSubmitRequest encodes inputs for OpScrobbleSubmit (matching scrobble.Adapter).

## type ScrobbleSubmitResponse

```go
type ScrobbleSubmitResponse = wasmguest.ScrobbleSubmitResponse
```

ScrobbleSubmitResponse encodes outputs for OpScrobbleSubmit.

## type ScrobbleWatchedEvent

```go
type ScrobbleWatchedEvent = wasmguest.ScrobbleWatchedEvent
```

ScrobbleWatchedEvent mirrors scrobble.WatchedEvent over the ABI v1 wire format.

## type StateDeleteRequest

```go
type StateDeleteRequest = wasmguest.StateDeleteRequest
```

StateDeleteRequest encodes inputs for "state.delete".

## type StateEntry

```go
type StateEntry = wasmguest.StateEntry
```

StateEntry holds one plugin-scoped KV JSON record stored via state.\* methods.

### func StateGet

```go
func StateGet(key string) (*StateEntry, error)
```

StateGet reads a plugin-scoped KV JSON entry by key ("state.get"). Returns (nil, nil) when the key does not exist.

### func StateList

```go
func StateList(prefix string, limit int) ([]StateEntry, error)
```

StateList lists plugin-scoped KV entries matching prefix up to limit ("state.list").

## type StateGetRequest

```go
type StateGetRequest = wasmguest.StateGetRequest
```

StateGetRequest encodes inputs for "state.get".

## type StateGetResponse

```go
type StateGetResponse = wasmguest.StateGetResponse
```

StateGetResponse encodes the envelope returned by "state.get".

## type StateListRequest

```go
type StateListRequest = wasmguest.StateListRequest
```

StateListRequest encodes inputs for "state.list".

## type StatePutRequest

```go
type StatePutRequest = wasmguest.StatePutRequest
```

StatePutRequest encodes inputs for "state.put".

## type SubtitleDownloadRequest

```go
type SubtitleDownloadRequest = wasmguest.WireSubtitleDownloadRequest
```

SubtitleDownloadRequest encodes inputs for OpSubtitleDownload.

## type SubtitleDownloadResponse

```go
type SubtitleDownloadResponse = wasmguest.WireSubtitleDownloadResponse
```

SubtitleDownloadResponse encodes outputs for OpSubtitleDownload. Either Content (UTF-8 text) or ContentBase64 (base64-encoded UTF-8 text) may be populated.

## type SubtitleSearchRequest

```go
type SubtitleSearchRequest = wasmguest.WireSubtitleSearchRequest
```

SubtitleSearchRequest encodes inputs for OpSubtitleSearch.

## type SubtitleSearchResponse

```go
type SubtitleSearchResponse = wasmguest.WireSubtitleSearchResponse
```

SubtitleSearchResponse encodes outputs for OpSubtitleSearch.

## type SubtitleSearchResult

```go
type SubtitleSearchResult = wasmguest.SubtitleSearchResult
```

SubtitleSearchResult describes one candidate subtitle file returned by OpSubtitleSearch.

## type SurfaceActionRequest

```go
type SurfaceActionRequest = wasmguest.SurfaceActionRequest
```

SurfaceActionRequest encodes inputs for OpSurfaceAction. MediaID and EntityID are populated for contextual entity-detail surfaces.

## type SurfaceActionResponse

```go
type SurfaceActionResponse = wasmguest.SurfaceActionResponse
```

SurfaceActionResponse encodes outputs for OpSurfaceAction.

## type SurfaceItem

```go
type SurfaceItem = wasmguest.SurfaceItem
```

SurfaceItem represents one plain-text card rendered by the host UI.

## type SurfaceQueryRequest

```go
type SurfaceQueryRequest = wasmguest.SurfaceQueryRequest
```

SurfaceQueryRequest encodes inputs for OpSurfaceQuery. MediaID and EntityID are populated for contextual entity-detail surfaces.

## type SurfaceQueryResponse

```go
type SurfaceQueryResponse = wasmguest.SurfaceQueryResponse
```

SurfaceQueryResponse encodes host-sanitized surface state for OpSurfaceQuery.

## type ValidateLibrarySetupRequest

```go
type ValidateLibrarySetupRequest = wasmguest.ValidateLibrarySetupRequest
```

ValidateLibrarySetupRequest encodes inputs for OpValidateLibrarySetup.

## type ValidateLibrarySetupResponse

```go
type ValidateLibrarySetupResponse = wasmguest.ValidateLibrarySetupResponse
```

ValidateLibrarySetupResponse encodes outputs for OpValidateLibrarySetup.

## type WriteSidecarRequest

```go
type WriteSidecarRequest = wasmguest.WriteSidecarRequest
```

WriteSidecarRequest encodes inputs for OpWriteSidecar when a plugin enables TagWritebackSpec.SidecarWASMHook.

## type WriteSidecarResponse

```go
type WriteSidecarResponse = wasmguest.WriteSidecarResponse
```

WriteSidecarResponse encodes outputs for OpWriteSidecar. Guests may populate Data (raw bytes, base64-encoded in JSON) or Body (UTF-8 sidecar text) alongside Filename, Format, and ContentType.

