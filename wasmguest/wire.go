package wasmguest

import (
	"encoding/json"
	"time"
)

// WireHTTPRequest describes an outbound HTTP request executed by Core's outbound
// proxy on behalf of the addon. SecretHeaders maps header names to Core secret
// key names (for example, {"X-Api-Key": "api-key"}), and SecretQuery maps query
// parameter names to Core secret key names so secret values never cross into
// WASM linear memory.
type WireHTTPRequest struct {
	Method        string            `json:"method"`
	URL           string            `json:"url"`
	Headers       map[string]string `json:"headers,omitempty"`
	SecretHeaders map[string]string `json:"secretHeaders,omitempty"`
	SecretQuery   map[string]string `json:"secretQuery,omitempty"`
	Body          string            `json:"body,omitempty"`
	BodyBase64    string            `json:"bodyBase64,omitempty"`
}

// WireHTTPResponse holds the bounded HTTP response returned by Core's proxy.
type WireHTTPResponse struct {
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       string            `json:"body,omitempty"`
	BodyBase64 string            `json:"bodyBase64,omitempty"`
}

// StateGetResponse encodes the envelope returned by "state.get".
type StateGetResponse struct {
	Found bool        `json:"found"`
	Entry *StateEntry `json:"entry,omitempty"`
}

// WireExternalIDLookupRequest encodes inputs for "catalog.lookup_external_ids".
type WireExternalIDLookupRequest struct {
	ProfileID string            `json:"profileID,omitempty"`
	Queries   []ExternalIDQuery `json:"queries"`
}

// ExternalIDLookupResponse encodes outputs from "catalog.lookup_external_ids".
type ExternalIDLookupResponse struct {
	Matches map[string]string `json:"matches"`
}

// WireExtensionDescriptor describes one active child extension binding exposed
// to a parent plugin.
type WireExtensionDescriptor struct {
	PluginID         string `json:"pluginID,omitempty"`
	ChildPluginID    string `json:"childPluginID,omitempty"`
	ParentPluginID   string `json:"parentPluginID,omitempty"`
	ExtensionPointID string `json:"extensionPointID"`
	Interface        string `json:"interface"`
	InterfaceVersion string `json:"interfaceVersion"`
	Title            string `json:"title,omitempty"`
}

// WireExtensionListResult encodes outputs from "extension.list".
type WireExtensionListResult struct {
	Extensions []WireExtensionDescriptor `json:"extensions"`
}

// WireExtensionInvokeRequest encodes inputs for "extension.invoke".
type WireExtensionInvokeRequest struct {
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

// WireCatalogMediaSummary represents one Reveal-filtered catalog item returned by
// "catalog.search".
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

// WireCatalogMediaDetail represents Reveal-filtered metadata for one Media item
// returned by "catalog.get_media".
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

// CatalogMetadataField is an alias for MetadataFieldWrite matching Core's
// wasmrt.CatalogMetadataField wire representation.
type CatalogMetadataField = MetadataFieldWrite

// CatalogCollection represents a created or updated Collection returned by
// "catalog.create_collection" and "catalog.add_collection_media".
type CatalogCollection struct {
	ID        string `json:"id"`
	LibraryID string `json:"libraryID"`
	Name      string `json:"name"`
	ItemCount int    `json:"itemCount,omitempty"`
}

// WireCatalogCreateCollectionResponse encodes outputs from "catalog.create_collection".
type WireCatalogCreateCollectionResponse struct {
	Collection   *CatalogCollection `json:"collection,omitempty"`
	CollectionID string             `json:"collectionID,omitempty"`
	ID           string             `json:"id,omitempty"`
}

// WireCatalogSetArtworkRequest encodes inputs for "catalog.set_artwork".
// Image carries raw artwork bytes (base64-encoded in JSON). Locked artwork
// slots are never overwritten by Core.
type WireCatalogSetArtworkRequest struct {
	MediaID string `json:"mediaID"`
	Slot    string `json:"slot"`
	Image   []byte `json:"imageBase64"`
}

// WireCandidate mirrors sdk.Candidate over the ABI v1 wire format.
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

// WireParseFilenameBatchResponse encodes outputs for OpParseFilenameBatch.
type WireParseFilenameBatchResponse struct {
	Results []ParseFilenameResponse `json:"results"`
}

// WireScoreCandidateRequest encodes inputs for OpScoreCandidate.
type WireScoreCandidateRequest struct {
	Candidate WireCandidate `json:"candidate"`
	Parsed    ParsedMedia   `json:"parsed"`
}

// WireScoreCandidateBatchRequest encodes a batch of match scoring inputs for
// OpScoreCandidateBatch.
type WireScoreCandidateBatchRequest struct {
	Items []WireScoreCandidateRequest `json:"items"`
}

// WireScoreCandidateBatchResponse encodes outputs for OpScoreCandidateBatch.
type WireScoreCandidateBatchResponse struct {
	Scores []float64 `json:"scores"`
}

// WireHandleExtensionRequest encodes inputs for a child extension provider's
// OpHandleExtension invocation.
type WireHandleExtensionRequest struct {
	ParentPluginID   string          `json:"parentPluginID"`
	ExtensionPointID string          `json:"extensionPointID"`
	Interface        string          `json:"interface,omitempty"`
	InterfaceVersion string          `json:"interfaceVersion,omitempty"`
	Input            json.RawMessage `json:"input"`
}

// WireHandleExtensionResponse encodes outputs for OpHandleExtension.
type WireHandleExtensionResponse struct {
	OK     bool            `json:"ok"`
	Error  string          `json:"error,omitempty"`
	Output json.RawMessage `json:"output,omitempty"`
}

// WireSubtitleSearchRequest encodes inputs for OpSubtitleSearch.
type WireSubtitleSearchRequest struct {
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

// WireSubtitleSearchResponse encodes outputs for OpSubtitleSearch.
type WireSubtitleSearchResponse struct {
	Results []SubtitleSearchResult `json:"results"`
}

// WireSubtitleDownloadRequest encodes inputs for OpSubtitleDownload.
type WireSubtitleDownloadRequest struct {
	FileID string `json:"fileId"`
}

// WireSubtitleDownloadResponse encodes outputs for OpSubtitleDownload.
// Either Content (UTF-8 text) or ContentBase64 (base64-encoded UTF-8 text) may be populated.
type WireSubtitleDownloadResponse struct {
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

// WireEventRequest encodes inputs for OpOnEvent (server lifecycle and playback
// events: library.scanned, media.added, media.removed, media.updated,
// playback.started, playback.stopped, and playback.watched).
type WireEventRequest struct {
	Event      string         `json:"event"`
	OccurredAt time.Time      `json:"occurredAt"`
	MediaID    string         `json:"mediaID,omitempty"`
	LibraryID  string         `json:"libraryID,omitempty"`
	ProfileID  string         `json:"profileID,omitempty"`
	Payload    map[string]any `json:"payload,omitempty"`
}

// WireEventResponse encodes outputs for OpOnEvent.
type WireEventResponse struct {
	OK      bool   `json:"ok"`
	Handled bool   `json:"handled,omitempty"`
	Summary string `json:"summary,omitempty"`
}

// WireMetadataSearchRequest encodes inputs for OpMetadataSearch.
type WireMetadataSearchRequest struct {
	Query       string            `json:"query"`
	Year        int               `json:"year,omitempty"`
	MediaClass  string            `json:"mediaClass,omitempty"`
	ExternalIDs map[string]string `json:"externalIDs,omitempty"`
	Limit       int               `json:"limit,omitempty"`
}

// WireMetadataCandidate describes one candidate match returned by OpMetadataSearch.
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

// WireMetadataSearchResponse encodes outputs for OpMetadataSearch.
type WireMetadataSearchResponse struct {
	Candidates []WireMetadataCandidate `json:"candidates"`
}

// WireMetadataFetchRequest encodes inputs for OpMetadataFetch.
type WireMetadataFetchRequest struct {
	ExternalID string `json:"externalID"`
	Scheme     string `json:"scheme,omitempty"`
	MediaID    string `json:"mediaID,omitempty"`
	Locale     string `json:"locale,omitempty"`
}

// WireMetadataFetchResponse encodes outputs for OpMetadataFetch.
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
