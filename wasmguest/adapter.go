package wasmguest

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"
)

// Keep nil callbacks nil so the canonical dispatcher owns unsupported
// operations and the single-item fallback for both batch operations.
func (h Handler) canonical() WireHandler {
	a := WireHandler{
		ParseFilename: h.ParseFilename, RunAction: h.RunAction, FormatWebhook: h.FormatWebhook,
		QuerySurface: h.QuerySurface, InvokeSurfaceAction: h.InvokeSurfaceAction,
		WriteSidecar: h.WriteSidecar, ValidateLibrarySetup: h.ValidateLibrarySetup,
		ApplyLibrarySetup: h.ApplyLibrarySetup, LiveLineup: h.LiveLineup, LiveSchedule: h.LiveSchedule,
		LiveResolve: h.LiveResolve, ScrobbleSubmit: h.ScrobbleSubmit, ImportItems: h.ImportItems,
	}
	if h.ParseFilenameBatch != nil {
		a.ParseFilenameBatch = func(cfg map[string]string, in ParseFilenameBatchRequest) (WireParseFilenameBatchResponse, error) {
			out, err := h.ParseFilenameBatch(cfg, in)
			return WireParseFilenameBatchResponse{Results: out.Items}, err
		}
	}
	if h.ScoreCandidate != nil {
		a.ScoreCandidate = func(cfg map[string]string, in WireScoreCandidateRequest) (ScoreCandidateResponse, error) {
			return h.ScoreCandidate(cfg, scoreRequest(in))
		}
	}
	if h.ScoreCandidateBatch != nil {
		a.ScoreCandidateBatch = func(cfg map[string]string, in WireScoreCandidateBatchRequest) (WireScoreCandidateBatchResponse, error) {
			items := make([]ScoreCandidateRequest, len(in.Items))
			for i, item := range in.Items {
				items[i] = scoreRequest(item)
			}
			out, err := h.ScoreCandidateBatch(cfg, ScoreCandidateBatchRequest{Items: items})
			scores := make([]float64, len(out.Items))
			for i, item := range out.Items {
				scores[i] = item.Score
			}
			return WireScoreCandidateBatchResponse{Scores: scores}, err
		}
	}
	if h.HandleExtension != nil {
		a.HandleExtension = func(cfg map[string]string, in WireHandleExtensionRequest) (WireHandleExtensionResponse, error) {
			out, err := h.HandleExtension(cfg, HandleExtensionRequest{
				ParentPluginID: in.ParentPluginID, ExtensionPointID: in.ExtensionPointID,
				Operation: in.Interface, Payload: in.Input,
			})
			return WireHandleExtensionResponse{OK: err == nil, Output: out.Payload}, err
		}
	}
	if h.SubtitleSearch != nil {
		a.SubtitleSearch = h.searchSubtitles
	}
	if h.SubtitleDownload != nil {
		a.SubtitleDownload = func(cfg map[string]string, in WireSubtitleDownloadRequest) (WireSubtitleDownloadResponse, error) {
			out, err := h.SubtitleDownload(cfg, SubtitleDownloadRequest(in))
			if out.Body != "" && len(out.Data) > 0 {
				return WireSubtitleDownloadResponse{}, errors.New("wasmguest: supply either subtitle Body or Data")
			}
			return WireSubtitleDownloadResponse{Content: out.Body, ContentBase64: base64.StdEncoding.EncodeToString(out.Data), Format: out.Format}, err
		}
	}
	if h.RunScheduledTask != nil {
		a.RunScheduledTask = func(cfg map[string]string, in RunScheduledTaskRequest) (RunScheduledTaskResponse, error) {
			req := ScheduledTaskRequest{TaskID: in.ScheduleID, ScheduledAt: in.TriggeredAt}
			var payload struct {
				Manual bool `json:"manual"`
			}
			if json.Unmarshal(in.Payload, &payload) == nil {
				req.Manual = payload.Manual
			}
			out, err := h.RunScheduledTask(cfg, req)
			return RunScheduledTaskResponse{OK: err == nil, Summary: out.Summary, ItemsProcessed: out.ItemsProcessed}, err
		}
	}
	if h.OnEvent != nil {
		a.OnEvent = h.event
	}
	if h.MetadataSearch != nil {
		a.MetadataSearch = h.searchMetadata
	}
	if h.MetadataFetch != nil {
		a.MetadataFetch = h.fetchMetadata
	}
	return a
}

func scoreRequest(in WireScoreCandidateRequest) ScoreCandidateRequest {
	c := in.Candidate
	return ScoreCandidateRequest{Parsed: in.Parsed, Candidate: Candidate{
		ID: c.ID, Title: c.Title, Summary: c.Summary, Year: c.Year, Artwork: c.Artwork,
		Sequence: c.Sequence, Index: c.Index, SequencePresent: c.SequencePresent,
		IndexPresent: c.IndexPresent, Popularity: c.Popularity,
	}}
}

func (h Handler) searchSubtitles(cfg map[string]string, in WireSubtitleSearchRequest) (WireSubtitleSearchResponse, error) {
	req := SubtitleSearchRequest{OSHash: in.OSHash, ByteSize: in.ByteSize, Title: in.Title, Year: in.Year, Index: in.Index, Languages: in.Languages}
	if in.Sequence != 0 {
		req.Sequence = strconv.Itoa(in.Sequence)
	}
	out, err := h.SubtitleSearch(cfg, req)
	results := make([]SubtitleSearchResult, len(out.Results))
	for i, r := range out.Results {
		results[i] = SubtitleSearchResult{
			FileID: r.FileID, Language: r.Language, Release: r.Name, Rating: r.Score,
			Downloads: r.DownloadCount, HashMatch: r.HashMatched, SDH: r.HearingImpaired, Forced: r.Forced,
		}
	}
	return WireSubtitleSearchResponse{Results: results}, err
}

func (h Handler) event(cfg map[string]string, in WireEventRequest) (WireEventResponse, error) {
	// Only copy media details from payload. Caller IDs and time come from Core.
	raw, err := json.Marshal(in.Payload)
	if err != nil {
		return WireEventResponse{}, err
	}
	var details struct {
		Title                                  string
		Year, PositionSeconds, DurationSeconds int
		Watched                                bool
		ExternalIDs                            map[string]string
	}
	if err := json.Unmarshal(raw, &details); err != nil {
		return WireEventResponse{}, err
	}
	req := EventRequest{
		EventKind: in.Event, OccurredAt: in.OccurredAt, ProfileID: in.ProfileID, LibraryID: in.LibraryID,
		MediaID: in.MediaID, Title: details.Title, Year: details.Year, Watched: details.Watched,
		PositionSeconds: details.PositionSeconds, DurationSeconds: details.DurationSeconds, ExternalIDs: details.ExternalIDs,
	}
	if in.Event == "playback.watched" {
		req.EventKind = "media.watched"
		req.Watched = true
	}
	out, err := h.OnEvent(cfg, req)
	return WireEventResponse{OK: err == nil, Handled: out.Handled, Summary: out.Summary}, err
}

func (h Handler) searchMetadata(cfg map[string]string, in WireMetadataSearchRequest) (WireMetadataSearchResponse, error) {
	out, err := h.MetadataSearch(cfg, MetadataSearchRequest{
		Query: in.Query, Year: in.Year, MediaClass: in.MediaClass, ExternalIDs: in.ExternalIDs,
	})
	candidates := make([]WireMetadataCandidate, len(out.Candidates))
	for i, c := range out.Candidates {
		candidates[i] = WireMetadataCandidate{
			ExternalID: c.ExternalID, Title: c.Title, Year: c.Year, Summary: c.Summary,
			ImageURL: c.ArtworkURL, Score: c.Confidence,
		}
	}
	return WireMetadataSearchResponse{Candidates: candidates}, err
}

func (h Handler) fetchMetadata(cfg map[string]string, in WireMetadataFetchRequest) (WireMetadataFetchResponse, error) {
	m, err := h.MetadataFetch(cfg, MetadataFetchRequest{ExternalID: in.ExternalID, Locale: in.Locale})
	if err != nil {
		return WireMetadataFetchResponse{}, err
	}
	out := WireMetadataFetchResponse{ExternalID: in.ExternalID, Title: m.Title, Year: m.Year, Summary: m.Summary, ExternalIDs: m.ExternalIDs}
	for _, art := range m.Artwork {
		if art.URL != "" && (art.Slot == "poster" || art.Slot == "primary" || art.Slot == "") {
			out.ImageURL = art.URL
			break
		}
	}
	for _, name := range slices.Sorted(maps.Keys(m.Fields)) {
		f := MetadataFieldWrite{Name: name}
		switch v := m.Fields[name].(type) {
		case string:
			f.Type, f.Text = "text", v
		case bool:
			f.Type, f.Flag = "flag", v
		case int:
			f.Type, f.Number = "number", float64(v)
		case float64:
			f.Type, f.Number = "number", v
		case time.Time:
			f.Type, f.Date = "date", &v
		default:
			return WireMetadataFetchResponse{}, fmt.Errorf("wasmguest: unsupported metadata field %q (%T)", name, v)
		}
		out.Fields = append(out.Fields, f)
	}
	return out, nil
}

// Handler defines the optional operation callbacks for a Beamfall WASM addon.
// Unset callbacks return an unsupported-operation ABI error, except batch scan
// handlers (ParseFilenameBatch and ScoreCandidateBatch) which automatically
// fall back to looping the corresponding single-item handler when set.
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

// Run reads one ABIRequest JSON envelope from os.Stdin, dispatches it to h,
// and writes the resulting ABIResponse JSON envelope to os.Stdout.
func Run(h Handler) { WireRun(h.canonical()) }

// Dispatch adapts legacy callbacks to ABI v1.
func Dispatch(raw []byte, h Handler) []byte { return WireDispatch(raw, h.canonical()) }
