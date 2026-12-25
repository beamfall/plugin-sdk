package wasmguest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

const (
	maxABIInputBytes = 16 << 20 // 16 MiB defensive stdin cap
	maxBatchItems    = 4096
)

// WireHandler defines the optional operation callbacks for a Beamfall WASM addon.
// Unset callbacks return an unsupported-operation ABI error, except batch scan
// handlers (ParseFilenameBatch and ScoreCandidateBatch) which automatically
// fall back to looping the corresponding single-item handler when set.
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

// WireRun reads one ABIRequest JSON envelope from os.Stdin, dispatches it to h,
// and writes the resulting ABIResponse JSON envelope to os.Stdout.
func WireRun(h WireHandler) {
	_ = runIO(os.Stdin, os.Stdout, h)
}

func runIO(r io.Reader, w io.Writer, h WireHandler) error {
	raw, err := io.ReadAll(io.LimitReader(r, maxABIInputBytes+1))
	if err != nil {
		resp := encodeErrResponse(fmt.Sprintf("read stdin: %v", err))
		_, _ = w.Write(append(resp, '\n'))
		return err
	}
	if len(raw) > maxABIInputBytes {
		err = fmt.Errorf("input exceeds %d-byte limit", maxABIInputBytes)
		resp := encodeErrResponse(err.Error())
		_, _ = w.Write(append(resp, '\n'))
		return err
	}
	out := WireDispatch(raw, h)
	_, writeErr := w.Write(append(out, '\n'))
	return writeErr
}

// WireDispatch decodes one raw ABIRequest JSON payload, invokes the matching
// callback on h, and returns the encoded ABIResponse JSON payload.
func WireDispatch(raw []byte, h WireHandler) []byte {
	var req ABIRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return encodeErrResponse(fmt.Sprintf("decode request: %v", err))
	}
	if req.ABIVersion != ABIVersion {
		return encodeErrResponse(fmt.Sprintf("unsupported abiVersion %d (want %d)", req.ABIVersion, ABIVersion))
	}
	cfg := req.Config
	if cfg == nil {
		cfg = map[string]string{}
	}

	switch req.Operation {
	case OpParseFilename:
		if h.ParseFilename == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in ParseFilenameRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.ParseFilename(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpParseFilenameBatch:
		if h.ParseFilenameBatch == nil && h.ParseFilename == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		if err := checkBatchItemsLimit(req.Payload, maxBatchItems); err != nil {
			return encodeErrResponse(err.Error())
		}
		var in ParseFilenameBatchRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		if len(in.Items) > maxBatchItems {
			return encodeErrResponse(fmt.Sprintf("batch exceeds %d-item limit", maxBatchItems))
		}
		if h.ParseFilenameBatch != nil {
			out, err := h.ParseFilenameBatch(cfg, in)
			if err != nil {
				return encodeErrResponse(err.Error())
			}
			return encodeOKResponse(out)
		}
		items := make([]ParseFilenameResponse, len(in.Items))
		for i, item := range in.Items {
			res, err := h.ParseFilename(cfg, item)
			if err != nil {
				return encodeErrResponse(err.Error())
			}
			items[i] = res
		}
		return encodeOKResponse(WireParseFilenameBatchResponse{Results: items})

	case OpScoreCandidate:
		if h.ScoreCandidate == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in WireScoreCandidateRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.ScoreCandidate(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		if math.IsNaN(out.Score) || math.IsInf(out.Score, 0) {
			return encodeErrResponse("score must be a finite number")
		}
		return encodeOKResponse(out)

	case OpScoreCandidateBatch:
		if h.ScoreCandidateBatch == nil && h.ScoreCandidate == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		if err := checkBatchItemsLimit(req.Payload, maxBatchItems); err != nil {
			return encodeErrResponse(err.Error())
		}
		var in WireScoreCandidateBatchRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		if len(in.Items) > maxBatchItems {
			return encodeErrResponse(fmt.Sprintf("batch exceeds %d-item limit", maxBatchItems))
		}
		if h.ScoreCandidateBatch != nil {
			out, err := h.ScoreCandidateBatch(cfg, in)
			if err != nil {
				return encodeErrResponse(err.Error())
			}
			for _, score := range out.Scores {
				if math.IsNaN(score) || math.IsInf(score, 0) {
					return encodeErrResponse("score must be a finite number")
				}
			}
			return encodeOKResponse(out)
		}
		scores := make([]float64, len(in.Items))
		for i, item := range in.Items {
			res, err := h.ScoreCandidate(cfg, item)
			if err != nil {
				return encodeErrResponse(err.Error())
			}
			if math.IsNaN(res.Score) || math.IsInf(res.Score, 0) {
				return encodeErrResponse("score must be a finite number")
			}
			scores[i] = res.Score
		}
		return encodeOKResponse(WireScoreCandidateBatchResponse{Scores: scores})

	case OpRunAction:
		if h.RunAction == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in RunActionRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.RunAction(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpFormatWebhook:
		if h.FormatWebhook == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in FormatWebhookRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.FormatWebhook(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpSurfaceQuery:
		if h.QuerySurface == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in SurfaceQueryRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.QuerySurface(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpSurfaceAction:
		if h.InvokeSurfaceAction == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in SurfaceActionRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.InvokeSurfaceAction(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpHandleExtension:
		if h.HandleExtension == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in WireHandleExtensionRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.HandleExtension(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpSubtitleSearch:
		if h.SubtitleSearch == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in WireSubtitleSearchRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.SubtitleSearch(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		for _, item := range out.Results {
			if math.IsNaN(item.Rating) || math.IsInf(item.Rating, 0) {
				return encodeErrResponse("subtitle rating must be a finite number")
			}
		}
		return encodeOKResponse(out)

	case OpSubtitleDownload:
		if h.SubtitleDownload == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in WireSubtitleDownloadRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.SubtitleDownload(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpRunScheduledTask:
		if h.RunScheduledTask == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in RunScheduledTaskRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.RunScheduledTask(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpOnEvent:
		if h.OnEvent == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in WireEventRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.OnEvent(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpMetadataSearch:
		if h.MetadataSearch == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in WireMetadataSearchRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.MetadataSearch(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		for _, cand := range out.Candidates {
			if math.IsNaN(cand.Score) || math.IsInf(cand.Score, 0) {
				return encodeErrResponse("metadata candidate score must be a finite number")
			}
		}
		return encodeOKResponse(out)

	case OpMetadataFetch:
		if h.MetadataFetch == nil {
			return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
		}
		var in WireMetadataFetchRequest
		if err := decodePayload(req.Operation, req.Payload, &in); err != nil {
			return encodeErrResponse(err.Error())
		}
		out, err := h.MetadataFetch(cfg, in)
		if err != nil {
			return encodeErrResponse(err.Error())
		}
		return encodeOKResponse(out)

	case OpWriteSidecar:
		return dispatchTyped(req.Operation, req.Payload, cfg, h.WriteSidecar)

	case OpValidateLibrarySetup:
		return dispatchTyped(req.Operation, req.Payload, cfg, h.ValidateLibrarySetup)

	case OpApplyLibrarySetup:
		return dispatchTyped(req.Operation, req.Payload, cfg, h.ApplyLibrarySetup)

	case OpLiveLineup:
		return dispatchTyped(req.Operation, req.Payload, cfg, h.LiveLineup)

	case OpLiveSchedule:
		return dispatchTyped(req.Operation, req.Payload, cfg, h.LiveSchedule)

	case OpLiveResolve:
		return dispatchTyped(req.Operation, req.Payload, cfg, h.LiveResolve)

	case OpScrobbleSubmit:
		return dispatchTyped(req.Operation, req.Payload, cfg, h.ScrobbleSubmit)

	case OpImportItems:
		return dispatchTyped(req.Operation, req.Payload, cfg, h.ImportItems)

	default:
		return encodeErrResponse(fmt.Sprintf("unsupported operation %q", req.Operation))
	}
}

func dispatchTyped[Req, Resp any](op string, payload json.RawMessage, cfg map[string]string, fn func(map[string]string, Req) (Resp, error)) []byte {
	if fn == nil {
		return encodeErrResponse(fmt.Sprintf("unsupported operation %q", op))
	}
	var in Req
	if err := decodePayload(op, payload, &in); err != nil {
		return encodeErrResponse(err.Error())
	}
	out, err := fn(cfg, in)
	if err != nil {
		return encodeErrResponse(err.Error())
	}
	return encodeOKResponse(out)
}

// checkBatchItemsLimit streams raw JSON payload tokens to count top-level
// "items" array elements (case-insensitively, matching encoding/json) and
// aborts immediately once the count exceeds limit, before decodePayload can
// allocate the full slice of structs. Syntax errors or non-object payloads
// return nil so decodePayload produces the standard decode error.
func checkBatchItemsLimit(raw json.RawMessage, limit int) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil
	}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil
		}
		if !strings.EqualFold(key, "items") {
			if err := skipJSONValue(dec); err != nil {
				return nil
			}
			continue
		}
		valTok, err := dec.Token()
		if err != nil {
			return nil
		}
		if d, ok := valTok.(json.Delim); ok && d == '[' {
			count := 0
			for dec.More() {
				count++
				if count > limit {
					return fmt.Errorf("batch exceeds %d-item limit", limit)
				}
				if err := skipJSONValue(dec); err != nil {
					return nil
				}
			}
			if _, err := dec.Token(); err != nil {
				return nil
			}
			continue
		}
		if err := skipJSONValueFrom(dec, valTok); err != nil {
			return nil
		}
	}
	return nil
}

func skipJSONValue(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	return skipJSONValueFrom(dec, tok)
}

func skipJSONValueFrom(dec *json.Decoder, tok json.Token) error {
	delim, ok := tok.(json.Delim)
	if !ok || (delim != '{' && delim != '[') {
		return nil
	}
	depth := 1
	for depth > 0 {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		if d, ok := t.(json.Delim); ok {
			switch d {
			case '{', '[':
				depth++
			case '}', ']':
				depth--
			}
		}
	}
	return nil
}

func decodePayload(op string, raw json.RawMessage, dst any) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return fmt.Errorf("decode %s payload: payload is required", op)
	}
	if err := json.Unmarshal(trimmed, dst); err != nil {
		return fmt.Errorf("decode %s payload: %w", op, err)
	}
	return nil
}

func encodeOKResponse(data any) []byte {
	payload, err := json.Marshal(data)
	if err != nil {
		return encodeErrResponse(fmt.Sprintf("encode response data: %v", err))
	}
	raw, err := json.Marshal(ABIResponse{OK: true, Data: payload})
	if err != nil {
		return encodeErrResponse(fmt.Sprintf("encode response: %v", err))
	}
	return raw
}

func encodeErrResponse(msg string) []byte {
	if msg == "" {
		msg = "unknown error"
	}
	raw, err := json.Marshal(ABIResponse{OK: false, Error: msg})
	if err != nil {
		return []byte(`{"ok":false,"error":"encode error response failed"}`)
	}
	return raw
}

// Log emits a structured log event through the beamfall_host "log" RPC.
func Log(level, message string, fields map[string]any) error {
	trimmedLevel := strings.TrimSpace(level)
	if trimmedLevel == "" {
		trimmedLevel = "info"
	}
	_, err := callHostRaw(MethodLog, LogRequest{
		Level:   trimmedLevel,
		Message: message,
		Fields:  fields,
	})
	return err
}

// WireHTTPRequestCall performs an outbound HTTP request through Core's SSRF-hardened
// outbound proxy for an operator-approved public HTTPS or LAN origin, injecting
// any declared SecretHeaders or SecretQuery secrets inside Core before dialing.
func WireHTTPRequestCall(req WireHTTPRequest) (WireHTTPResponse, error) {
	if strings.TrimSpace(req.URL) == "" {
		return WireHTTPResponse{}, errors.New("wasmguest: http.request URL is required")
	}
	if strings.TrimSpace(req.Method) == "" {
		req.Method = "GET"
	}
	var resp WireHTTPResponse
	if err := callHost(MethodHTTPRequest, req, &resp); err != nil {
		return WireHTTPResponse{}, err
	}
	return resp, nil
}

// StateGet reads a plugin-scoped KV JSON entry by key ("state.get").
// Returns (nil, nil) when the key does not exist.
func StateGet(key string) (*StateEntry, error) {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return nil, errors.New("wasmguest: state.get key is required")
	}
	data, err := callHostRaw(MethodStateGet, StateGetRequest{Key: trimmed})
	if err != nil {
		return nil, err
	}
	trimmedData := bytes.TrimSpace(data)
	if len(trimmedData) == 0 || bytes.Equal(trimmedData, []byte("null")) {
		return nil, nil
	}
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(trimmedData, &rawMap); err != nil {
		return nil, fmt.Errorf("wasmguest: decode state.get response: %w", err)
	}
	if foundRaw, hasFound := rawMap["found"]; hasFound {
		var found bool
		if err := json.Unmarshal(foundRaw, &found); err != nil {
			return nil, fmt.Errorf("wasmguest: decode state.get response: %w", err)
		}
		if !found {
			return nil, nil
		}
		entryRaw, hasEntry := rawMap["entry"]
		if !hasEntry || len(bytes.TrimSpace(entryRaw)) == 0 || bytes.Equal(bytes.TrimSpace(entryRaw), []byte("null")) {
			return nil, nil
		}
		var entry StateEntry
		if err := json.Unmarshal(entryRaw, &entry); err != nil {
			return nil, fmt.Errorf("wasmguest: decode state.get response: %w", err)
		}
		return &entry, nil
	}
	var entry StateEntry
	if err := json.Unmarshal(trimmedData, &entry); err != nil {
		return nil, fmt.Errorf("wasmguest: decode state.get response: %w", err)
	}
	return &entry, nil
}

// StatePut creates or replaces a plugin-scoped JSON KV entry ("state.put").
func StatePut(key string, value json.RawMessage) error {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return errors.New("wasmguest: state.put key is required")
	}
	if len(bytes.TrimSpace(value)) == 0 || !json.Valid(value) {
		return errors.New("wasmguest: state.put value must be valid non-empty JSON")
	}
	_, err := callHostRaw(MethodStatePut, StatePutRequest{
		Key:   trimmed,
		Value: value,
	})
	return err
}

// StateDelete removes a plugin-scoped KV entry by key ("state.delete").
func StateDelete(key string) error {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return errors.New("wasmguest: state.delete key is required")
	}
	_, err := callHostRaw(MethodStateDelete, StateDeleteRequest{Key: trimmed})
	return err
}

// StateList lists plugin-scoped KV entries matching prefix up to limit ("state.list").
func StateList(prefix string, limit int) ([]StateEntry, error) {
	if limit < 0 {
		return nil, errors.New("wasmguest: state.list limit must be non-negative")
	}
	data, err := callHostRaw(MethodStateList, StateListRequest{
		Prefix: strings.TrimSpace(prefix),
		Limit:  limit,
	})
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	if trimmed[0] == '{' {
		var wrapped struct {
			Entries []StateEntry `json:"entries"`
		}
		if err := json.Unmarshal(trimmed, &wrapped); err != nil {
			return nil, fmt.Errorf("wasmguest: decode state.list response: %w", err)
		}
		return wrapped.Entries, nil
	}
	var entries []StateEntry
	if err := json.Unmarshal(trimmed, &entries); err != nil {
		return nil, fmt.Errorf("wasmguest: decode state.list response: %w", err)
	}
	return entries, nil
}

// LookupExternalIDs resolves external catalog identifiers against Core Libraries
// visible under the plugin's grant and the acting profile's Reveal scope
// ("catalog.lookup_external_ids").
func LookupExternalIDs(profileID string, queries []ExternalIDQuery) (map[string]string, error) {
	queryIDs := queries
	if queryIDs == nil {
		queryIDs = []ExternalIDQuery{}
	}
	data, err := callHostRaw(MethodLookupExternalIDs, WireExternalIDLookupRequest{
		ProfileID: strings.TrimSpace(profileID),
		Queries:   queryIDs,
	})
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return map[string]string{}, nil
	}
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &rawMap); err != nil {
		return nil, fmt.Errorf("wasmguest: decode catalog.lookup_external_ids response: %w", err)
	}
	if matchesRaw, hasMatches := rawMap["matches"]; hasMatches {
		trimmedMatches := bytes.TrimSpace(matchesRaw)
		if len(trimmedMatches) == 0 || bytes.Equal(trimmedMatches, []byte("null")) {
			return map[string]string{}, nil
		}
		var matches map[string]string
		if err := json.Unmarshal(trimmedMatches, &matches); err != nil {
			return nil, fmt.Errorf("wasmguest: decode catalog.lookup_external_ids response: %w", err)
		}
		if matches == nil {
			matches = map[string]string{}
		}
		return matches, nil
	}
	var matches map[string]string
	if err := json.Unmarshal(trimmed, &matches); err != nil {
		return nil, fmt.Errorf("wasmguest: decode catalog.lookup_external_ids response: %w", err)
	}
	if matches == nil {
		matches = map[string]string{}
	}
	return matches, nil
}

// WireListExtensions discovers active child extensions bound to extensionPointID
// (or all active bindings for the calling parent plugin when extensionPointID is
// empty) via "extension.list".
func WireListExtensions(extensionPointID string) ([]WireExtensionDescriptor, error) {
	point := strings.TrimSpace(extensionPointID)
	data, err := callHostRaw(MethodExtensionList, ExtensionListRequest{
		ExtensionPointID: point,
	})
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var list []WireExtensionDescriptor
	if trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, fmt.Errorf("wasmguest: decode extension.list response: %w", err)
		}
	} else {
		var res WireExtensionListResult
		if err := json.Unmarshal(trimmed, &res); err != nil {
			return nil, fmt.Errorf("wasmguest: decode extension.list response: %w", err)
		}
		list = res.Extensions
	}
	// Some hosts return every binding even when the caller asked for one point.
	filtered := list[:0]
	for _, item := range list {
		if point != "" && item.ExtensionPointID != point {
			continue
		}
		if item.PluginID == "" {
			item.PluginID = item.ChildPluginID
		}
		filtered = append(filtered, item)
	}
	return filtered, nil
}

// InvokeExtension brokers a Core-mediated call into an active bound child
// extension provider via "extension.invoke".
func InvokeExtension(childPluginID, extensionPointID, iface string, input json.RawMessage) (json.RawMessage, error) {
	childID := strings.TrimSpace(childPluginID)
	pointID := strings.TrimSpace(extensionPointID)
	if childID == "" || pointID == "" {
		return nil, errors.New("wasmguest: extension.invoke childPluginID and extensionPointID are required")
	}
	if len(bytes.TrimSpace(input)) > 0 && !json.Valid(input) {
		return nil, errors.New("wasmguest: extension.invoke input must be valid JSON")
	}
	data, err := callHostRaw(MethodExtensionInvoke, WireExtensionInvokeRequest{
		ChildPluginID:    childID,
		ExtensionPointID: pointID,
		Interface:        strings.TrimSpace(iface),
		Input:            input,
	})
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &rawMap); err == nil {
		if _, hasOK := rawMap["ok"]; hasOK {
			var resp ExtensionInvokeResponse
			if err := json.Unmarshal(trimmed, &resp); err != nil {
				return nil, fmt.Errorf("wasmguest: decode extension.invoke response: %w", err)
			}
			if !resp.OK {
				msg := strings.TrimSpace(resp.Error)
				if msg == "" {
					msg = "extension invocation failed"
				}
				return nil, fmt.Errorf("wasmguest: extension.invoke: %s", msg)
			}
			if len(bytes.TrimSpace(resp.Output)) == 0 {
				return nil, nil
			}
			return append(json.RawMessage(nil), resp.Output...), nil
		}
	}
	return append(json.RawMessage(nil), data...), nil
}

// WireCatalogSearch searches Reveal-filtered catalog items visible under the
// plugin's approved read-catalog grant ("catalog.search").
func WireCatalogSearch(query, libraryID, profileID string, limit int) ([]WireCatalogMediaSummary, error) {
	if limit < 0 {
		return nil, errors.New("wasmguest: catalog.search limit must be non-negative")
	}
	data, err := callHostRaw(MethodCatalogSearch, CatalogSearchRequest{
		Query:     strings.TrimSpace(query),
		LibraryID: strings.TrimSpace(libraryID),
		ProfileID: strings.TrimSpace(profileID),
		Limit:     limit,
	})
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var items []WireCatalogMediaSummary
	if trimmed[0] == '{' {
		var wrapped struct {
			Items   []WireCatalogMediaSummary `json:"items"`
			Results []WireCatalogMediaSummary `json:"results"`
		}
		if err := json.Unmarshal(trimmed, &wrapped); err != nil {
			return nil, fmt.Errorf("wasmguest: decode catalog.search response: %w", err)
		}
		if wrapped.Items != nil {
			items = wrapped.Items
		} else {
			items = wrapped.Results
		}
	} else {
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, fmt.Errorf("wasmguest: decode catalog.search response: %w", err)
		}
	}
	for i := range items {
		if items[i].MediaID == "" && items[i].ID != "" {
			items[i].MediaID = items[i].ID
		}
	}
	return items, nil
}

// WireCatalogGetMedia fetches Reveal-filtered metadata for one Media item
// ("catalog.get_media"). Returns (nil, nil) when the item is missing or hidden
// by the acting profile's Reveal scope.
func WireCatalogGetMedia(mediaID, profileID string) (*WireCatalogMediaDetail, error) {
	id := strings.TrimSpace(mediaID)
	if id == "" {
		return nil, errors.New("wasmguest: catalog.get_media mediaID is required")
	}
	data, err := callHostRaw(MethodCatalogGetMedia, CatalogGetMediaRequest{
		MediaID:   id,
		ProfileID: strings.TrimSpace(profileID),
	})
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &rawMap); err != nil {
		return nil, fmt.Errorf("wasmguest: decode catalog.get_media response: %w", err)
	}
	if foundRaw, hasFound := rawMap["found"]; hasFound {
		var found bool
		if err := json.Unmarshal(foundRaw, &found); err != nil {
			return nil, fmt.Errorf("wasmguest: decode catalog.get_media response: %w", err)
		}
		if !found {
			return nil, nil
		}
	}
	if mediaRaw, ok := rawMap["media"]; ok {
		trimmed = bytes.TrimSpace(mediaRaw)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			return nil, nil
		}
	}
	var detail WireCatalogMediaDetail
	if err := json.Unmarshal(trimmed, &detail); err != nil {
		return nil, fmt.Errorf("wasmguest: decode catalog.get_media response: %w", err)
	}
	if detail.MediaID == "" && detail.ID != "" {
		detail.MediaID = detail.ID
	}
	return &detail, nil
}

// CatalogWriteMetadata applies undoable typed metadata field edits on one
// visible Media item ("catalog.write_metadata", requires write-metadata).
// Core enforces Reveal scope and never overwrites user-locked fields.
func CatalogWriteMetadata(mediaID string, fields []MetadataFieldWrite) error {
	id := strings.TrimSpace(mediaID)
	if id == "" {
		return errors.New("wasmguest: catalog.write_metadata mediaID is required")
	}
	if len(fields) == 0 {
		return errors.New("wasmguest: catalog.write_metadata fields are required")
	}
	cleaned := make([]MetadataFieldWrite, len(fields))
	for i, field := range fields {
		name := strings.TrimSpace(field.Name)
		fieldType := strings.TrimSpace(field.Type)
		if name == "" || fieldType == "" {
			return errors.New("wasmguest: catalog.write_metadata field name and type are required")
		}
		if math.IsNaN(field.Number) || math.IsInf(field.Number, 0) {
			return errors.New("wasmguest: catalog.write_metadata field number must be finite")
		}
		field.Name = name
		field.Type = fieldType
		cleaned[i] = field
	}
	_, err := callHostRaw(MethodCatalogWriteMetadata, CatalogWriteMetadataRequest{
		MediaID: id,
		Fields:  cleaned,
	})
	return err
}

// CatalogCreateCollection creates a collection in a visible Library and
// returns its assigned collectionID ("catalog.create_collection", requires
// write-collections).
func CatalogCreateCollection(libraryID, name, description string) (string, error) {
	libID := strings.TrimSpace(libraryID)
	if libID == "" {
		return "", errors.New("wasmguest: catalog.create_collection libraryID is required")
	}
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return "", errors.New("wasmguest: catalog.create_collection name is required")
	}
	var resp WireCatalogCreateCollectionResponse
	if err := callHost(MethodCatalogCreateCollection, CatalogCreateCollectionRequest{
		LibraryID:   libID,
		Name:        trimmedName,
		Description: strings.TrimSpace(description),
	}, &resp); err != nil {
		return "", err
	}
	colID := strings.TrimSpace(resp.CollectionID)
	if colID == "" {
		colID = strings.TrimSpace(resp.ID)
	}
	if colID == "" && resp.Collection != nil {
		colID = strings.TrimSpace(resp.Collection.ID)
	}
	if colID == "" {
		return "", errors.New("wasmguest: catalog.create_collection response missing collectionID")
	}
	return colID, nil
}

// CatalogAddCollectionMedia appends visible Media items to an existing
// collection in the same Library ("catalog.add_collection_media", requires
// write-collections).
func CatalogAddCollectionMedia(collectionID string, mediaIDs []string) error {
	colID := strings.TrimSpace(collectionID)
	if colID == "" {
		return errors.New("wasmguest: catalog.add_collection_media collectionID is required")
	}
	if len(mediaIDs) == 0 {
		return errors.New("wasmguest: catalog.add_collection_media mediaIDs are required")
	}
	cleaned := make([]string, len(mediaIDs))
	for i, rawID := range mediaIDs {
		id := strings.TrimSpace(rawID)
		if id == "" {
			return errors.New("wasmguest: catalog.add_collection_media mediaIDs must not contain blank entries")
		}
		cleaned[i] = id
	}
	_, err := callHostRaw(MethodCatalogAddCollectionMedia, CatalogAddCollectionMediaRequest{
		CollectionID: colID,
		MediaIDs:     cleaned,
	})
	return err
}

// CatalogSetArtwork imports artwork bytes into a named slot on a visible Media
// item ("catalog.set_artwork", requires write-artwork). Locked artwork slots
// are never replaced by Core.
func CatalogSetArtwork(mediaID, slot string, image []byte) error {
	id := strings.TrimSpace(mediaID)
	if id == "" {
		return errors.New("wasmguest: catalog.set_artwork mediaID is required")
	}
	trimmedSlot := strings.TrimSpace(slot)
	if trimmedSlot == "" {
		return errors.New("wasmguest: catalog.set_artwork slot is required")
	}
	if len(image) == 0 {
		return errors.New("wasmguest: catalog.set_artwork image is required")
	}
	_, err := callHostRaw(MethodCatalogSetArtwork, WireCatalogSetArtworkRequest{
		MediaID: id,
		Slot:    trimmedSlot,
		Image:   image,
	})
	return err
}

// CatalogWriteMarkers persists plugin-detected timeline point or range markers
// on a visible Media item ("catalog.write_markers", requires write-markers).
// Manual user markers always win in Core and are never overwritten.
func CatalogWriteMarkers(mediaID, method string, markers []MarkerWrite) error {
	id := strings.TrimSpace(mediaID)
	if id == "" {
		return errors.New("wasmguest: catalog.write_markers mediaID is required")
	}
	trimmedMethod := strings.TrimSpace(method)
	if trimmedMethod == "" {
		return errors.New("wasmguest: catalog.write_markers method is required")
	}
	if len(markers) == 0 {
		return errors.New("wasmguest: catalog.write_markers markers are required")
	}
	for _, m := range markers {
		if math.IsNaN(m.StartSeconds) || math.IsInf(m.StartSeconds, 0) || m.StartSeconds < 0 {
			return errors.New("wasmguest: catalog.write_markers startSeconds must be finite and >= 0")
		}
		if m.EndSeconds != nil && (math.IsNaN(*m.EndSeconds) || math.IsInf(*m.EndSeconds, 0) || *m.EndSeconds <= m.StartSeconds) {
			return errors.New("wasmguest: catalog.write_markers endSeconds must be finite and > startSeconds")
		}
		if math.IsNaN(m.Confidence) || math.IsInf(m.Confidence, 0) || m.Confidence < 0 || m.Confidence > 1 {
			return errors.New("wasmguest: catalog.write_markers confidence must be in [0, 1]")
		}
	}
	_, err := callHostRaw(MethodCatalogWriteMarkers, CatalogWriteMarkersRequest{
		MediaID: id,
		Method:  trimmedMethod,
		Markers: markers,
	})
	return err
}

// PlaybackReadState reads one Profile's playback progress and watched state
// for a visible Media item ("playback.read_state", requires
// read-playback-state). Returns (nil, nil) when no playback state is returned.
func PlaybackReadState(profileID, mediaID string) (*PlaybackState, error) {
	id := strings.TrimSpace(mediaID)
	if id == "" {
		return nil, errors.New("wasmguest: playback.read_state mediaID is required")
	}
	data, err := callHostRaw(MethodPlaybackReadState, PlaybackReadStateRequest{
		ProfileID: strings.TrimSpace(profileID),
		MediaID:   id,
	})
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var state PlaybackState
	if err := json.Unmarshal(trimmed, &state); err != nil {
		return nil, fmt.Errorf("wasmguest: decode playback.read_state response: %w", err)
	}
	return &state, nil
}

// PlaybackSetWatched marks one visible Media item watched or unwatched for one
// approved Profile ("playback.set_watched", requires write-watch-state).
func PlaybackSetWatched(profileID, mediaID string, watched bool) error {
	id := strings.TrimSpace(mediaID)
	if id == "" {
		return errors.New("wasmguest: playback.set_watched mediaID is required")
	}
	_, err := callHostRaw(MethodPlaybackSetWatched, PlaybackSetWatchedRequest{
		ProfileID: strings.TrimSpace(profileID),
		MediaID:   id,
		Watched:   watched,
	})
	return err
}

func callHost(method string, payload any, out any) error {
	data, err := callHostRaw(method, payload)
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if err := json.Unmarshal(trimmed, out); err != nil {
		return fmt.Errorf("wasmguest: decode %s response: %w", method, err)
	}
	return nil
}

func callHostRaw(method string, payload any) (json.RawMessage, error) {
	var rawPayload json.RawMessage
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("wasmguest: encode %s request: %w", method, err)
		}
		rawPayload = encoded
	}
	reqBytes, err := json.Marshal(HostCallRequest{
		Method:  method,
		Payload: rawPayload,
	})
	if err != nil {
		return nil, fmt.Errorf("wasmguest: encode %s envelope: %w", method, err)
	}
	rawResp, err := rawHostCall(reqBytes)
	if err != nil {
		return nil, err
	}
	var resp HostCallResponse
	if err := json.Unmarshal(rawResp, &resp); err != nil {
		return nil, fmt.Errorf("wasmguest: decode %s host reply: %w", method, err)
	}
	if !resp.OK {
		msg := strings.TrimSpace(resp.Error)
		if msg == "" {
			msg = "host call failed"
		}
		return nil, fmt.Errorf("wasmguest: %s: %s", method, msg)
	}
	return resp.Data, nil
}
