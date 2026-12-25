package wasmguest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"
)

func decodeABIResponse(t *testing.T, raw []byte) ABIResponse {
	t.Helper()
	var resp ABIResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("unmarshal ABIResponse(%q): %v", string(raw), err)
	}
	return resp
}

func makeABIRequest(t *testing.T, version int, op string, cfg map[string]string, payload any) []byte {
	t.Helper()
	var rawPayload json.RawMessage
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		rawPayload = b
	}
	raw, err := json.Marshal(ABIRequest{
		ABIVersion: version,
		Operation:  op,
		Config:     cfg,
		Payload:    rawPayload,
	})
	if err != nil {
		t.Fatalf("marshal ABIRequest: %v", err)
	}
	return raw
}

func TestDispatchErrorsAndEnvelopeValidation(t *testing.T) {
	t.Run("invalid request JSON", func(t *testing.T) {
		resp := decodeABIResponse(t, WireDispatch([]byte("{not-json"), WireHandler{}))
		if resp.OK || !strings.Contains(resp.Error, "decode request") {
			t.Fatalf("got %+v, want decode request error", resp)
		}
	})

	t.Run("abi version mismatch", func(t *testing.T) {
		raw := makeABIRequest(t, 99, OpParseFilename, nil, ParseFilenameRequest{Path: "/a.mkv"})
		resp := decodeABIResponse(t, WireDispatch(raw, WireHandler{}))
		if resp.OK || !strings.Contains(resp.Error, "unsupported abiVersion 99") {
			t.Fatalf("got %+v, want abiVersion error", resp)
		}
	})

	t.Run("unknown operation", func(t *testing.T) {
		raw := makeABIRequest(t, ABIVersion, "unknown_op", nil, map[string]string{})
		resp := decodeABIResponse(t, WireDispatch(raw, WireHandler{}))
		if resp.OK || !strings.Contains(resp.Error, "unsupported operation") {
			t.Fatalf("got %+v, want unsupported operation error", resp)
		}
	})

	t.Run("unimplemented callbacks return errors", func(t *testing.T) {
		ops := []string{
			OpParseFilename,
			OpParseFilenameBatch,
			OpScoreCandidate,
			OpScoreCandidateBatch,
			OpRunAction,
			OpFormatWebhook,
			OpSurfaceQuery,
			OpSurfaceAction,
			OpHandleExtension,
			OpSubtitleSearch,
			OpSubtitleDownload,
			OpRunScheduledTask,
			OpOnEvent,
			OpMetadataSearch,
			OpMetadataFetch,
			OpWriteSidecar,
			OpValidateLibrarySetup,
			OpApplyLibrarySetup,
			OpLiveLineup,
			OpLiveSchedule,
			OpLiveResolve,
		}
		for _, op := range ops {
			raw := makeABIRequest(t, ABIVersion, op, nil, map[string]any{})
			resp := decodeABIResponse(t, WireDispatch(raw, WireHandler{}))
			if resp.OK || !strings.Contains(resp.Error, "unsupported operation") {
				t.Fatalf("op %s: got %+v, want unsupported error", op, resp)
			}
		}
	})

	t.Run("malformed payload JSON and empty error message", func(t *testing.T) {
		h := WireHandler{
			RunAction: func(map[string]string, RunActionRequest) (RunActionResponse, error) {
				return RunActionResponse{}, errors.New("")
			},
		}
		badPayload := []byte(`{"abiVersion":1,"operation":"run_action","payload":"not-an-object"}`)
		resp := decodeABIResponse(t, WireDispatch(badPayload, h))
		if resp.OK || !strings.Contains(resp.Error, "decode run_action payload") {
			t.Fatalf("got %+v, want decode payload error", resp)
		}

		emptyErrReq := makeABIRequest(t, ABIVersion, OpRunAction, nil, RunActionRequest{ActionID: "x"})
		emptyResp := decodeABIResponse(t, WireDispatch(emptyErrReq, h))
		if emptyResp.OK || emptyResp.Error != "unknown error" {
			t.Fatalf("got %+v, want unknown error fallback", emptyResp)
		}
	})
}

func TestDispatchOperations(t *testing.T) {
	t.Run("parse_filename success and errors", func(t *testing.T) {
		h := WireHandler{
			ParseFilename: func(cfg map[string]string, req ParseFilenameRequest) (ParseFilenameResponse, error) {
				if req.Path == "/fail.mkv" {
					return ParseFilenameResponse{}, errors.New("parse boom")
				}
				return ParseFilenameResponse{
					Matched: true,
					Parsed: ParsedMedia{
						Title:        "Example Film",
						Year:         2024,
						HintSource:   ParseHintSourceFilename,
						ProviderIDs:  map[string]string{"tmdb": "123"},
						VersionLabel: cfg["version_label"],
						Hints:        map[string]string{"lang": req.Probe.Tags["language"]},
					},
				}, nil
			},
		}

		raw := makeABIRequest(t, ABIVersion, OpParseFilename, map[string]string{"version_label": "Director Cut"}, ParseFilenameRequest{
			Path: "/media/Example Film (2024).mkv",
			Probe: ParseProbe{
				HasVideo:        true,
				DurationSeconds: 5400,
				Tags:            map[string]string{"language": "en"},
			},
		})
		resp := decodeABIResponse(t, WireDispatch(raw, h))
		if !resp.OK {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
		var out ParseFilenameResponse
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			t.Fatal(err)
		}
		if !out.Matched || out.Parsed.Title != "Example Film" || out.Parsed.VersionLabel != "Director Cut" || out.Parsed.Hints["lang"] != "en" {
			t.Fatalf("unexpected ParseFilename output: %+v", out)
		}

		errResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpParseFilename, nil, ParseFilenameRequest{Path: "/fail.mkv"}), h))
		if errResp.OK || errResp.Error != "parse boom" {
			t.Fatalf("got %+v, want parse boom", errResp)
		}

		badPayload := makeABIRequest(t, ABIVersion, OpParseFilename, nil, nil)
		badResp := decodeABIResponse(t, WireDispatch(badPayload, h))
		if badResp.OK || !strings.Contains(badResp.Error, "decode parse_filename payload") {
			t.Fatalf("got %+v, want payload decode error", badResp)
		}
	})

	t.Run("parse_filename_batch direct and fallback", func(t *testing.T) {
		batchReq := ParseFilenameBatchRequest{
			Items: []ParseFilenameRequest{
				{Path: "/a.mkv"},
				{Path: "/b.mkv"},
			},
		}
		directHandler := WireHandler{
			ParseFilenameBatch: func(_ map[string]string, req ParseFilenameBatchRequest) (WireParseFilenameBatchResponse, error) {
				if len(req.Items) != 2 {
					return WireParseFilenameBatchResponse{}, errors.New("unexpected count")
				}
				return WireParseFilenameBatchResponse{
					Results: []ParseFilenameResponse{
						{Matched: true, Parsed: ParsedMedia{Title: "A"}},
						{Matched: false},
					},
				}, nil
			},
		}
		resp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpParseFilenameBatch, nil, batchReq), directHandler))
		if !resp.OK {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
		var batchOut WireParseFilenameBatchResponse
		if err := json.Unmarshal(resp.Data, &batchOut); err != nil {
			t.Fatal(err)
		}
		if len(batchOut.Results) != 2 || !batchOut.Results[0].Matched || batchOut.Results[0].Parsed.Title != "A" {
			t.Fatalf("unexpected batchOut: %+v", batchOut)
		}

		// Fallback to single ParseFilename handler when ParseFilenameBatch is nil.
		fallbackHandler := WireHandler{
			ParseFilename: func(_ map[string]string, req ParseFilenameRequest) (ParseFilenameResponse, error) {
				if req.Path == "/bad.mkv" {
					return ParseFilenameResponse{}, errors.New("item failed")
				}
				return ParseFilenameResponse{Matched: true, Parsed: ParsedMedia{Title: req.Path}}, nil
			},
		}
		fbResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpParseFilenameBatch, nil, batchReq), fallbackHandler))
		if !fbResp.OK {
			t.Fatalf("unexpected fallback error: %s", fbResp.Error)
		}
		var fbOut WireParseFilenameBatchResponse
		if err := json.Unmarshal(fbResp.Data, &fbOut); err != nil {
			t.Fatal(err)
		}
		if len(fbOut.Results) != 2 || fbOut.Results[1].Parsed.Title != "/b.mkv" {
			t.Fatalf("unexpected fallback batchOut: %+v", fbOut)
		}

		fbErr := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpParseFilenameBatch, nil, ParseFilenameBatchRequest{
			Items: []ParseFilenameRequest{{Path: "/bad.mkv"}},
		}), fallbackHandler))
		if fbErr.OK || fbErr.Error != "item failed" {
			t.Fatalf("got %+v, want item failed", fbErr)
		}

		directErrHandler := WireHandler{
			ParseFilenameBatch: func(map[string]string, ParseFilenameBatchRequest) (WireParseFilenameBatchResponse, error) {
				return WireParseFilenameBatchResponse{}, errors.New("batch parse boom")
			},
		}
		directErrResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpParseFilenameBatch, nil, batchReq), directErrHandler))
		if directErrResp.OK || directErrResp.Error != "batch parse boom" {
			t.Fatalf("got %+v, want batch parse boom", directErrResp)
		}

		badPayloadResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpParseFilenameBatch, nil, nil), directHandler))
		if badPayloadResp.OK {
			t.Fatalf("expected decode error for nil payload")
		}

		tooManyParse := ParseFilenameBatchRequest{Items: make([]ParseFilenameRequest, maxBatchItems+1)}
		for name, handler := range map[string]WireHandler{"direct": directHandler, "fallback": fallbackHandler} {
			resp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpParseFilenameBatch, nil, tooManyParse), handler))
			if resp.OK || !strings.Contains(resp.Error, "item limit") {
				t.Fatalf("%s ParseFilenameBatch accepted %d items: %+v", name, len(tooManyParse.Items), resp)
			}
		}

		// Raw JSON with 4097 empty objects must be rejected by the streaming
		// pre-check before decodePayload allocates structs (including
		// case-insensitive/escaped keys and duplicate "items" keys).
		empty4097 := `{"items":[` + strings.Repeat("{},", maxBatchItems) + `{}]}`
		empty4097Upper := `{"ITEMS":[` + strings.Repeat("{},", maxBatchItems) + `{}]}`
		empty4097Escaped := `{"\u0069tems":[` + strings.Repeat("{},", maxBatchItems) + `{}]}`
		empty4097Dup := `{"items":[{}],"ITEMS":[` + strings.Repeat("{},", maxBatchItems) + `{}]}`
		for keyCase, payload := range map[string]string{
			"lower":     empty4097,
			"upper":     empty4097Upper,
			"escaped":   empty4097Escaped,
			"duplicate": empty4097Dup,
		} {
			for name, handler := range map[string]WireHandler{"direct": directHandler, "fallback": fallbackHandler} {
				rawReq := json.RawMessage(fmt.Sprintf(`{"abiVersion":%d,"operation":%q,"payload":%s}`, ABIVersion, OpParseFilenameBatch, payload))
				resp := decodeABIResponse(t, WireDispatch(rawReq, handler))
				if resp.OK || !strings.Contains(resp.Error, "item limit") {
					t.Fatalf("%s (%s) ParseFilenameBatch accepted 4097 empty objects: %+v", name, keyCase, resp)
				}
			}
		}
		// Nested "items" arrays under another key must not trigger the top-level cap.
		nestedItems := fmt.Sprintf(`{"abiVersion":%d,"operation":%q,"payload":{"other":{"items":[%s{}]},"items":[{},{}]}}`,
			ABIVersion, OpParseFilenameBatch, strings.Repeat("{},", maxBatchItems))
		if resp := decodeABIResponse(t, WireDispatch(json.RawMessage(nestedItems), directHandler)); !resp.OK {
			t.Fatalf("ParseFilenameBatch rejected nested items array: %+v", resp)
		}

		// A very large valid JSON number (overflowing float64) before "items"
		// must not bypass checkBatchItemsLimit.
		hugeNum4097 := json.RawMessage(`{"huge":1e1000,"items":[` + strings.Repeat("{},", maxBatchItems) + `{}]}`)
		if err := checkBatchItemsLimit(hugeNum4097, maxBatchItems); err == nil || !strings.Contains(err.Error(), "item limit") {
			t.Fatalf("checkBatchItemsLimit bypassed by 1e1000 field: %v", err)
		}
		for name, handler := range map[string]WireHandler{"direct": directHandler, "fallback": fallbackHandler} {
			rawReq := json.RawMessage(fmt.Sprintf(`{"abiVersion":%d,"operation":%q,"payload":%s}`, ABIVersion, OpParseFilenameBatch, hugeNum4097))
			resp := decodeABIResponse(t, WireDispatch(rawReq, handler))
			if resp.OK || !strings.Contains(resp.Error, "item limit") {
				t.Fatalf("%s ParseFilenameBatch bypassed by 1e1000 field: %+v", name, resp)
			}
		}
	})

	t.Run("score_candidate and score_candidate_batch", func(t *testing.T) {
		scoreHandler := WireHandler{
			ScoreCandidate: func(_ map[string]string, req WireScoreCandidateRequest) (ScoreCandidateResponse, error) {
				switch req.Candidate.ID {
				case "err":
					return ScoreCandidateResponse{}, errors.New("score boom")
				case "nan":
					return ScoreCandidateResponse{Score: math.NaN()}, nil
				case "inf":
					return ScoreCandidateResponse{Score: math.Inf(1)}, nil
				}
				return ScoreCandidateResponse{Score: 0.92}, nil
			},
		}

		okResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpScoreCandidate, nil, WireScoreCandidateRequest{
			Candidate: WireCandidate{ID: "c1", Title: "Horizon", Year: 2024},
			Parsed:    ParsedMedia{Title: "Horizon", Year: 2024},
		}), scoreHandler))
		if !okResp.OK {
			t.Fatalf("unexpected error: %s", okResp.Error)
		}
		var scOut ScoreCandidateResponse
		if err := json.Unmarshal(okResp.Data, &scOut); err != nil {
			t.Fatal(err)
		}
		if scOut.Score != 0.92 {
			t.Fatalf("score = %v, want 0.92", scOut.Score)
		}

		for _, badID := range []string{"err", "nan", "inf"} {
			r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpScoreCandidate, nil, WireScoreCandidateRequest{
				Candidate: WireCandidate{ID: badID},
			}), scoreHandler))
			if r.OK {
				t.Fatalf("candidate %s should fail", badID)
			}
		}

		// Batch fallback
		batchReq := WireScoreCandidateBatchRequest{
			Items: []WireScoreCandidateRequest{
				{Candidate: WireCandidate{ID: "c1"}},
				{Candidate: WireCandidate{ID: "c2"}},
			},
		}
		fbBatch := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpScoreCandidateBatch, nil, batchReq), scoreHandler))
		if !fbBatch.OK {
			t.Fatalf("unexpected batch fallback error: %s", fbBatch.Error)
		}
		var sbOut WireScoreCandidateBatchResponse
		if err := json.Unmarshal(fbBatch.Data, &sbOut); err != nil {
			t.Fatal(err)
		}
		if len(sbOut.Scores) != 2 || sbOut.Scores[0] != 0.92 {
			t.Fatalf("unexpected ScoreCandidateBatchResponse: %+v", sbOut)
		}

		for _, badID := range []string{"err", "nan"} {
			r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpScoreCandidateBatch, nil, WireScoreCandidateBatchRequest{
				Items: []WireScoreCandidateRequest{{Candidate: WireCandidate{ID: badID}}},
			}), scoreHandler))
			if r.OK {
				t.Fatalf("batch fallback %s should fail", badID)
			}
		}

		// Direct batch handler
		directBatch := WireHandler{
			ScoreCandidateBatch: func(_ map[string]string, req WireScoreCandidateBatchRequest) (WireScoreCandidateBatchResponse, error) {
				if len(req.Items) > 0 && req.Items[0].Candidate.ID == "err" {
					return WireScoreCandidateBatchResponse{}, errors.New("direct batch boom")
				}
				if len(req.Items) > 0 && req.Items[0].Candidate.ID == "nan" {
					return WireScoreCandidateBatchResponse{Scores: []float64{math.NaN()}}, nil
				}
				return WireScoreCandidateBatchResponse{Scores: []float64{0.75}}, nil
			},
		}
		dbOK := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpScoreCandidateBatch, nil, WireScoreCandidateBatchRequest{
			Items: []WireScoreCandidateRequest{{Candidate: WireCandidate{ID: "ok"}}},
		}), directBatch))
		if !dbOK.OK {
			t.Fatalf("unexpected direct batch error: %s", dbOK.Error)
		}
		for _, badID := range []string{"err", "nan"} {
			r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpScoreCandidateBatch, nil, WireScoreCandidateBatchRequest{
				Items: []WireScoreCandidateRequest{{Candidate: WireCandidate{ID: badID}}},
			}), directBatch))
			if r.OK {
				t.Fatalf("direct batch %s should fail", badID)
			}
		}

		if r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpScoreCandidate, nil, nil), scoreHandler)); r.OK {
			t.Fatal("expected decode error for nil score payload")
		}
		if r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpScoreCandidateBatch, nil, nil), directBatch)); r.OK {
			t.Fatal("expected decode error for nil score batch payload")
		}

		tooManyScore := WireScoreCandidateBatchRequest{Items: make([]WireScoreCandidateRequest, maxBatchItems+1)}
		for name, handler := range map[string]WireHandler{"direct": directBatch, "fallback": scoreHandler} {
			resp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpScoreCandidateBatch, nil, tooManyScore), handler))
			if resp.OK || !strings.Contains(resp.Error, "item limit") {
				t.Fatalf("%s ScoreCandidateBatch accepted %d items: %+v", name, len(tooManyScore.Items), resp)
			}
		}

		// Raw JSON with 4097 empty objects must be rejected by the streaming
		// pre-check before decodePayload allocates structs, including after a
		// very large valid JSON number (overflowing float64).
		empty4097 := `{"items":[` + strings.Repeat("{},", maxBatchItems) + `{}]}`
		hugeNum4097 := `{"huge":1e1000,"items":[` + strings.Repeat("{},", maxBatchItems) + `{}]}`
		for name, handler := range map[string]WireHandler{"direct": directBatch, "fallback": scoreHandler} {
			rawReq := json.RawMessage(fmt.Sprintf(`{"abiVersion":%d,"operation":%q,"payload":%s}`, ABIVersion, OpScoreCandidateBatch, empty4097))
			resp := decodeABIResponse(t, WireDispatch(rawReq, handler))
			if resp.OK || !strings.Contains(resp.Error, "item limit") {
				t.Fatalf("%s ScoreCandidateBatch accepted 4097 empty objects: %+v", name, resp)
			}
			hugeReq := json.RawMessage(fmt.Sprintf(`{"abiVersion":%d,"operation":%q,"payload":%s}`, ABIVersion, OpScoreCandidateBatch, hugeNum4097))
			hugeResp := decodeABIResponse(t, WireDispatch(hugeReq, handler))
			if hugeResp.OK || !strings.Contains(hugeResp.Error, "item limit") {
				t.Fatalf("%s ScoreCandidateBatch bypassed by 1e1000 field: %+v", name, hugeResp)
			}
		}
	})

	t.Run("run_action and format_webhook", func(t *testing.T) {
		h := WireHandler{
			RunAction: func(cfg map[string]string, req RunActionRequest) (RunActionResponse, error) {
				if req.ActionID == "fail" {
					return RunActionResponse{}, errors.New("action boom")
				}
				return RunActionResponse{
					Summary: "synced " + req.Inputs["target"],
					Outputs: map[string]any{"mode": cfg["mode"]},
				}, nil
			},
			FormatWebhook: func(_ map[string]string, req FormatWebhookRequest) (FormatWebhookResponse, error) {
				if req.Event == "fail" {
					return FormatWebhookResponse{}, errors.New("webhook boom")
				}
				return FormatWebhookResponse{
					ContentType: "application/json",
					Body:        `{"event":"` + req.Event + `"}`,
					Headers:     map[string]string{"X-Addon": "ok"},
				}, nil
			},
		}

		actResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpRunAction, map[string]string{"mode": "fast"}, RunActionRequest{
			ActionID: "sync",
			Inputs:   map[string]string{"target": "library-1"},
		}), h))
		if !actResp.OK {
			t.Fatalf("unexpected error: %s", actResp.Error)
		}
		var actOut RunActionResponse
		if err := json.Unmarshal(actResp.Data, &actOut); err != nil {
			t.Fatal(err)
		}
		if actOut.Summary != "synced library-1" || actOut.Outputs["mode"] != "fast" {
			t.Fatalf("unexpected action out: %+v", actOut)
		}
		if r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpRunAction, nil, RunActionRequest{ActionID: "fail"}), h)); r.OK {
			t.Fatal("expected run_action error")
		}
		if r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpRunAction, nil, nil), h)); r.OK {
			t.Fatal("expected decode error for nil run_action payload")
		}

		whResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpFormatWebhook, nil, FormatWebhookRequest{
			Event:   "media.added",
			Title:   "New Item",
			Summary: "Added",
		}), h))
		if !whResp.OK {
			t.Fatalf("unexpected webhook error: %s", whResp.Error)
		}
		var whOut FormatWebhookResponse
		if err := json.Unmarshal(whResp.Data, &whOut); err != nil {
			t.Fatal(err)
		}
		if whOut.Headers["X-Addon"] != "ok" || !strings.Contains(whOut.Body, "media.added") {
			t.Fatalf("unexpected webhook out: %+v", whOut)
		}
		if r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpFormatWebhook, nil, FormatWebhookRequest{Event: "fail"}), h)); r.OK {
			t.Fatal("expected format_webhook error")
		}
		if r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpFormatWebhook, nil, nil), h)); r.OK {
			t.Fatal("expected decode error for nil format_webhook payload")
		}
	})

	t.Run("surface_query, surface_action, and handle_extension", func(t *testing.T) {
		count := 3
		h := WireHandler{
			QuerySurface: func(_ map[string]string, req SurfaceQueryRequest) (SurfaceQueryResponse, error) {
				if req.SurfaceID == "fail" {
					return SurfaceQueryResponse{}, errors.New("surface query boom")
				}
				return SurfaceQueryResponse{
					Title:             "Catalog Helper",
					WorkflowSurfaceID: "manage",
					Filters:           []FilterOption{{ID: "all", Label: "All", Count: &count}},
					HeaderToggles:     []HeaderToggle{{ID: "auto", Label: "Auto", Checked: true, ActionID: "toggle"}},
					HeaderActions: []ItemAction{{
						ID:                "refresh",
						Label:             "Refresh",
						Tone:              ActionTonePrimary,
						PromptLabel:       "Note",
						PromptPlaceholder: "Optional reason",
					}},
					Items: []SurfaceItem{{
						ID:         "item-1",
						Title:      "Item 1",
						BadgeLabel: "Ready",
						BadgeTone:  BadgeToneSuccess,
						MediaID:    "m-1",
						Meta:       []MetaField{{Label: "Year", Value: "2025"}},
						Actions:    []ItemAction{{ID: "pin", Label: "Pin", Tone: ActionToneDefault}},
					}},
				}, nil
			},
			InvokeSurfaceAction: func(_ map[string]string, req SurfaceActionRequest) (SurfaceActionResponse, error) {
				if req.ActionID == "fail" {
					return SurfaceActionResponse{}, errors.New("surface action boom")
				}
				return SurfaceActionResponse{
					OK:      true,
					Message: "Pinned for " + req.Caller.ProfileID,
					Refresh: true,
					Item:    &SurfaceItem{ID: "item-1", Title: "Item 1"},
				}, nil
			},
			HandleExtension: func(_ map[string]string, req WireHandleExtensionRequest) (WireHandleExtensionResponse, error) {
				if req.Interface == "fail" {
					return WireHandleExtensionResponse{}, errors.New("ext boom")
				}
				return WireHandleExtensionResponse{
					OK:     true,
					Output: json.RawMessage(`{"handled":"` + req.ExtensionPointID + `"}`),
				}, nil
			},
		}

		sqResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpSurfaceQuery, nil, SurfaceQueryRequest{
			SurfaceID: "search",
			Query:     "horizon",
			MediaID:   "media-42",
			EntityID:  "entity-7",
			Caller:    CallerContext{ProfileID: "alice", IsOwner: true, IsAdmin: true, Locale: "en"},
		}), h))
		if !sqResp.OK {
			t.Fatalf("unexpected surface_query error: %s", sqResp.Error)
		}
		var sqOut SurfaceQueryResponse
		if err := json.Unmarshal(sqResp.Data, &sqOut); err != nil {
			t.Fatal(err)
		}
		if len(sqOut.Filters) != 1 || *sqOut.Filters[0].Count != 3 || sqOut.HeaderActions[0].PromptPlaceholder != "Optional reason" || len(sqOut.Items) != 1 {
			t.Fatalf("unexpected SurfaceQueryResponse: %+v", sqOut)
		}

		var gotQueryMediaID, gotQueryEntityID, gotActionMediaID, gotActionEntityID string
		ctxSurfaceHandler := WireHandler{
			QuerySurface: func(_ map[string]string, req SurfaceQueryRequest) (SurfaceQueryResponse, error) {
				gotQueryMediaID, gotQueryEntityID = req.MediaID, req.EntityID
				return SurfaceQueryResponse{Title: "Detail Panel", Items: []SurfaceItem{{ID: "i1", Title: req.MediaID}}}, nil
			},
			InvokeSurfaceAction: func(_ map[string]string, req SurfaceActionRequest) (SurfaceActionResponse, error) {
				gotActionMediaID, gotActionEntityID = req.MediaID, req.EntityID
				return SurfaceActionResponse{OK: true, Message: req.EntityID}, nil
			},
		}
		if r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpSurfaceQuery, nil, SurfaceQueryRequest{
			SurfaceID: "detail-panel",
			MediaID:   "m-99",
			EntityID:  "e-12",
			Caller:    CallerContext{ProfileID: "alice"},
		}), ctxSurfaceHandler)); !r.OK || gotQueryMediaID != "m-99" || gotQueryEntityID != "e-12" {
			t.Fatalf("contextual surface_query = %+v, media=%q entity=%q", r, gotQueryMediaID, gotQueryEntityID)
		}
		if r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpSurfaceAction, nil, SurfaceActionRequest{
			SurfaceID: "detail-panel",
			ActionID:  "refresh-item",
			MediaID:   "m-99",
			EntityID:  "e-12",
			Caller:    CallerContext{ProfileID: "alice"},
		}), ctxSurfaceHandler)); !r.OK || gotActionMediaID != "m-99" || gotActionEntityID != "e-12" {
			t.Fatalf("contextual surface_action = %+v, media=%q entity=%q", r, gotActionMediaID, gotActionEntityID)
		}

		saResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpSurfaceAction, nil, SurfaceActionRequest{
			SurfaceID: "search",
			ActionID:  "pin",
			Payload:   json.RawMessage(`{"id":"item-1"}`),
			Note:      "favorite",
			MediaID:   "media-42",
			EntityID:  "entity-7",
			Caller:    CallerContext{ProfileID: "alice"},
		}), h))
		if !saResp.OK {
			t.Fatalf("unexpected surface_action error: %s", saResp.Error)
		}
		var saOut SurfaceActionResponse
		if err := json.Unmarshal(saResp.Data, &saOut); err != nil {
			t.Fatal(err)
		}
		if !saOut.OK || !saOut.Refresh || saOut.Message != "Pinned for alice" || saOut.Item == nil {
			t.Fatalf("unexpected SurfaceActionResponse: %+v", saOut)
		}

		exResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpHandleExtension, nil, WireHandleExtensionRequest{
			ParentPluginID:   "parent-plugin",
			ExtensionPointID: "metadata-slot",
			Interface:        "enrich",
			InterfaceVersion: "1.0.0",
			Input:            json.RawMessage(`{"id":"42"}`),
		}), h))
		if !exResp.OK {
			t.Fatalf("unexpected handle_extension error: %s", exResp.Error)
		}
		var exOut WireHandleExtensionResponse
		if err := json.Unmarshal(exResp.Data, &exOut); err != nil {
			t.Fatal(err)
		}
		if !exOut.OK || string(exOut.Output) != `{"handled":"metadata-slot"}` {
			t.Fatalf("unexpected HandleExtensionResponse: %+v", exOut)
		}

		for _, tc := range []struct {
			op      string
			payload any
		}{
			{OpSurfaceQuery, SurfaceQueryRequest{SurfaceID: "fail"}},
			{OpSurfaceQuery, nil},
			{OpSurfaceAction, SurfaceActionRequest{ActionID: "fail"}},
			{OpSurfaceAction, nil},
			{OpHandleExtension, WireHandleExtensionRequest{Interface: "fail"}},
			{OpHandleExtension, nil},
		} {
			r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, tc.op, nil, tc.payload), h))
			if r.OK {
				t.Fatalf("expected failure for %s/%v", tc.op, tc.payload)
			}
		}
	})

	t.Run("subtitle_search and subtitle_download", func(t *testing.T) {
		h := WireHandler{
			SubtitleSearch: func(_ map[string]string, req WireSubtitleSearchRequest) (WireSubtitleSearchResponse, error) {
				switch req.Title {
				case "fail":
					return WireSubtitleSearchResponse{}, errors.New("subtitle search boom")
				case "nan":
					return WireSubtitleSearchResponse{Results: []SubtitleSearchResult{{FileID: "f1", Language: "en", Rating: math.NaN()}}}, nil
				case "inf":
					return WireSubtitleSearchResponse{Results: []SubtitleSearchResult{{FileID: "f1", Language: "en", Rating: math.Inf(1)}}}, nil
				}
				return WireSubtitleSearchResponse{
					Results: []SubtitleSearchResult{{
						FileID:    "sub-123",
						Language:  req.Languages[0],
						Release:   "Horizon.en.srt",
						Rating:    0.98,
						Downloads: 42,
						HashMatch: req.OSHash != "",
						SDH:       false,
						Forced:    false,
					}},
				}, nil
			},
			SubtitleDownload: func(_ map[string]string, req WireSubtitleDownloadRequest) (WireSubtitleDownloadResponse, error) {
				switch req.FileID {
				case "fail":
					return WireSubtitleDownloadResponse{}, errors.New("subtitle download boom")
				case "sub-bytes":
					return WireSubtitleDownloadResponse{
						ContentBase64: "MQowMDowMDowMSwwMDAgLS0+IDAwOjAwOjAyLDAwMApIZWxsbwo=",
						Format:        "srt",
					}, nil
				}
				return WireSubtitleDownloadResponse{
					Content: "WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nHello\n",
					Format:  "vtt",
				}, nil
			},
		}

		sResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpSubtitleSearch, nil, WireSubtitleSearchRequest{
			OSHash:    "8e245d9679d31e12",
			ByteSize:  734003200,
			Title:     "Horizon",
			Year:      2024,
			Sequence:  1,
			Index:     2,
			Languages: []string{"en", "es"},
		}), h))
		if !sResp.OK {
			t.Fatalf("unexpected subtitle_search error: %s", sResp.Error)
		}
		var sOut WireSubtitleSearchResponse
		if err := json.Unmarshal(sResp.Data, &sOut); err != nil {
			t.Fatal(err)
		}
		if len(sOut.Results) != 1 || sOut.Results[0].FileID != "sub-123" || !sOut.Results[0].HashMatch || sOut.Results[0].Rating != 0.98 {
			t.Fatalf("unexpected SubtitleSearchResponse: %+v", sOut)
		}

		// Download as UTF-8 Content
		dBodyResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpSubtitleDownload, nil, WireSubtitleDownloadRequest{
			FileID: "sub-123",
		}), h))
		if !dBodyResp.OK {
			t.Fatalf("unexpected subtitle_download error: %s", dBodyResp.Error)
		}
		var dBodyOut WireSubtitleDownloadResponse
		if err := json.Unmarshal(dBodyResp.Data, &dBodyOut); err != nil {
			t.Fatal(err)
		}
		if dBodyOut.Format != "vtt" || !strings.Contains(dBodyOut.Content, "WEBVTT") {
			t.Fatalf("unexpected WireSubtitleDownloadResponse (content): %+v", dBodyOut)
		}

		// Download as ContentBase64
		dBytesResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpSubtitleDownload, nil, WireSubtitleDownloadRequest{
			FileID: "sub-bytes",
		}), h))
		if !dBytesResp.OK {
			t.Fatalf("unexpected subtitle_download bytes error: %s", dBytesResp.Error)
		}
		var dBytesOut WireSubtitleDownloadResponse
		if err := json.Unmarshal(dBytesResp.Data, &dBytesOut); err != nil {
			t.Fatal(err)
		}
		if dBytesOut.Format != "srt" || dBytesOut.ContentBase64 == "" {
			t.Fatalf("unexpected WireSubtitleDownloadResponse (base64): %+v", dBytesOut)
		}

		for _, tc := range []struct {
			op      string
			payload any
		}{
			{OpSubtitleSearch, WireSubtitleSearchRequest{Title: "fail"}},
			{OpSubtitleSearch, WireSubtitleSearchRequest{Title: "nan"}},
			{OpSubtitleSearch, WireSubtitleSearchRequest{Title: "inf"}},
			{OpSubtitleSearch, nil},
			{OpSubtitleDownload, WireSubtitleDownloadRequest{FileID: "fail"}},
			{OpSubtitleDownload, nil},
		} {
			r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, tc.op, nil, tc.payload), h))
			if r.OK {
				t.Fatalf("expected failure for %s/%v", tc.op, tc.payload)
			}
		}
	})

	t.Run("run_scheduled_task and on_event", func(t *testing.T) {
		ts := time.Date(2026, 12, 7, 15, 30, 0, 0, time.UTC)
		h := WireHandler{
			RunScheduledTask: func(cfg map[string]string, req RunScheduledTaskRequest) (RunScheduledTaskResponse, error) {
				if req.ScheduleID == "fail" {
					return RunScheduledTaskResponse{}, errors.New("task boom")
				}
				return RunScheduledTaskResponse{
					OK:             true,
					Summary:        "built collections for " + req.ScheduleID,
					ItemsProcessed: 18,
				}, nil
			},
			OnEvent: func(_ map[string]string, req WireEventRequest) (WireEventResponse, error) {
				if req.Event == "fail" {
					return WireEventResponse{}, errors.New("event boom")
				}
				return WireEventResponse{
					OK:      true,
					Handled: req.ProfileID == "prof-1" && req.Payload["tmdb"] == "550",
					Summary: "scrobbled " + req.MediaID,
				}, nil
			},
		}

		tResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpRunScheduledTask, map[string]string{"mode": "nightly"}, RunScheduledTaskRequest{
			ScheduleID:  "auto-collections",
			TriggeredAt: ts,
			Payload:     json.RawMessage(`{"manual":true}`),
		}), h))
		if !tResp.OK {
			t.Fatalf("unexpected run_scheduled_task error: %s", tResp.Error)
		}
		var tOut RunScheduledTaskResponse
		if err := json.Unmarshal(tResp.Data, &tOut); err != nil {
			t.Fatal(err)
		}
		if !tOut.OK || tOut.ItemsProcessed != 18 || tOut.Summary != "built collections for auto-collections" {
			t.Fatalf("unexpected RunScheduledTaskResponse: %+v", tOut)
		}

		eResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpOnEvent, nil, WireEventRequest{
			Event:      "playback.watched",
			OccurredAt: ts,
			MediaID:    "m-550",
			LibraryID:  "lib-films",
			ProfileID:  "prof-1",
			Payload:    map[string]any{"tmdb": "550", "watched": true},
		}), h))
		if !eResp.OK {
			t.Fatalf("unexpected on_event error: %s", eResp.Error)
		}
		var eOut WireEventResponse
		if err := json.Unmarshal(eResp.Data, &eOut); err != nil {
			t.Fatal(err)
		}
		if !eOut.OK || !eOut.Handled || eOut.Summary != "scrobbled m-550" {
			t.Fatalf("unexpected EventResponse: %+v", eOut)
		}

		for _, tc := range []struct {
			op      string
			payload any
		}{
			{OpRunScheduledTask, RunScheduledTaskRequest{ScheduleID: "fail"}},
			{OpRunScheduledTask, nil},
			{OpOnEvent, WireEventRequest{Event: "fail"}},
			{OpOnEvent, nil},
		} {
			r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, tc.op, nil, tc.payload), h))
			if r.OK {
				t.Fatalf("expected failure for %s/%v", tc.op, tc.payload)
			}
		}
	})

	t.Run("metadata_search and metadata_fetch", func(t *testing.T) {
		h := WireHandler{
			MetadataSearch: func(_ map[string]string, req WireMetadataSearchRequest) (WireMetadataSearchResponse, error) {
				switch req.Query {
				case "fail":
					return WireMetadataSearchResponse{}, errors.New("meta search boom")
				case "nan":
					return WireMetadataSearchResponse{Candidates: []WireMetadataCandidate{{ExternalID: "x", Title: "X", Score: math.NaN()}}}, nil
				case "inf":
					return WireMetadataSearchResponse{Candidates: []WireMetadataCandidate{{ExternalID: "x", Title: "X", Score: math.Inf(-1)}}}, nil
				}
				return WireMetadataSearchResponse{
					Candidates: []WireMetadataCandidate{{
						ExternalID: "ext-900",
						Scheme:     "tmdb",
						Title:      req.Query,
						Year:       req.Year,
						Summary:    "Matched summary",
						ImageURL:   "https://art.example.test/900.jpg",
						Score:      0.95,
						Fields:     map[string]any{"mediaClass": req.MediaClass},
					}},
				}, nil
			},
			MetadataFetch: func(_ map[string]string, req WireMetadataFetchRequest) (WireMetadataFetchResponse, error) {
				if req.ExternalID == "fail" {
					return WireMetadataFetchResponse{}, errors.New("meta fetch boom")
				}
				return WireMetadataFetchResponse{
					ExternalID:  req.ExternalID,
					Title:       "Horizon",
					Year:        2024,
					Summary:     "Detailed synopsis in " + req.Locale,
					ImageURL:    "https://art.example.test/900-primary.jpg",
					ExternalIDs: map[string]string{"ext": req.ExternalID},
					Fields: []CatalogMetadataField{
						{Name: "studio", Type: "text", Text: "Example Pictures"},
						{Name: "rating", Type: "number", Number: 8.4},
					},
					Tags: []string{"sci-fi"},
				}, nil
			},
		}

		msResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpMetadataSearch, nil, WireMetadataSearchRequest{
			Query:       "Horizon",
			Year:        2024,
			MediaClass:  "video",
			ExternalIDs: map[string]string{"ext": "900"},
			Limit:       10,
		}), h))
		if !msResp.OK {
			t.Fatalf("unexpected metadata_search error: %s", msResp.Error)
		}
		var msOut WireMetadataSearchResponse
		if err := json.Unmarshal(msResp.Data, &msOut); err != nil {
			t.Fatal(err)
		}
		if len(msOut.Candidates) != 1 || msOut.Candidates[0].ExternalID != "ext-900" || msOut.Candidates[0].Score != 0.95 {
			t.Fatalf("unexpected MetadataSearchResponse: %+v", msOut)
		}

		mfResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpMetadataFetch, nil, WireMetadataFetchRequest{
			ExternalID: "ext-900",
			Scheme:     "tmdb",
			MediaID:    "m-900",
			Locale:     "en",
		}), h))
		if !mfResp.OK {
			t.Fatalf("unexpected metadata_fetch error: %s", mfResp.Error)
		}
		var mfOut WireMetadataFetchResponse
		if err := json.Unmarshal(mfResp.Data, &mfOut); err != nil {
			t.Fatal(err)
		}
		if mfOut.Title != "Horizon" || len(mfOut.Fields) != 2 || mfOut.Fields[0].Text != "Example Pictures" || len(mfOut.Tags) != 1 {
			t.Fatalf("unexpected MetadataFetchResponse: %+v", mfOut)
		}

		for _, tc := range []struct {
			op      string
			payload any
		}{
			{OpMetadataSearch, WireMetadataSearchRequest{Query: "fail"}},
			{OpMetadataSearch, WireMetadataSearchRequest{Query: "nan"}},
			{OpMetadataSearch, WireMetadataSearchRequest{Query: "inf"}},
			{OpMetadataSearch, nil},
			{OpMetadataFetch, WireMetadataFetchRequest{ExternalID: "fail"}},
			{OpMetadataFetch, nil},
		} {
			r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, tc.op, nil, tc.payload), h))
			if r.OK {
				t.Fatalf("expected failure for %s/%v", tc.op, tc.payload)
			}
		}
	})

	t.Run("write_sidecar", func(t *testing.T) {
		h := WireHandler{
			WriteSidecar: func(_ map[string]string, req WriteSidecarRequest) (WriteSidecarResponse, error) {
				if req.MediaID == "fail" {
					return WriteSidecarResponse{}, errors.New("write sidecar failed")
				}
				return WriteSidecarResponse{
					Filename:    "movie.nfo",
					ContentType: "application/xml",
					Format:      req.Format,
					Body:        "<movie><title>" + req.Title + "</title></movie>",
				}, nil
			},
		}

		wsResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpWriteSidecar, nil, WriteSidecarRequest{
			MediaID:    "m-1",
			MediaClass: "video",
			Format:     "nfo",
			Title:      "Horizon",
			Year:       2024,
			Locale:     "en",
		}), h))
		if !wsResp.OK {
			t.Fatalf("unexpected write_sidecar error: %s", wsResp.Error)
		}
		var wsOut WriteSidecarResponse
		if err := json.Unmarshal(wsResp.Data, &wsOut); err != nil {
			t.Fatal(err)
		}
		if wsOut.Filename != "movie.nfo" || wsOut.Format != "nfo" || wsOut.Body != "<movie><title>Horizon</title></movie>" {
			t.Fatalf("unexpected WriteSidecarResponse: %+v", wsOut)
		}

		for _, tc := range []any{
			WriteSidecarRequest{MediaID: "fail"},
			nil,
		} {
			r := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpWriteSidecar, nil, tc), h))
			if r.OK {
				t.Fatalf("expected failure for write_sidecar/%v", tc)
			}
		}
	})
}

func TestParseFilenameContextAndMediaFields(t *testing.T) {
	date := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	h := WireHandler{
		ParseFilename: func(_ map[string]string, req ParseFilenameRequest) (ParseFilenameResponse, error) {
			if req.Context.DirectoryMediaFileCount != DirectoryMediaFileCountSingle {
				t.Fatalf("DirectoryMediaFileCount = %q, want %q", req.Context.DirectoryMediaFileCount, DirectoryMediaFileCountSingle)
			}
			if req.Context.FamilyScope != "tv-anime" {
				t.Fatalf("FamilyScope = %q, want tv-anime", req.Context.FamilyScope)
			}
			return ParseFilenameResponse{
				Matched: true,
				Parsed:  ParsedMedia{Title: "Sample", Class: "episode"},
				MediaFields: []ParsedTextField{
					{Name: "release_group", Text: "Fansub"},
				},
				TypedMediaFields: []ParsedField{
					{Name: "air_date", Date: date},
					{Name: "edition", Text: "Director's Cut"},
				},
			}, nil
		},
	}

	raw := makeABIRequest(t, ABIVersion, OpParseFilename, nil, ParseFilenameRequest{
		Path: "/media/Sample.mkv",
		Context: ParseContext{
			DirectoryMediaFileCount: DirectoryMediaFileCountSingle,
			FamilyScope:             "tv-anime",
		},
	})
	resp := decodeABIResponse(t, WireDispatch(raw, h))
	if !resp.OK {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
	var out ParseFilenameResponse
	if err := json.Unmarshal(resp.Data, &out); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !out.Matched || len(out.MediaFields) != 1 || out.MediaFields[0].Text != "Fansub" {
		t.Fatalf("unexpected MediaFields: %+v", out)
	}
	if len(out.TypedMediaFields) != 2 || !out.TypedMediaFields[0].Date.Equal(date) || out.TypedMediaFields[1].Text != "Director's Cut" {
		t.Fatalf("unexpected TypedMediaFields: %+v", out)
	}
}

func TestDispatchLibrarySetupOps(t *testing.T) {
	t.Run("validate_library_setup", func(t *testing.T) {
		h := WireHandler{
			ValidateLibrarySetup: func(cfg map[string]string, req ValidateLibrarySetupRequest) (ValidateLibrarySetupResponse, error) {
				if cfg["env"] != "test" || req.TypeID != "iptv" || len(req.Input.Values) != 1 {
					t.Fatalf("unexpected request: cfg=%v req=%+v", cfg, req)
				}
				if req.Input.Values[0].Headers[0].Name != "Authorization" {
					t.Fatalf("unexpected headers: %+v", req.Input.Values[0].Headers)
				}
				return ValidateLibrarySetupResponse{
					Refusals: []LibrarySetupRefusal{
						{Field: "playlist", Index: -1, Code: "rejected"},
					},
				}, nil
			},
		}
		raw := makeABIRequest(t, ABIVersion, OpValidateLibrarySetup, map[string]string{"env": "test"}, ValidateLibrarySetupRequest{
			TypeID: "iptv",
			Input: LibrarySetupInput{
				Folders: []string{"/tv"},
				Values: []LibrarySetupValue{
					{
						Name:    "playlist",
						Value:   "https://example.invalid/list.m3u",
						Values:  []string{"news", "sports"},
						Headers: []LibrarySetupHeader{{Name: "Authorization", Value: "Bearer tok"}},
					},
				},
			},
		})
		resp := decodeABIResponse(t, WireDispatch(raw, h))
		if !resp.OK {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
		var out ValidateLibrarySetupResponse
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(out.Refusals) != 1 || out.Refusals[0].Field != "playlist" || out.Refusals[0].Code != "rejected" {
			t.Fatalf("unexpected refusals: %+v", out.Refusals)
		}

		// Error propagation and bad payload.
		hErr := WireHandler{
			ValidateLibrarySetup: func(map[string]string, ValidateLibrarySetupRequest) (ValidateLibrarySetupResponse, error) {
				return ValidateLibrarySetupResponse{}, errors.New("validator failed")
			},
		}
		errResp := decodeABIResponse(t, WireDispatch(raw, hErr))
		if errResp.OK || !strings.Contains(errResp.Error, "validator failed") {
			t.Fatalf("got %+v, want validator failed", errResp)
		}
		badResp := decodeABIResponse(t, WireDispatch(makeABIRequest(t, ABIVersion, OpValidateLibrarySetup, nil, nil), h))
		if badResp.OK {
			t.Fatal("expected error for null payload")
		}
	})

	t.Run("apply_library_setup", func(t *testing.T) {
		h := WireHandler{
			ApplyLibrarySetup: func(_ map[string]string, req ApplyLibrarySetupRequest) (ApplyLibrarySetupResponse, error) {
				if req.LibraryID != "lib-1" || req.TypeID != "iptv" {
					t.Fatalf("unexpected request: %+v", req)
				}
				return ApplyLibrarySetupResponse{
					Refused: []LibrarySetupRefusal{
						{Field: "groups", Index: 1, Code: "rejected"},
					},
				}, nil
			},
		}
		raw := makeABIRequest(t, ABIVersion, OpApplyLibrarySetup, nil, ApplyLibrarySetupRequest{
			LibraryID: "lib-1",
			TypeID:    "iptv",
			Input:     LibrarySetupInput{Values: []LibrarySetupValue{{Name: "groups", Values: []string{"news", "bad"}}}},
		})
		resp := decodeABIResponse(t, WireDispatch(raw, h))
		if !resp.OK {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
		var out ApplyLibrarySetupResponse
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(out.Refused) != 1 || out.Refused[0].Index != 1 {
			t.Fatalf("unexpected refused: %+v", out.Refused)
		}

		hErr := WireHandler{
			ApplyLibrarySetup: func(map[string]string, ApplyLibrarySetupRequest) (ApplyLibrarySetupResponse, error) {
				return ApplyLibrarySetupResponse{}, errors.New("apply failed")
			},
		}
		errResp := decodeABIResponse(t, WireDispatch(raw, hErr))
		if errResp.OK || !strings.Contains(errResp.Error, "apply failed") {
			t.Fatalf("got %+v, want apply failed", errResp)
		}
	})
}

func TestDispatchLiveSourceOps(t *testing.T) {
	t.Run("live_lineup", func(t *testing.T) {
		h := WireHandler{
			LiveLineup: func(_ map[string]string, req LiveLineupRequest) (LiveLineupResponse, error) {
				if req.LibraryID != "lib-live" {
					t.Fatalf("LibraryID = %q, want lib-live", req.LibraryID)
				}
				return LiveLineupResponse{
					Sources: []LiveSource{
						{Key: "ch-1", Number: "7.1", Title: "Local News", Locator: "loc-1", MaxTunes: 2},
					},
				}, nil
			},
		}
		raw := makeABIRequest(t, ABIVersion, OpLiveLineup, nil, LiveLineupRequest{LibraryID: "lib-live"})
		resp := decodeABIResponse(t, WireDispatch(raw, h))
		if !resp.OK {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
		var out LiveLineupResponse
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(out.Sources) != 1 || out.Sources[0].Key != "ch-1" || out.Sources[0].MaxTunes != 2 {
			t.Fatalf("unexpected lineup: %+v", out.Sources)
		}
	})

	t.Run("live_schedule", func(t *testing.T) {
		from := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
		to := from.Add(2 * time.Hour)
		h := WireHandler{
			LiveSchedule: func(_ map[string]string, req LiveScheduleRequest) (LiveScheduleResponse, error) {
				if !req.Window.From.Equal(from) || !req.Window.To.Equal(to) {
					t.Fatalf("unexpected window: %+v", req.Window)
				}
				return LiveScheduleResponse{
					Slots: []ScheduleSlot{
						{
							SourceKey: "ch-1",
							Start:     from,
							End:       to,
							Title:     "Noon Report",
							Tags:      []string{"news"},
							Rating:    "TV-G",
						},
					},
				}, nil
			},
		}
		raw := makeABIRequest(t, ABIVersion, OpLiveSchedule, nil, LiveScheduleRequest{
			LibraryID: "lib-live",
			Window:    ScheduleWindow{From: from, To: to},
		})
		resp := decodeABIResponse(t, WireDispatch(raw, h))
		if !resp.OK {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
		var out LiveScheduleResponse
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(out.Slots) != 1 || out.Slots[0].Title != "Noon Report" || out.Slots[0].Rating != "TV-G" {
			t.Fatalf("unexpected schedule: %+v", out.Slots)
		}
	})

	t.Run("live_resolve", func(t *testing.T) {
		h := WireHandler{
			LiveResolve: func(_ map[string]string, req LiveResolveRequest) (LiveResolveResponse, error) {
				if req.Locator == "bound" {
					return LiveResolveResponse{
						Origin: LiveOrigin{
							PeerBindingID: "abcdefghijklmnopqrstuv",
							RequestTarget: "/stream/7.1",
							Headers:       []OriginHeader{{Name: "User-Agent", Value: "Beamfall"}},
						},
					}, nil
				}
				return LiveResolveResponse{
					Origin: LiveOrigin{
						URL:     "https://origin.example.invalid/live.m3u8",
						Headers: []OriginHeader{{Name: "Authorization", Value: "Bearer secret"}},
					},
				}, nil
			},
		}
		raw := makeABIRequest(t, ABIVersion, OpLiveResolve, nil, LiveResolveRequest{LibraryID: "lib-live", Locator: "bound"})
		resp := decodeABIResponse(t, WireDispatch(raw, h))
		if !resp.OK {
			t.Fatalf("unexpected error: %s", resp.Error)
		}
		var out LiveResolveResponse
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if out.Origin.PeerBindingID != "abcdefghijklmnopqrstuv" || out.Origin.RequestTarget != "/stream/7.1" || len(out.Origin.Headers) != 1 {
			t.Fatalf("unexpected bound origin: %+v", out.Origin)
		}

		hErr := WireHandler{
			LiveResolve: func(map[string]string, LiveResolveRequest) (LiveResolveResponse, error) {
				return LiveResolveResponse{}, errors.New("unknown locator")
			},
		}
		errResp := decodeABIResponse(t, WireDispatch(raw, hErr))
		if errResp.OK || !strings.Contains(errResp.Error, "unknown locator") {
			t.Fatalf("got %+v, want unknown locator", errResp)
		}
	})
}

func TestDispatchScrobbleAndImportOps(t *testing.T) {
	watchedAt := time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC)

	t.Run("scrobble_submit", func(t *testing.T) {
		raw := makeABIRequest(t, ABIVersion, OpScrobbleSubmit, map[string]string{"env": "prod"}, ScrobbleSubmitRequest{
			Service: "trakt",
			Event: ScrobbleWatchedEvent{
				ProfileID:  "prof-1",
				MediaID:    "media-1",
				LibraryID:  "lib-1",
				Class:      "video",
				TargetHint: "standalone",
				Title:      "The Matrix",
				Year:       1999,
				ExternalIDs: []ScrobbleExternalID{
					{Scheme: "tmdb", Value: "603"},
				},
				WatchedAt: watchedAt,
			},
			Identity:     ScrobbleExternalID{Scheme: "tmdb", Value: "603"},
			Secret:       "tok-secret",
			AccountLabel: "alice",
		})

		unhandled := decodeABIResponse(t, WireDispatch(raw, WireHandler{}))
		if unhandled.OK || !strings.Contains(unhandled.Error, "unsupported operation") {
			t.Fatalf("unset handler = %+v, want unsupported operation", unhandled)
		}

		h := WireHandler{
			ScrobbleSubmit: func(cfg map[string]string, req ScrobbleSubmitRequest) (ScrobbleSubmitResponse, error) {
				if cfg["env"] != "prod" {
					t.Fatalf("cfg = %+v, want env=prod", cfg)
				}
				if req.Service != "trakt" || req.Identity.Scheme != "tmdb" || req.Identity.Value != "603" || req.Event.Title != "The Matrix" {
					t.Fatalf("unexpected request: %+v", req)
				}
				return ScrobbleSubmitResponse{Accepted: true, Message: "scrobbled"}, nil
			},
		}
		resp := decodeABIResponse(t, WireDispatch(raw, h))
		if !resp.OK {
			t.Fatalf("WireDispatch failed: %+v", resp)
		}
		var out ScrobbleSubmitResponse
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if !out.Accepted || out.Message != "scrobbled" {
			t.Fatalf("unexpected response: %+v", out)
		}

		hErr := WireHandler{
			ScrobbleSubmit: func(map[string]string, ScrobbleSubmitRequest) (ScrobbleSubmitResponse, error) {
				return ScrobbleSubmitResponse{}, errors.New("upstream 429")
			},
		}
		errResp := decodeABIResponse(t, WireDispatch(raw, hErr))
		if errResp.OK || !strings.Contains(errResp.Error, "upstream 429") {
			t.Fatalf("got %+v, want upstream 429", errResp)
		}
	})

	t.Run("import_items", func(t *testing.T) {
		raw := makeABIRequest(t, ABIVersion, OpImportItems, map[string]string{"mode": "dry"}, ImportItemsRequest{
			ImporterID: "plex",
			Input:      "export-file",
			Categories: []string{"watch-state", "ratings"},
			ExportBody: "<MediaContainer/>",
			Conflict:   "additive",
			Cursor:     "page-1",
		})

		unhandled := decodeABIResponse(t, WireDispatch(raw, WireHandler{}))
		if unhandled.OK || !strings.Contains(unhandled.Error, "unsupported operation") {
			t.Fatalf("unset handler = %+v, want unsupported operation", unhandled)
		}

		watched := true
		rating := 9.0
		h := WireHandler{
			ImportItems: func(cfg map[string]string, req ImportItemsRequest) (ImportItemsResponse, error) {
				if cfg["mode"] != "dry" {
					t.Fatalf("cfg = %+v, want mode=dry", cfg)
				}
				if req.ImporterID != "plex" || req.Input != "export-file" || len(req.Categories) != 2 || req.Cursor != "page-1" {
					t.Fatalf("unexpected request: %+v", req)
				}
				return ImportItemsResponse{
					Items: []ImportedItem{
						{
							Category:    "watch-state",
							Path:        "/media/movies/The Matrix (1999).mkv",
							ExternalIDs: map[string]string{"imdb": "tt0133093"},
							Title:       "The Matrix",
							Year:        1999,
							MediaClass:  "video",
							Watched:     &watched,
							WatchedAt:   &watchedAt,
							Rating:      &rating,
						},
						{
							Category: "item-state",
							FeedURL:  "https://example.com/feed.xml",
							GUID:     "ep-42",
							Played:   &watched,
						},
					},
					NextCursor: "page-2",
				}, nil
			},
		}
		resp := decodeABIResponse(t, WireDispatch(raw, h))
		if !resp.OK {
			t.Fatalf("WireDispatch failed: %+v", resp)
		}
		var out ImportItemsResponse
		if err := json.Unmarshal(resp.Data, &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(out.Items) != 2 ||
			out.Items[0].Category != "watch-state" ||
			out.Items[0].Path != "/media/movies/The Matrix (1999).mkv" ||
			out.Items[1].Category != "item-state" ||
			out.Items[1].FeedURL != "https://example.com/feed.xml" ||
			out.Items[1].GUID != "ep-42" ||
			out.NextCursor != "page-2" {
			t.Fatalf("unexpected response: %+v", out)
		}

		hErr := WireHandler{
			ImportItems: func(map[string]string, ImportItemsRequest) (ImportItemsResponse, error) {
				return ImportItemsResponse{}, errors.New("corrupt export")
			},
		}
		errResp := decodeABIResponse(t, WireDispatch(raw, hErr))
		if errResp.OK || !strings.Contains(errResp.Error, "corrupt export") {
			t.Fatalf("got %+v, want corrupt export", errResp)
		}
	})
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestRunIOAndRun(t *testing.T) {
	h := WireHandler{
		RunAction: func(_ map[string]string, req RunActionRequest) (RunActionResponse, error) {
			return RunActionResponse{Summary: "ok:" + req.ActionID}, nil
		},
	}
	in := makeABIRequest(t, ABIVersion, OpRunAction, nil, RunActionRequest{ActionID: "ping"})
	var out bytes.Buffer
	if err := runIO(bytes.NewReader(in), &out, h); err != nil {
		t.Fatalf("runIO: %v", err)
	}
	resp := decodeABIResponse(t, out.Bytes())
	if !resp.OK {
		t.Fatalf("unexpected response: %+v", resp)
	}

	// Read failure writes an error ABIResponse.
	out.Reset()
	if err := runIO(failingReader{}, &out, h); err == nil {
		t.Fatal("expected error from failingReader")
	}
	errResp := decodeABIResponse(t, out.Bytes())
	if errResp.OK || !strings.Contains(errResp.Error, "read stdin") {
		t.Fatalf("got %+v, want read stdin error", errResp)
	}

	// Oversized input writes an error ABIResponse.
	out.Reset()
	oversized := bytes.NewReader(make([]byte, maxABIInputBytes+1))
	if err := runIO(oversized, &out, h); err == nil {
		t.Fatal("expected error for oversized stdin")
	}
	overResp := decodeABIResponse(t, out.Bytes())
	if overResp.OK || !strings.Contains(overResp.Error, "exceeds") {
		t.Fatalf("got %+v, want exceeds error", overResp)
	}

	// Exercise WireRun(h) with redirected stdio pipes.
	origIn, origOut := os.Stdin, os.Stdout
	rIn, wIn, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin = rIn
	os.Stdout = wOut
	defer func() {
		os.Stdin = origIn
		os.Stdout = origOut
	}()

	if _, err := wIn.Write(in); err != nil {
		t.Fatal(err)
	}
	_ = wIn.Close()

	WireRun(h)
	_ = wOut.Close()

	var pipedOut bytes.Buffer
	if _, err := pipedOut.ReadFrom(rOut); err != nil {
		t.Fatal(err)
	}
	_ = rOut.Close()
	_ = rIn.Close()

	runResp := decodeABIResponse(t, pipedOut.Bytes())
	if !runResp.OK {
		t.Fatalf("WireRun response = %+v, want OK", runResp)
	}
}
