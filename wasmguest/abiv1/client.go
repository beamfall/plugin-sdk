package abiv1

import (
	"encoding/json"

	"github.com/beamfall/plugin-sdk/wasmguest"
)

// Handler defines the optional operation callbacks for a Beamfall WASM addon.
// Unset callbacks return an unsupported-operation ABI error, except batch scan
// handlers (ParseFilenameBatch and ScoreCandidateBatch) which automatically
// fall back to looping the corresponding single-item handler when set.
type Handler = wasmguest.WireHandler

// Run reads one ABIRequest JSON envelope from os.Stdin, dispatches it to h,
// and writes the resulting ABIResponse JSON envelope to os.Stdout.
func Run(h Handler) {
	wasmguest.WireRun(h)
}

// Dispatch decodes one raw ABIRequest JSON payload, invokes the matching
// callback on h, and returns the encoded ABIResponse JSON payload.
func Dispatch(raw []byte, h Handler) []byte {
	return wasmguest.WireDispatch(raw, h)
}

// Log emits a structured log event through the beamfall_host "log" RPC.
func Log(level, message string, fields map[string]any) error {
	return wasmguest.Log(level, message, fields)
}

// HTTPRequestCall performs an outbound HTTP request through Core's SSRF-hardened
// outbound proxy for an operator-approved public HTTPS or LAN origin, injecting
// any declared SecretHeaders or SecretQuery secrets inside Core before dialing.
func HTTPRequestCall(req HTTPRequest) (HTTPResponse, error) {
	return wasmguest.WireHTTPRequestCall(req)
}

// StateGet reads a plugin-scoped KV JSON entry by key ("state.get").
// Returns (nil, nil) when the key does not exist.
func StateGet(key string) (*StateEntry, error) {
	return wasmguest.StateGet(key)
}

// StatePut creates or replaces a plugin-scoped JSON KV entry ("state.put").
func StatePut(key string, value json.RawMessage) error {
	return wasmguest.StatePut(key, value)
}

// StateDelete removes a plugin-scoped KV entry by key ("state.delete").
func StateDelete(key string) error {
	return wasmguest.StateDelete(key)
}

// StateList lists plugin-scoped KV entries matching prefix up to limit ("state.list").
func StateList(prefix string, limit int) ([]StateEntry, error) {
	return wasmguest.StateList(prefix, limit)
}

// LookupExternalIDs resolves external catalog identifiers against Core Libraries
// visible under the plugin's grant and the acting profile's Reveal scope
// ("catalog.lookup_external_ids").
func LookupExternalIDs(profileID string, queries []ExternalIDQuery) (map[string]string, error) {
	return wasmguest.LookupExternalIDs(profileID, queries)
}

// ListExtensions discovers active child extensions bound to extensionPointID
// (or all active bindings for the calling parent plugin when extensionPointID is
// empty) via "extension.list".
func ListExtensions(extensionPointID string) ([]ExtensionDescriptor, error) {
	return wasmguest.WireListExtensions(extensionPointID)
}

// InvokeExtension brokers a Core-mediated call into an active bound child
// extension provider via "extension.invoke".
func InvokeExtension(childPluginID, extensionPointID, iface string, input json.RawMessage) (json.RawMessage, error) {
	return wasmguest.InvokeExtension(childPluginID, extensionPointID, iface, input)
}

// CatalogSearch searches Reveal-filtered catalog items visible under the
// plugin's approved read-catalog grant ("catalog.search").
func CatalogSearch(query, libraryID, profileID string, limit int) ([]CatalogMediaSummary, error) {
	return wasmguest.WireCatalogSearch(query, libraryID, profileID, limit)
}

// CatalogGetMedia fetches Reveal-filtered metadata for one Media item
// ("catalog.get_media"). Returns (nil, nil) when the item is missing or hidden
// by the acting profile's Reveal scope.
func CatalogGetMedia(mediaID, profileID string) (*CatalogMediaDetail, error) {
	return wasmguest.WireCatalogGetMedia(mediaID, profileID)
}

// CatalogWriteMetadata applies undoable typed metadata field edits on one
// visible Media item ("catalog.write_metadata", requires write-metadata).
// Core enforces Reveal scope and never overwrites user-locked fields.
func CatalogWriteMetadata(mediaID string, fields []MetadataFieldWrite) error {
	return wasmguest.CatalogWriteMetadata(mediaID, fields)
}

// CatalogCreateCollection creates a collection in a visible Library and
// returns its assigned collectionID ("catalog.create_collection", requires
// write-collections).
func CatalogCreateCollection(libraryID, name, description string) (string, error) {
	return wasmguest.CatalogCreateCollection(libraryID, name, description)
}

// CatalogAddCollectionMedia appends visible Media items to an existing
// collection in the same Library ("catalog.add_collection_media", requires
// write-collections).
func CatalogAddCollectionMedia(collectionID string, mediaIDs []string) error {
	return wasmguest.CatalogAddCollectionMedia(collectionID, mediaIDs)
}

// CatalogSetArtwork imports artwork bytes into a named slot on a visible Media
// item ("catalog.set_artwork", requires write-artwork). Locked artwork slots
// are never replaced by Core.
func CatalogSetArtwork(mediaID, slot string, image []byte) error {
	return wasmguest.CatalogSetArtwork(mediaID, slot, image)
}

// CatalogWriteMarkers persists plugin-detected timeline point or range markers
// on a visible Media item ("catalog.write_markers", requires write-markers).
// Manual user markers always win in Core and are never overwritten.
func CatalogWriteMarkers(mediaID, method string, markers []MarkerWrite) error {
	return wasmguest.CatalogWriteMarkers(mediaID, method, markers)
}

// PlaybackReadState reads one Profile's playback progress and watched state
// for a visible Media item ("playback.read_state", requires
// read-playback-state). Returns (nil, nil) when no playback state is returned.
func PlaybackReadState(profileID, mediaID string) (*PlaybackState, error) {
	return wasmguest.PlaybackReadState(profileID, mediaID)
}

// PlaybackSetWatched marks one visible Media item watched or unwatched for one
// approved Profile ("playback.set_watched", requires write-watch-state).
func PlaybackSetWatched(profileID, mediaID string, watched bool) error {
	return wasmguest.PlaybackSetWatched(profileID, mediaID, watched)
}
