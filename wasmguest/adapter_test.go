//go:build !wasip1 || !wasm

package wasmguest

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func assertJSON(t *testing.T, raw []byte, want string) {
	t.Helper()
	var a, b any
	if json.Unmarshal(raw, &a) != nil || json.Unmarshal([]byte(want), &b) != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("got %s, want %s", raw, want)
	}
}

// Exercise the original Go types against literal Core payloads. Round-tripping
// through the same guest types on both sides can hide incorrect JSON tags.
func TestLegacyDispatch(t *testing.T) {
	h := Handler{
		ParseFilenameBatch: func(_ map[string]string, req ParseFilenameBatchRequest) (ParseFilenameBatchResponse, error) {
			if req.Items[0].Context.FamilyScope != "tv" {
				t.Fatal(req)
			}
			return ParseFilenameBatchResponse{Items: []ParseFilenameResponse{}}, nil
		},
		ScoreCandidate: func(_ map[string]string, req ScoreCandidateRequest) (ScoreCandidateResponse, error) {
			return ScoreCandidateResponse{Score: req.Candidate.Popularity}, nil
		},
		ScoreCandidateBatch: func(_ map[string]string, req ScoreCandidateBatchRequest) (ScoreCandidateBatchResponse, error) {
			return ScoreCandidateBatchResponse{Items: []ScoreCandidateResponse{{Score: req.Items[0].Candidate.Popularity}}}, nil
		},
		HandleExtension: func(_ map[string]string, req HandleExtensionRequest) (HandleExtensionResponse, error) {
			if req.Operation != "lookup" {
				t.Fatal(req)
			}
			return HandleExtensionResponse{Payload: req.Payload}, nil
		},
		SubtitleSearch: func(_ map[string]string, req SubtitleSearchRequest) (SubtitleSearchResponse, error) {
			return SubtitleSearchResponse{Results: []SubtitleResult{{FileID: req.Sequence, Language: "fr", Name: "cut", Score: 3, HashMatched: true}}}, nil
		},
		SubtitleDownload: func(_ map[string]string, req SubtitleDownloadRequest) (SubtitleDownloadResponse, error) {
			return SubtitleDownloadResponse{Data: []byte(req.FileID), Format: "srt"}, nil
		},
		RunScheduledTask: func(_ map[string]string, req ScheduledTaskRequest) (ScheduledTaskResponse, error) {
			if !req.Manual {
				t.Fatal(req)
			}
			return ScheduledTaskResponse{Summary: req.TaskID}, nil
		},
		OnEvent: func(_ map[string]string, req EventRequest) (EventResponse, error) {
			if !req.Watched || req.EventKind != "media.watched" || req.ProfileID != "owner" {
				t.Fatal(req)
			}
			return EventResponse{Handled: true, Summary: req.Title}, nil
		},
		MetadataSearch: func(_ map[string]string, req MetadataSearchRequest) (MetadataSearchResponse, error) {
			return MetadataSearchResponse{Candidates: []MetadataCandidate{{Title: req.Query, ExternalID: "1", Confidence: 0.5, ArtworkURL: "url"}}}, nil
		},
		MetadataFetch: func(_ map[string]string, req MetadataFetchRequest) (MetadataFetchResponse, error) {
			return MetadataFetchResponse{Title: req.Locale, Artwork: []MetadataArtwork{{Slot: "backdrop", URL: "wide"}, {Slot: "poster", URL: "url"}},
				Fields: map[string]any{"a": "text", "b": 2, "c": true, "d": 0.5, "e": time.Unix(0, 0).UTC()}}, nil
		},
	}
	for _, tc := range []struct{ op, input, output string }{
		{OpParseFilenameBatch, `{"items":[{"context":{"familyScope":"tv"}}]}`, `{"results":[]}`},
		{OpScoreCandidate, `{"candidate":{"Popularity":0.5}}`, `{"score":0.5}`},
		{OpScoreCandidateBatch, `{"items":[{"candidate":{"Popularity":0.2}}]}`, `{"scores":[0.2]}`},
		{OpHandleExtension, `{"interface":"lookup","input":{"x":1}}`, `{"ok":true,"output":{"x":1}}`},
		{OpSubtitleSearch, `{"sequence":2}`, `{"results":[{"fileId":"2","language":"fr","release":"cut","rating":3,"hashMatch":true}]}`},
		{OpSubtitleDownload, `{"fileId":"abc"}`, `{"contentBase64":"YWJj","format":"srt"}`},
		{OpRunScheduledTask, `{"scheduleID":"sync","payload":{"manual":true}}`, `{"ok":true,"summary":"sync"}`},
		{OpOnEvent, `{"event":"playback.watched","profileID":"owner","payload":{"title":"A","profileID":"spoof"}}`, `{"ok":true,"handled":true,"summary":"A"}`},
		{OpMetadataSearch, `{"query":"film"}`, `{"candidates":[{"externalID":"1","title":"film","score":0.5,"imageURL":"url"}]}`},
		{OpMetadataFetch, `{"externalID":"id","locale":"en"}`, `{"externalID":"id","title":"en","imageURL":"url","fields":[{"name":"a","type":"text","text":"text"},{"name":"b","type":"number","number":2},{"name":"c","type":"flag","flag":true},{"name":"d","type":"number","number":0.5},{"name":"e","type":"date","date":"1970-01-01T00:00:00Z"}]}`},
	} {
		t.Run(tc.op, func(t *testing.T) {
			resp := decodeABIResponse(t, Dispatch(makeABIRequest(t, 1, tc.op, nil, json.RawMessage(tc.input)), h))
			if !resp.OK {
				t.Fatal(resp.Error)
			}
			assertJSON(t, resp.Data, tc.output)
		})
	}
}

func TestLegacyHostCalls(t *testing.T) {
	for _, tc := range []struct{ body, request, response string }{
		{"abc", `"body":"abc"`, `"body":"abc"`},
		{"\xff", `"bodyBase64":"/w=="`, `"bodyBase64":"/w=="`},
	} {
		restore := mockHostSuccess(t, MethodHTTPRequest, func(payload json.RawMessage) {
			assertJSON(t, payload, `{"method":"POST","url":"https://example.test","headers":{"Accept":"text/plain"},`+tc.request+`}`)
		}, json.RawMessage(`{"statusCode":200,"headers":{"X":"Y"},`+tc.response+`}`))
		res, err := HTTPRequestCall(HTTPRequest{URL: "https://example.test", Method: "POST", Headers: map[string][]string{"Accept": {"text/plain"}, "empty": nil}, Body: []byte(tc.body)})
		restore()
		if err != nil || res.StatusCode != 200 || string(res.Body) != tc.body || res.Header["X"][0] != "Y" {
			t.Fatal(res, err)
		}
	}
	if _, err := HTTPRequestCall(HTTPRequest{Headers: map[string][]string{"X": {"1", "2"}}}); err == nil {
		t.Fatal("accepted repeated header")
	}
	restore := mockHostSuccess(t, MethodCatalogSearch, nil, json.RawMessage(`[{"id":"m","title":"A"}]`))
	items, err := CatalogSearch("a", "", "", 1)
	restore()
	if err != nil || len(items) != 1 || items[0].MediaID != "m" {
		t.Fatal(items, err)
	}
	restore = mockHostSuccess(t, MethodCatalogGetMedia, nil, json.RawMessage(`{"media":{"id":"m","title":"A"}}`))
	detail, err := CatalogGetMedia("m", "")
	restore()
	if err != nil || detail == nil || detail.MediaID != "m" {
		t.Fatal(detail, err)
	}
	restore = mockHostSuccess(t, MethodExtensionList, nil, json.RawMessage(`[{"extensionPointID":"other"},{"extensionPointID":"slot","childPluginID":"child"}]`))
	list, err := ListExtensions("slot")
	restore()
	if err != nil || len(list) != 1 || list[0].PluginID != "child" {
		t.Fatal(list, err)
	}
	restore = mockHostSuccess(t, MethodCatalogSetArtwork, func(payload json.RawMessage) {
		assertJSON(t, payload, `{"mediaID":"m","slot":"primary","imageBase64":"YWJj"}`)
	}, nil)
	defer restore()
	if err := CatalogSetArtwork("m", "primary", []byte("abc")); err != nil {
		t.Fatal(err)
	}
}
