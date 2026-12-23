// Package abiv1 provides the pure-stdlib portable guest SDK for Beamfall
// wasm-wasi-v1 addons (ABI v1) and the beamfall_host WASI host-call bridge.
//
// Guest modules import only this package and the Go standard library so they
// compile cleanly with GOOS=wasip1 GOARCH=wasm without external dependencies.
package abiv1

import (
	"github.com/beamfall/plugin-sdk/wasmguest"
)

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

// ABIRequest is written as a single JSON payload to the WASI module's stdin.
type ABIRequest = wasmguest.ABIRequest

// ABIResponse is written as a single JSON payload to the WASI module's stdout.
type ABIResponse = wasmguest.ABIResponse

// HostCallRequest is the JSON-RPC envelope passed to beamfall_host.host_call.
type HostCallRequest = wasmguest.HostCallRequest

// HostCallResponse is the JSON-RPC reply returned via beamfall_host.host_read.
type HostCallResponse = wasmguest.HostCallResponse

// LogRequest carries structured log records for the host "log" method.
type LogRequest = wasmguest.LogRequest

// HTTPRequest describes an outbound HTTP request executed by Core's outbound
// proxy on behalf of the addon. SecretHeaders maps header names to Core secret
// key names (for example, {"X-Api-Key": "api-key"}), and SecretQuery maps query
// parameter names to Core secret key names so secret values never cross into
// WASM linear memory.
type HTTPRequest = wasmguest.WireHTTPRequest

// HTTPResponse holds the bounded HTTP response returned by Core's proxy.
type HTTPResponse = wasmguest.WireHTTPResponse

// StateEntry holds one plugin-scoped KV JSON record stored via state.* methods.
type StateEntry = wasmguest.StateEntry

// StateGetResponse encodes the envelope returned by "state.get".
type StateGetResponse = wasmguest.StateGetResponse

// StateGetRequest encodes inputs for "state.get".
type StateGetRequest = wasmguest.StateGetRequest

// StatePutRequest encodes inputs for "state.put".
type StatePutRequest = wasmguest.StatePutRequest

// StateDeleteRequest encodes inputs for "state.delete".
type StateDeleteRequest = wasmguest.StateDeleteRequest

// StateListRequest encodes inputs for "state.list".
type StateListRequest = wasmguest.StateListRequest

// ExternalIDQuery identifies a catalog item by scheme and provider ID value
// for Reveal-filtered "catalog.lookup_external_ids" lookups.
type ExternalIDQuery = wasmguest.ExternalIDQuery

// ExternalIDLookupRequest encodes inputs for "catalog.lookup_external_ids".
type ExternalIDLookupRequest = wasmguest.WireExternalIDLookupRequest

// ExternalIDLookupResponse encodes outputs from "catalog.lookup_external_ids".
type ExternalIDLookupResponse = wasmguest.ExternalIDLookupResponse

// ExtensionDescriptor describes one active child extension binding exposed
// to a parent plugin.
type ExtensionDescriptor = wasmguest.WireExtensionDescriptor

// ExtensionListRequest encodes inputs for "extension.list".
type ExtensionListRequest = wasmguest.ExtensionListRequest

// ExtensionListResult encodes outputs from "extension.list".
type ExtensionListResult = wasmguest.WireExtensionListResult

// ExtensionInvokeRequest encodes inputs for "extension.invoke".
type ExtensionInvokeRequest = wasmguest.WireExtensionInvokeRequest

// ExtensionInvokeResponse encodes outputs from "extension.invoke".
type ExtensionInvokeResponse = wasmguest.ExtensionInvokeResponse

// CatalogSearchRequest encodes inputs for "catalog.search".
type CatalogSearchRequest = wasmguest.CatalogSearchRequest

// CatalogMediaSummary represents one Reveal-filtered catalog item returned by
// "catalog.search".
type CatalogMediaSummary = wasmguest.WireCatalogMediaSummary

// CatalogGetMediaRequest encodes inputs for "catalog.get_media".
type CatalogGetMediaRequest = wasmguest.CatalogGetMediaRequest

// CatalogMediaDetail represents Reveal-filtered metadata for one Media item
// returned by "catalog.get_media".
type CatalogMediaDetail = wasmguest.WireCatalogMediaDetail

// MetadataFieldWrite describes one typed field edit for
// "catalog.write_metadata". Type is one of "text", "url", "number", "flag",
// or "date", matching Core's FieldTypes vocabulary; the value field matching
// Type is used. User-locked fields are never overwritten by Core.
type MetadataFieldWrite = wasmguest.MetadataFieldWrite

// CatalogMetadataField is an alias for MetadataFieldWrite matching Core's
// wasmrt.CatalogMetadataField wire representation.
type CatalogMetadataField = wasmguest.CatalogMetadataField

// CatalogWriteMetadataRequest encodes inputs for "catalog.write_metadata".
type CatalogWriteMetadataRequest = wasmguest.CatalogWriteMetadataRequest

// CatalogCreateCollectionRequest encodes inputs for "catalog.create_collection".
type CatalogCreateCollectionRequest = wasmguest.CatalogCreateCollectionRequest

// CatalogCollection represents a created or updated Collection returned by
// "catalog.create_collection" and "catalog.add_collection_media".
type CatalogCollection = wasmguest.CatalogCollection

// CatalogCreateCollectionResponse encodes outputs from "catalog.create_collection".
type CatalogCreateCollectionResponse = wasmguest.WireCatalogCreateCollectionResponse

// CatalogAddCollectionMediaRequest encodes inputs for "catalog.add_collection_media".
type CatalogAddCollectionMediaRequest = wasmguest.CatalogAddCollectionMediaRequest

// CatalogSetArtworkRequest encodes inputs for "catalog.set_artwork".
// Image carries raw artwork bytes (base64-encoded in JSON). Locked artwork
// slots are never overwritten by Core.
type CatalogSetArtworkRequest = wasmguest.WireCatalogSetArtworkRequest

// MarkerWrite describes one detected timeline point or range marker written
// via "catalog.write_markers". EndSeconds is nil for point markers and must
// exceed StartSeconds for range markers. Manual user markers always win in Core
// and are never overwritten by plugin-detected markers.
type MarkerWrite = wasmguest.MarkerWrite

// CatalogWriteMarkersRequest encodes inputs for "catalog.write_markers".
type CatalogWriteMarkersRequest = wasmguest.CatalogWriteMarkersRequest

// PlaybackReadStateRequest encodes inputs for "playback.read_state".
type PlaybackReadStateRequest = wasmguest.PlaybackReadStateRequest

// PlaybackState carries one Profile's playback progress and watched state for
// a visible Media item returned by "playback.read_state".
type PlaybackState = wasmguest.PlaybackState

// PlaybackSetWatchedRequest encodes inputs for "playback.set_watched".
type PlaybackSetWatchedRequest = wasmguest.PlaybackSetWatchedRequest

// CallerContext carries server-verified acting Profile and privilege facts
// stamped by Core before dispatching Viewer surface requests.
type CallerContext = wasmguest.CallerContext

// FilterOption defines one selectable filter pill returned on a Viewer surface.
type FilterOption = wasmguest.FilterOption

// MetaField displays one bounded plain-text key/value badge on a surface card.
type MetaField = wasmguest.MetaField

// ItemAction renders one host-managed interactive button on a surface card or header.
type ItemAction = wasmguest.ItemAction

// HeaderToggle renders one host-managed toggle control in a surface header.
type HeaderToggle = wasmguest.HeaderToggle

// SurfaceItem represents one plain-text card rendered by the host UI.
type SurfaceItem = wasmguest.SurfaceItem

// ParseProbe mirrors sdk.ParseProbe over the ABI v1 wire format.
type ParseProbe = wasmguest.ParseProbe

// ParsedMedia mirrors sdk.ParsedMedia over the ABI v1 wire format.
type ParsedMedia = wasmguest.ParsedMedia

// Candidate mirrors sdk.Candidate over the ABI v1 wire format.
type Candidate = wasmguest.WireCandidate

// ParseContext mirrors sdk.ParseContext over the ABI v1 wire format.
type ParseContext = wasmguest.ParseContext

// ParsedTextField mirrors sdk.ParsedTextField over the ABI v1 wire format.
type ParsedTextField = wasmguest.ParsedTextField

// ParsedField mirrors sdk.ParsedField over the ABI v1 wire format.
// Exactly one of Text and Date carries the value.
type ParsedField = wasmguest.ParsedField

// ParseFilenameRequest encodes inputs for OpParseFilename.
type ParseFilenameRequest = wasmguest.ParseFilenameRequest

// ParseFilenameResponse encodes outputs for OpParseFilename.
type ParseFilenameResponse = wasmguest.ParseFilenameResponse

// ParseFilenameBatchRequest encodes a batch of filename parse inputs for
// OpParseFilenameBatch.
type ParseFilenameBatchRequest = wasmguest.ParseFilenameBatchRequest

// ParseFilenameBatchResponse encodes outputs for OpParseFilenameBatch.
type ParseFilenameBatchResponse = wasmguest.WireParseFilenameBatchResponse

// ScoreCandidateRequest encodes inputs for OpScoreCandidate.
type ScoreCandidateRequest = wasmguest.WireScoreCandidateRequest

// ScoreCandidateResponse encodes outputs for OpScoreCandidate.
type ScoreCandidateResponse = wasmguest.ScoreCandidateResponse

// ScoreCandidateBatchRequest encodes a batch of match scoring inputs for
// OpScoreCandidateBatch.
type ScoreCandidateBatchRequest = wasmguest.WireScoreCandidateBatchRequest

// ScoreCandidateBatchResponse encodes outputs for OpScoreCandidateBatch.
type ScoreCandidateBatchResponse = wasmguest.WireScoreCandidateBatchResponse

// RunActionRequest encodes inputs for OpRunAction.
type RunActionRequest = wasmguest.RunActionRequest

// RunActionResponse encodes outputs for OpRunAction.
type RunActionResponse = wasmguest.RunActionResponse

// FormatWebhookRequest encodes inputs for OpFormatWebhook.
type FormatWebhookRequest = wasmguest.FormatWebhookRequest

// FormatWebhookResponse encodes outputs for OpFormatWebhook. Delivery URL and
// HTTP method remain owned by the Core host.
type FormatWebhookResponse = wasmguest.FormatWebhookResponse

// SurfaceQueryRequest encodes inputs for OpSurfaceQuery.
// MediaID and EntityID are populated for contextual entity-detail surfaces.
type SurfaceQueryRequest = wasmguest.SurfaceQueryRequest

// SurfaceQueryResponse encodes host-sanitized surface state for OpSurfaceQuery.
type SurfaceQueryResponse = wasmguest.SurfaceQueryResponse

// SurfaceActionRequest encodes inputs for OpSurfaceAction.
// MediaID and EntityID are populated for contextual entity-detail surfaces.
type SurfaceActionRequest = wasmguest.SurfaceActionRequest

// SurfaceActionResponse encodes outputs for OpSurfaceAction.
type SurfaceActionResponse = wasmguest.SurfaceActionResponse

// HandleExtensionRequest encodes inputs for a child extension provider's
// OpHandleExtension invocation.
type HandleExtensionRequest = wasmguest.WireHandleExtensionRequest

// HandleExtensionResponse encodes outputs for OpHandleExtension.
type HandleExtensionResponse = wasmguest.WireHandleExtensionResponse

// SubtitleSearchRequest encodes inputs for OpSubtitleSearch.
type SubtitleSearchRequest = wasmguest.WireSubtitleSearchRequest

// SubtitleSearchResult describes one candidate subtitle file returned by
// OpSubtitleSearch.
type SubtitleSearchResult = wasmguest.SubtitleSearchResult

// SubtitleSearchResponse encodes outputs for OpSubtitleSearch.
type SubtitleSearchResponse = wasmguest.WireSubtitleSearchResponse

// SubtitleDownloadRequest encodes inputs for OpSubtitleDownload.
type SubtitleDownloadRequest = wasmguest.WireSubtitleDownloadRequest

// SubtitleDownloadResponse encodes outputs for OpSubtitleDownload.
// Either Content (UTF-8 text) or ContentBase64 (base64-encoded UTF-8 text) may be populated.
type SubtitleDownloadResponse = wasmguest.WireSubtitleDownloadResponse

// RunScheduledTaskRequest encodes inputs for OpRunScheduledTask.
type RunScheduledTaskRequest = wasmguest.RunScheduledTaskRequest

// RunScheduledTaskResponse encodes outputs for OpRunScheduledTask.
type RunScheduledTaskResponse = wasmguest.RunScheduledTaskResponse

// EventRequest encodes inputs for OpOnEvent (server lifecycle and playback
// events: library.scanned, media.added, media.removed, media.updated,
// playback.started, playback.stopped, and playback.watched).
type EventRequest = wasmguest.WireEventRequest

// EventResponse encodes outputs for OpOnEvent.
type EventResponse = wasmguest.WireEventResponse

// MetadataSearchRequest encodes inputs for OpMetadataSearch.
type MetadataSearchRequest = wasmguest.WireMetadataSearchRequest

// MetadataCandidate describes one candidate match returned by OpMetadataSearch.
type MetadataCandidate = wasmguest.WireMetadataCandidate

// MetadataSearchResponse encodes outputs for OpMetadataSearch.
type MetadataSearchResponse = wasmguest.WireMetadataSearchResponse

// MetadataFetchRequest encodes inputs for OpMetadataFetch.
type MetadataFetchRequest = wasmguest.WireMetadataFetchRequest

// MetadataFetchResponse encodes outputs for OpMetadataFetch.
type MetadataFetchResponse = wasmguest.WireMetadataFetchResponse

// WriteSidecarRequest encodes inputs for OpWriteSidecar when a plugin enables
// TagWritebackSpec.SidecarWASMHook.
type WriteSidecarRequest = wasmguest.WriteSidecarRequest

// WriteSidecarResponse encodes outputs for OpWriteSidecar. Guests may populate
// Data (raw bytes, base64-encoded in JSON) or Body (UTF-8 sidecar text)
// alongside Filename, Format, and ContentType.
type WriteSidecarResponse = wasmguest.WriteSidecarResponse

// LibrarySetupHeader mirrors sdk.LibrarySetupHeader over the ABI v1 wire format.
type LibrarySetupHeader = wasmguest.LibrarySetupHeader

// LibrarySetupValue mirrors sdk.LibrarySetupValue over the ABI v1 wire format.
type LibrarySetupValue = wasmguest.LibrarySetupValue

// LibrarySetupInput mirrors sdk.LibrarySetupInput over the ABI v1 wire format.
type LibrarySetupInput = wasmguest.LibrarySetupInput

// LibrarySetupRefusal mirrors sdk.LibrarySetupRefusal over the ABI v1 wire format.
type LibrarySetupRefusal = wasmguest.LibrarySetupRefusal

// ValidateLibrarySetupRequest encodes inputs for OpValidateLibrarySetup.
type ValidateLibrarySetupRequest = wasmguest.ValidateLibrarySetupRequest

// ValidateLibrarySetupResponse encodes outputs for OpValidateLibrarySetup.
type ValidateLibrarySetupResponse = wasmguest.ValidateLibrarySetupResponse

// ApplyLibrarySetupRequest encodes inputs for OpApplyLibrarySetup.
type ApplyLibrarySetupRequest = wasmguest.ApplyLibrarySetupRequest

// ApplyLibrarySetupResponse encodes outputs for OpApplyLibrarySetup.
type ApplyLibrarySetupResponse = wasmguest.ApplyLibrarySetupResponse

// LiveSource mirrors sdk.LiveSource over the ABI v1 wire format.
type LiveSource = wasmguest.LiveSource

// LiveLineupRequest encodes inputs for OpLiveLineup.
type LiveLineupRequest = wasmguest.LiveLineupRequest

// LiveLineupResponse encodes outputs for OpLiveLineup.
type LiveLineupResponse = wasmguest.LiveLineupResponse

// ScheduleWindow mirrors sdk.ScheduleWindow over the ABI v1 wire format.
type ScheduleWindow = wasmguest.ScheduleWindow

// ScheduleSlot mirrors sdk.ScheduleSlot over the ABI v1 wire format.
type ScheduleSlot = wasmguest.ScheduleSlot

// LiveScheduleRequest encodes inputs for OpLiveSchedule.
type LiveScheduleRequest = wasmguest.LiveScheduleRequest

// LiveScheduleResponse encodes outputs for OpLiveSchedule.
type LiveScheduleResponse = wasmguest.LiveScheduleResponse

// OriginHeader mirrors sdk.OriginHeader over the ABI v1 wire format.
type OriginHeader = wasmguest.OriginHeader

// LiveOrigin mirrors sdk.LiveOrigin over the ABI v1 wire format.
type LiveOrigin = wasmguest.LiveOrigin

// LiveResolveRequest encodes inputs for OpLiveResolve.
type LiveResolveRequest = wasmguest.LiveResolveRequest

// LiveResolveResponse encodes outputs for OpLiveResolve.
type LiveResolveResponse = wasmguest.LiveResolveResponse

// ScrobbleExternalID mirrors scrobble.ExternalID over the ABI v1 wire format.
type ScrobbleExternalID = wasmguest.ScrobbleExternalID

// ScrobbleMusicMetadata mirrors scrobble.MusicMetadata over the ABI v1 wire format.
type ScrobbleMusicMetadata = wasmguest.ScrobbleMusicMetadata

// ScrobbleWatchedEvent mirrors scrobble.WatchedEvent over the ABI v1 wire format.
type ScrobbleWatchedEvent = wasmguest.ScrobbleWatchedEvent

// ScrobbleSubmitRequest encodes inputs for OpScrobbleSubmit (matching scrobble.Adapter).
type ScrobbleSubmitRequest = wasmguest.ScrobbleSubmitRequest

// ScrobbleSubmitResponse encodes outputs for OpScrobbleSubmit.
type ScrobbleSubmitResponse = wasmguest.ScrobbleSubmitResponse

// ImportItemsRequest encodes inputs for OpImportItems (matching ImporterSpec).
type ImportItemsRequest = wasmguest.ImportItemsRequest

// ImportedItem encodes one behavioral-state record emitted by OpImportItems.
type ImportedItem = wasmguest.ImportedItem

// ImportItemsResponse encodes outputs for OpImportItems.
type ImportItemsResponse = wasmguest.ImportItemsResponse
