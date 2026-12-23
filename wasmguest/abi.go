// Package wasmguest provides the pure-stdlib portable guest SDK for Beamfall
// wasm-wasi-v1 addons (ABI v1) and the beamfall_host WASI host-call bridge.
//
// Guest modules import only this package and the Go standard library so they
// compile cleanly with GOOS=wasip1 GOARCH=wasm without external dependencies.
package wasmguest

import (
	"encoding/json"
	"time"
)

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

// ABIRequest is written as a single JSON payload to the WASI module's stdin.
type ABIRequest struct {
	ABIVersion int               `json:"abiVersion"`
	Operation  string            `json:"operation"`
	Config     map[string]string `json:"config,omitempty"`
	Payload    json.RawMessage   `json:"payload"`
}

// ABIResponse is written as a single JSON payload to the WASI module's stdout.
type ABIResponse struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// HostCallRequest is the JSON-RPC envelope passed to beamfall_host.host_call.
type HostCallRequest struct {
	Method  string          `json:"method"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// HostCallResponse is the JSON-RPC reply returned via beamfall_host.host_read.
type HostCallResponse struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// LogRequest carries structured log records for the host "log" method.
type LogRequest struct {
	Level   string         `json:"level"`
	Message string         `json:"message"`
	Fields  map[string]any `json:"fields,omitempty"`
}

// HTTPRequest describes an outbound HTTP request executed by Core's outbound
// proxy on behalf of the addon. SecretHeaders maps header names to Core secret
// key names (for example, {"X-Api-Key": "api-key"}), and SecretQuery maps query
// parameter names to Core secret key names so secret values never cross into
// WASM linear memory.
type HTTPRequest struct {
	Method        string            `json:"method"`
	URL           string            `json:"url"`
	Headers       map[string]string `json:"headers,omitempty"`
	SecretHeaders map[string]string `json:"secretHeaders,omitempty"`
	SecretQuery   map[string]string `json:"secretQuery,omitempty"`
	Body          string            `json:"body,omitempty"`
	BodyBase64    string            `json:"bodyBase64,omitempty"`
}

// HTTPResponse holds the bounded HTTP response returned by Core's proxy.
type HTTPResponse struct {
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       string            `json:"body,omitempty"`
	BodyBase64 string            `json:"bodyBase64,omitempty"`
}

// StateEntry holds one plugin-scoped KV JSON record stored via state.* methods.
type StateEntry struct {
	Key       string          `json:"key"`
	Value     json.RawMessage `json:"value"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

// StateGetResponse encodes the envelope returned by "state.get".
type StateGetResponse struct {
	Found bool        `json:"found"`
	Entry *StateEntry `json:"entry,omitempty"`
}

// StateGetRequest encodes inputs for "state.get".
type StateGetRequest struct {
	Key string `json:"key"`
}

// StatePutRequest encodes inputs for "state.put".
type StatePutRequest struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"`
}

// StateDeleteRequest encodes inputs for "state.delete".
type StateDeleteRequest struct {
	Key string `json:"key"`
}

// StateListRequest encodes inputs for "state.list".
type StateListRequest struct {
	Prefix string `json:"prefix,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

// ExternalIDQuery identifies a catalog item by scheme and provider ID value
// for Reveal-filtered "catalog.lookup_external_ids" lookups.
type ExternalIDQuery struct {
	Scheme string `json:"scheme"`
	Value  string `json:"value"`
}

// ExternalIDLookupRequest encodes inputs for "catalog.lookup_external_ids".
type ExternalIDLookupRequest struct {
	ProfileID string            `json:"profileID,omitempty"`
	Queries   []ExternalIDQuery `json:"queries"`
}

// ExternalIDLookupResponse encodes outputs from "catalog.lookup_external_ids".
type ExternalIDLookupResponse struct {
	Matches map[string]string `json:"matches"`
}

// ExtensionDescriptor describes one active child extension binding exposed
// to a parent plugin.
type ExtensionDescriptor struct {
	PluginID         string `json:"pluginID,omitempty"`
	ChildPluginID    string `json:"childPluginID,omitempty"`
	ParentPluginID   string `json:"parentPluginID,omitempty"`
	ExtensionPointID string `json:"extensionPointID"`
	Interface        string `json:"interface"`
	InterfaceVersion string `json:"interfaceVersion"`
	Title            string `json:"title,omitempty"`
}

// ExtensionListRequest encodes inputs for "extension.list".
type ExtensionListRequest struct {
	ExtensionPointID string `json:"extensionPointID,omitempty"`
}

// ExtensionListResult encodes outputs from "extension.list".
type ExtensionListResult struct {
	Extensions []ExtensionDescriptor `json:"extensions"`
}

// ExtensionInvokeRequest encodes inputs for "extension.invoke".
type ExtensionInvokeRequest struct {
	ChildPluginID    string          `json:"childPluginID"`
	ExtensionPointID string          `json:"extensionPointID"`
	Interface        string          `json:"interface,omitempty"`
	Input            json.RawMessage `json:"input,omitempty"`
}

// ExtensionInvokeResponse encodes outputs from "extension.invoke".
type ExtensionInvokeResponse struct {
	OK           bool            `json:"ok"`
	Error        string          `json:"error,omitempty"`
	Output       json.RawMessage `json:"output,omitempty"`
	DurationMS   int64           `json:"durationMS,omitempty"`
	CapabilityOK bool            `json:"capabilityOK,omitempty"`
}

// CatalogSearchRequest encodes inputs for "catalog.search".
type CatalogSearchRequest struct {
	Query     string `json:"query,omitempty"`
	LibraryID string `json:"libraryID,omitempty"`
	ProfileID string `json:"profileID,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}

// CatalogMediaSummary represents one Reveal-filtered catalog item returned by
// "catalog.search".
type CatalogMediaSummary struct {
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

// CatalogGetMediaRequest encodes inputs for "catalog.get_media".
type CatalogGetMediaRequest struct {
	MediaID   string `json:"mediaID"`
	ProfileID string `json:"profileID,omitempty"`
}

// CatalogMediaDetail represents Reveal-filtered metadata for one Media item
// returned by "catalog.get_media".
type CatalogMediaDetail struct {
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

// MetadataFieldWrite describes one typed field edit for
// "catalog.write_metadata". Type is one of "text", "url", "number", "flag",
// or "date", matching Core's FieldTypes vocabulary; the value field matching
// Type is used. User-locked fields are never overwritten by Core.
type MetadataFieldWrite struct {
	Name   string     `json:"name"`
	Type   string     `json:"type"`
	Text   string     `json:"text,omitempty"`
	Number float64    `json:"number,omitempty"`
	Flag   bool       `json:"flag,omitempty"`
	Date   *time.Time `json:"date,omitempty"`
}

// CatalogMetadataField is an alias for MetadataFieldWrite matching Core's
// wasmrt.CatalogMetadataField wire representation.
type CatalogMetadataField = MetadataFieldWrite

// CatalogWriteMetadataRequest encodes inputs for "catalog.write_metadata".
type CatalogWriteMetadataRequest struct {
	MediaID string               `json:"mediaID"`
	Fields  []MetadataFieldWrite `json:"fields"`
}

// CatalogCreateCollectionRequest encodes inputs for "catalog.create_collection".
type CatalogCreateCollectionRequest struct {
	LibraryID   string `json:"libraryID"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// CatalogCollection represents a created or updated Collection returned by
// "catalog.create_collection" and "catalog.add_collection_media".
type CatalogCollection struct {
	ID        string `json:"id"`
	LibraryID string `json:"libraryID"`
	Name      string `json:"name"`
	ItemCount int    `json:"itemCount,omitempty"`
}

// CatalogCreateCollectionResponse encodes outputs from "catalog.create_collection".
type CatalogCreateCollectionResponse struct {
	Collection   *CatalogCollection `json:"collection,omitempty"`
	CollectionID string             `json:"collectionID,omitempty"`
	ID           string             `json:"id,omitempty"`
}

// CatalogAddCollectionMediaRequest encodes inputs for "catalog.add_collection_media".
type CatalogAddCollectionMediaRequest struct {
	CollectionID string   `json:"collectionID"`
	MediaIDs     []string `json:"mediaIDs"`
}

// CatalogSetArtworkRequest encodes inputs for "catalog.set_artwork".
// Image carries raw artwork bytes (base64-encoded in JSON). Locked artwork
// slots are never overwritten by Core.
type CatalogSetArtworkRequest struct {
	MediaID string `json:"mediaID"`
	Slot    string `json:"slot"`
	Image   []byte `json:"image"`
}

// MarkerWrite describes one detected timeline point or range marker written
// via "catalog.write_markers". EndSeconds is nil for point markers and must
// exceed StartSeconds for range markers. Manual user markers always win in Core
// and are never overwritten by plugin-detected markers.
type MarkerWrite struct {
	Title        string   `json:"title,omitempty"`
	StartSeconds float64  `json:"startSeconds"`
	EndSeconds   *float64 `json:"endSeconds,omitempty"`
	SegmentKind  string   `json:"segmentKind,omitempty"`
	Confidence   float64  `json:"confidence,omitempty"`
	Tags         []string `json:"tags,omitempty"`
}

// CatalogWriteMarkersRequest encodes inputs for "catalog.write_markers".
type CatalogWriteMarkersRequest struct {
	MediaID string        `json:"mediaID"`
	Method  string        `json:"method"`
	Markers []MarkerWrite `json:"markers"`
}

// PlaybackReadStateRequest encodes inputs for "playback.read_state".
type PlaybackReadStateRequest struct {
	ProfileID string `json:"profileID,omitempty"`
	MediaID   string `json:"mediaID"`
}

// PlaybackState carries one Profile's playback progress and watched state for
// a visible Media item returned by "playback.read_state".
type PlaybackState struct {
	MediaID         string    `json:"mediaID"`
	Found           bool      `json:"found"`
	PositionSeconds int       `json:"positionSeconds"`
	DurationSeconds int       `json:"durationSeconds"`
	Watched         bool      `json:"watched"`
	PlayCount       int       `json:"playCount"`
	UpdatedAt       time.Time `json:"updatedAt,omitempty"`
}

// PlaybackSetWatchedRequest encodes inputs for "playback.set_watched".
type PlaybackSetWatchedRequest struct {
	ProfileID string `json:"profileID,omitempty"`
	MediaID   string `json:"mediaID"`
	Watched   bool   `json:"watched"`
}

// CallerContext carries server-verified acting Profile and privilege facts
// stamped by Core before dispatching Viewer surface requests.
type CallerContext struct {
	ProfileID   string `json:"profileID"`
	ProfileName string `json:"profileName,omitempty"`
	IsOwner     bool   `json:"isOwner"`
	IsAdmin     bool   `json:"isAdmin"`
	Locale      string `json:"locale,omitempty"`
}

// FilterOption defines one selectable filter pill returned on a Viewer surface.
type FilterOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count *int   `json:"count,omitempty"`
}

// MetaField displays one bounded plain-text key/value badge on a surface card.
type MetaField struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// ItemAction renders one host-managed interactive button on a surface card or header.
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

// HeaderToggle renders one host-managed toggle control in a surface header.
type HeaderToggle struct {
	ID          string          `json:"id"`
	Label       string          `json:"label"`
	Description string          `json:"description,omitempty"`
	Checked     bool            `json:"checked"`
	ActionID    string          `json:"actionID"`
	Payload     json.RawMessage `json:"payload,omitempty"`
}

// SurfaceItem represents one plain-text card rendered by the host UI.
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

// ParseProbe mirrors sdk.ParseProbe over the ABI v1 wire format.
type ParseProbe struct {
	HasVideo        bool
	HasAudio        bool
	DurationSeconds int
	Tags            map[string]string
}

// ParsedMedia mirrors sdk.ParsedMedia over the ABI v1 wire format.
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

// Candidate mirrors sdk.Candidate over the ABI v1 wire format.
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
	OriginCountries []string
	SeasonCount     int
}

// ParseContext mirrors sdk.ParseContext over the ABI v1 wire format.
type ParseContext struct {
	DirectoryMediaFileCount string `json:"directoryMediaFileCount,omitempty"`
	FamilyScope             string `json:"familyScope,omitempty"`
}

// ParsedTextField mirrors sdk.ParsedTextField over the ABI v1 wire format.
type ParsedTextField struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// ParsedField mirrors sdk.ParsedField over the ABI v1 wire format.
// Exactly one of Text and Date carries the value.
type ParsedField struct {
	Name string    `json:"name"`
	Text string    `json:"text,omitempty"`
	Date time.Time `json:"date,omitempty"`
}

// ParseFilenameRequest encodes inputs for OpParseFilename.
type ParseFilenameRequest struct {
	Path    string       `json:"path"`
	Probe   ParseProbe   `json:"probe"`
	Context ParseContext `json:"context,omitzero"`
}

// ParseFilenameResponse encodes outputs for OpParseFilename.
type ParseFilenameResponse struct {
	Matched          bool              `json:"matched"`
	Parsed           ParsedMedia       `json:"parsed"`
	MediaFields      []ParsedTextField `json:"mediaFields,omitempty"`
	TypedMediaFields []ParsedField     `json:"typedMediaFields,omitempty"`
}

// ParseFilenameBatchRequest encodes a batch of filename parse inputs for
// OpParseFilenameBatch.
type ParseFilenameBatchRequest struct {
	Items []ParseFilenameRequest `json:"items"`
}

// ParseFilenameBatchResponse encodes outputs for OpParseFilenameBatch.
type ParseFilenameBatchResponse struct {
	Results []ParseFilenameResponse `json:"results"`
}

// ScoreCandidateRequest encodes inputs for OpScoreCandidate.
type ScoreCandidateRequest struct {
	Candidate Candidate   `json:"candidate"`
	Parsed    ParsedMedia `json:"parsed"`
}

// ScoreCandidateResponse encodes outputs for OpScoreCandidate.
type ScoreCandidateResponse struct {
	Score float64 `json:"score"`
}

// ScoreCandidateBatchRequest encodes a batch of match scoring inputs for
// OpScoreCandidateBatch.
type ScoreCandidateBatchRequest struct {
	Items []ScoreCandidateRequest `json:"items"`
}

// ScoreCandidateBatchResponse encodes outputs for OpScoreCandidateBatch.
type ScoreCandidateBatchResponse struct {
	Scores []float64 `json:"scores"`
}

// RunActionRequest encodes inputs for OpRunAction.
type RunActionRequest struct {
	ActionID string            `json:"actionID"`
	Inputs   map[string]string `json:"inputs,omitempty"`
}

// RunActionResponse encodes outputs for OpRunAction.
type RunActionResponse struct {
	Summary string         `json:"summary,omitempty"`
	Outputs map[string]any `json:"outputs,omitempty"`
}

// FormatWebhookRequest encodes inputs for OpFormatWebhook.
type FormatWebhookRequest struct {
	Event   string         `json:"event"`
	Title   string         `json:"title,omitempty"`
	Summary string         `json:"summary,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
}

// FormatWebhookResponse encodes outputs for OpFormatWebhook. Delivery URL and
// HTTP method remain owned by the Core host.
type FormatWebhookResponse struct {
	ContentType string            `json:"contentType,omitempty"`
	Body        string            `json:"body"`
	Headers     map[string]string `json:"headers,omitempty"`
}

// SurfaceQueryRequest encodes inputs for OpSurfaceQuery.
// MediaID and EntityID are populated for contextual entity-detail surfaces.
type SurfaceQueryRequest struct {
	SurfaceID string        `json:"surfaceID"`
	Query     string        `json:"query,omitempty"`
	Filter    string        `json:"filter,omitempty"`
	Limit     int           `json:"limit,omitempty"`
	MediaID   string        `json:"mediaID,omitempty"`
	EntityID  string        `json:"entityID,omitempty"`
	Caller    CallerContext `json:"caller"`
}

// SurfaceQueryResponse encodes host-sanitized surface state for OpSurfaceQuery.
type SurfaceQueryResponse struct {
	Title             string         `json:"title,omitempty"`
	EmptyMessage      string         `json:"emptyMessage,omitempty"`
	WorkflowSurfaceID string         `json:"workflowSurfaceID,omitempty"`
	Filters           []FilterOption `json:"filters,omitempty"`
	HeaderToggles     []HeaderToggle `json:"headerToggles,omitempty"`
	HeaderActions     []ItemAction   `json:"headerActions,omitempty"`
	Items             []SurfaceItem  `json:"items"`
}

// SurfaceActionRequest encodes inputs for OpSurfaceAction.
// MediaID and EntityID are populated for contextual entity-detail surfaces.
type SurfaceActionRequest struct {
	SurfaceID string          `json:"surfaceID"`
	ActionID  string          `json:"actionID"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Note      string          `json:"note,omitempty"`
	MediaID   string          `json:"mediaID,omitempty"`
	EntityID  string          `json:"entityID,omitempty"`
	Caller    CallerContext   `json:"caller"`
}

// SurfaceActionResponse encodes outputs for OpSurfaceAction.
type SurfaceActionResponse struct {
	OK      bool         `json:"ok"`
	Message string       `json:"message,omitempty"`
	Refresh bool         `json:"refresh"`
	Item    *SurfaceItem `json:"item,omitempty"`
}

// HandleExtensionRequest encodes inputs for a child extension provider's
// OpHandleExtension invocation.
type HandleExtensionRequest struct {
	ParentPluginID   string          `json:"parentPluginID"`
	ExtensionPointID string          `json:"extensionPointID"`
	Interface        string          `json:"interface,omitempty"`
	InterfaceVersion string          `json:"interfaceVersion,omitempty"`
	Input            json.RawMessage `json:"input"`
}

// HandleExtensionResponse encodes outputs for OpHandleExtension.
type HandleExtensionResponse struct {
	OK     bool            `json:"ok"`
	Error  string          `json:"error,omitempty"`
	Output json.RawMessage `json:"output,omitempty"`
}

// SubtitleSearchRequest encodes inputs for OpSubtitleSearch.
type SubtitleSearchRequest struct {
	OSHash    string   `json:"osHash,omitempty"`
	ByteSize  int64    `json:"byteSize,omitempty"`
	Title     string   `json:"title,omitempty"`
	Year      int      `json:"year,omitempty"`
	Sequence  int      `json:"sequence,omitempty"`
	Index     int      `json:"index,omitempty"`
	Languages []string `json:"languages,omitempty"`
}

// SubtitleSearchResult describes one candidate subtitle file returned by
// OpSubtitleSearch.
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

// SubtitleSearchResponse encodes outputs for OpSubtitleSearch.
type SubtitleSearchResponse struct {
	Results []SubtitleSearchResult `json:"results"`
}

// SubtitleDownloadRequest encodes inputs for OpSubtitleDownload.
type SubtitleDownloadRequest struct {
	FileID string `json:"fileId"`
}

// SubtitleDownloadResponse encodes outputs for OpSubtitleDownload.
// Either Content (UTF-8 text) or ContentBase64 (base64-encoded UTF-8 text) may be populated.
type SubtitleDownloadResponse struct {
	Content       string `json:"content,omitempty"`
	ContentBase64 string `json:"contentBase64,omitempty"`
	Format        string `json:"format,omitempty"`
}

// RunScheduledTaskRequest encodes inputs for OpRunScheduledTask.
type RunScheduledTaskRequest struct {
	ScheduleID  string          `json:"scheduleID"`
	TriggeredAt time.Time       `json:"triggeredAt"`
	Payload     json.RawMessage `json:"payload,omitempty"`
}

// RunScheduledTaskResponse encodes outputs for OpRunScheduledTask.
type RunScheduledTaskResponse struct {
	OK             bool   `json:"ok"`
	Summary        string `json:"summary,omitempty"`
	ItemsProcessed int    `json:"itemsProcessed,omitempty"`
}

// EventRequest encodes inputs for OpOnEvent (server lifecycle and playback
// events: library.scanned, media.added, media.removed, media.updated,
// playback.started, playback.stopped, and playback.watched).
type EventRequest struct {
	Event      string         `json:"event"`
	OccurredAt time.Time      `json:"occurredAt"`
	MediaID    string         `json:"mediaID,omitempty"`
	LibraryID  string         `json:"libraryID,omitempty"`
	ProfileID  string         `json:"profileID,omitempty"`
	Payload    map[string]any `json:"payload,omitempty"`
}

// EventResponse encodes outputs for OpOnEvent.
type EventResponse struct {
	OK      bool   `json:"ok"`
	Handled bool   `json:"handled,omitempty"`
	Summary string `json:"summary,omitempty"`
}

// MetadataSearchRequest encodes inputs for OpMetadataSearch.
type MetadataSearchRequest struct {
	Query       string            `json:"query"`
	Year        int               `json:"year,omitempty"`
	MediaClass  string            `json:"mediaClass,omitempty"`
	ExternalIDs map[string]string `json:"externalIDs,omitempty"`
	Limit       int               `json:"limit,omitempty"`
}

// MetadataCandidate describes one candidate match returned by OpMetadataSearch.
type MetadataCandidate struct {
	ExternalID string         `json:"externalID"`
	Scheme     string         `json:"scheme,omitempty"`
	Title      string         `json:"title"`
	Year       int            `json:"year,omitempty"`
	Summary    string         `json:"summary,omitempty"`
	ImageURL   string         `json:"imageURL,omitempty"`
	Score      float64        `json:"score,omitempty"`
	Fields     map[string]any `json:"fields,omitempty"`
}

// MetadataSearchResponse encodes outputs for OpMetadataSearch.
type MetadataSearchResponse struct {
	Candidates []MetadataCandidate `json:"candidates"`
}

// MetadataFetchRequest encodes inputs for OpMetadataFetch.
type MetadataFetchRequest struct {
	ExternalID string `json:"externalID"`
	Scheme     string `json:"scheme,omitempty"`
	MediaID    string `json:"mediaID,omitempty"`
	Locale     string `json:"locale,omitempty"`
}

// MetadataFetchResponse encodes outputs for OpMetadataFetch.
type MetadataFetchResponse struct {
	ExternalID  string                 `json:"externalID,omitempty"`
	Title       string                 `json:"title,omitempty"`
	Year        int                    `json:"year,omitempty"`
	Summary     string                 `json:"summary,omitempty"`
	ImageURL    string                 `json:"imageURL,omitempty"`
	ExternalIDs map[string]string      `json:"externalIDs,omitempty"`
	Fields      []CatalogMetadataField `json:"fields,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
}

// WriteSidecarRequest encodes inputs for OpWriteSidecar when a plugin enables
// TagWritebackSpec.SidecarWASMHook.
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

// WriteSidecarResponse encodes outputs for OpWriteSidecar. Guests may populate
// Data (raw bytes, base64-encoded in JSON) or Body (UTF-8 sidecar text)
// alongside Filename, Format, and ContentType.
type WriteSidecarResponse struct {
	Filename    string `json:"filename,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Format      string `json:"format,omitempty"`
	Data        []byte `json:"data,omitempty"`
	Body        string `json:"body,omitempty"`
}

// LibrarySetupHeader mirrors sdk.LibrarySetupHeader over the ABI v1 wire format.
type LibrarySetupHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// LibrarySetupValue mirrors sdk.LibrarySetupValue over the ABI v1 wire format.
type LibrarySetupValue struct {
	Name    string               `json:"name"`
	Value   string               `json:"value,omitempty"`
	Values  []string             `json:"values,omitempty"`
	Headers []LibrarySetupHeader `json:"headers,omitempty"`
}

// LibrarySetupInput mirrors sdk.LibrarySetupInput over the ABI v1 wire format.
type LibrarySetupInput struct {
	Folders []string            `json:"folders,omitempty"`
	Values  []LibrarySetupValue `json:"values,omitempty"`
}

// LibrarySetupRefusal mirrors sdk.LibrarySetupRefusal over the ABI v1 wire format.
type LibrarySetupRefusal struct {
	Field string `json:"field"`
	Index int    `json:"index"`
	Code  string `json:"code"`
}

// ValidateLibrarySetupRequest encodes inputs for OpValidateLibrarySetup.
type ValidateLibrarySetupRequest struct {
	TypeID string            `json:"typeID"`
	Input  LibrarySetupInput `json:"input"`
}

// ValidateLibrarySetupResponse encodes outputs for OpValidateLibrarySetup.
type ValidateLibrarySetupResponse struct {
	Refusals []LibrarySetupRefusal `json:"refusals,omitempty"`
}

// ApplyLibrarySetupRequest encodes inputs for OpApplyLibrarySetup.
type ApplyLibrarySetupRequest struct {
	LibraryID string            `json:"libraryID"`
	TypeID    string            `json:"typeID"`
	Input     LibrarySetupInput `json:"input"`
}

// ApplyLibrarySetupResponse encodes outputs for OpApplyLibrarySetup.
type ApplyLibrarySetupResponse struct {
	Refused []LibrarySetupRefusal `json:"refused,omitempty"`
}

// LiveSource mirrors sdk.LiveSource over the ABI v1 wire format.
type LiveSource struct {
	Key        string `json:"key"`
	Number     string `json:"number,omitempty"`
	Title      string `json:"title"`
	ArtworkRef string `json:"artworkRef,omitempty"`
	Locator    string `json:"locator"`
	MaxTunes   int    `json:"maxTunes,omitempty"`
}

// LiveLineupRequest encodes inputs for OpLiveLineup.
type LiveLineupRequest struct {
	LibraryID string `json:"libraryID,omitempty"`
}

// LiveLineupResponse encodes outputs for OpLiveLineup.
type LiveLineupResponse struct {
	Sources []LiveSource `json:"sources"`
}

// ScheduleWindow mirrors sdk.ScheduleWindow over the ABI v1 wire format.
type ScheduleWindow struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// ScheduleSlot mirrors sdk.ScheduleSlot over the ABI v1 wire format.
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

// LiveScheduleRequest encodes inputs for OpLiveSchedule.
type LiveScheduleRequest struct {
	LibraryID string         `json:"libraryID,omitempty"`
	Window    ScheduleWindow `json:"window"`
}

// LiveScheduleResponse encodes outputs for OpLiveSchedule.
type LiveScheduleResponse struct {
	Slots []ScheduleSlot `json:"slots"`
}

// OriginHeader mirrors sdk.OriginHeader over the ABI v1 wire format.
type OriginHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// LiveOrigin mirrors sdk.LiveOrigin over the ABI v1 wire format.
type LiveOrigin struct {
	URL           string         `json:"url,omitempty"`
	PeerBindingID string         `json:"peerBindingID,omitempty"`
	RequestTarget string         `json:"requestTarget,omitempty"`
	Headers       []OriginHeader `json:"headers,omitempty"`
}

// LiveResolveRequest encodes inputs for OpLiveResolve.
type LiveResolveRequest struct {
	LibraryID string `json:"libraryID,omitempty"`
	Locator   string `json:"locator"`
}

// LiveResolveResponse encodes outputs for OpLiveResolve.
type LiveResolveResponse struct {
	Origin LiveOrigin `json:"origin"`
}

// ScrobbleExternalID mirrors scrobble.ExternalID over the ABI v1 wire format.
type ScrobbleExternalID struct {
	Scheme string `json:"scheme"`
	Value  string `json:"value"`
}

// ScrobbleMusicMetadata mirrors scrobble.MusicMetadata over the ABI v1 wire format.
type ScrobbleMusicMetadata struct {
	Artist      string `json:"artist,omitempty"`
	Album       string `json:"album,omitempty"`
	ArtistMBID  string `json:"artistMBID,omitempty"`
	ReleaseMBID string `json:"releaseMBID,omitempty"`
}

// ScrobbleWatchedEvent mirrors scrobble.WatchedEvent over the ABI v1 wire format.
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

// ScrobbleSubmitRequest encodes inputs for OpScrobbleSubmit (matching scrobble.Adapter).
type ScrobbleSubmitRequest struct {
	Service      string               `json:"service,omitempty"`
	Event        ScrobbleWatchedEvent `json:"event"`
	Identity     ScrobbleExternalID   `json:"identity"`
	Secret       string               `json:"secret,omitempty"`
	AccountLabel string               `json:"accountLabel,omitempty"`
}

// ScrobbleSubmitResponse encodes outputs for OpScrobbleSubmit.
type ScrobbleSubmitResponse struct {
	Accepted bool   `json:"accepted"`
	Message  string `json:"message,omitempty"`
}

// ImportItemsRequest encodes inputs for OpImportItems (matching ImporterSpec).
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

// ImportedItem encodes one behavioral-state record emitted by OpImportItems.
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

// ImportItemsResponse encodes outputs for OpImportItems.
type ImportItemsResponse struct {
	Items      []ImportedItem `json:"items"`
	NextCursor string         `json:"nextCursor,omitempty"`
	Warnings   []string       `json:"warnings,omitempty"`
}
