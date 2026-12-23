//go:build !wasip1 || !wasm

package abiv1

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestWireDispatch(t *testing.T) {
	out := Dispatch([]byte(`{"abiVersion":1,"operation":"score_candidate","payload":{"candidate":{"SeasonCount":3}}}`), Handler{
		ScoreCandidate: func(_ map[string]string, in ScoreCandidateRequest) (ScoreCandidateResponse, error) {
			return ScoreCandidateResponse{Score: float64(in.Candidate.SeasonCount)}, nil
		},
	})
	var result ABIResponse
	if json.Unmarshal(out, &result) != nil || !result.OK || string(result.Data) != `{"score":3}` {
		t.Fatalf("%s", out)
	}
}

func TestHostRouting(t *testing.T) {
	stop := errors.New("test host")
	var method string
	defer SetTestHostCall(func(raw []byte) ([]byte, error) {
		var req HostCallRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			t.Fatal(err)
		}
		method = req.Method
		return nil, stop
	})()
	check := func(want string, err error) {
		t.Helper()
		if !errors.Is(err, stop) || method != want {
			t.Fatalf("%s: got %s, %v", want, method, err)
		}
		method = ""
	}
	check(MethodLog, Log("info", "test", nil))
	_, err := HTTPRequestCall(HTTPRequest{URL: "https://example.test"})
	check(MethodHTTPRequest, err)
	_, err = StateGet("key")
	check(MethodStateGet, err)
	check(MethodStatePut, StatePut("key", json.RawMessage("1")))
	check(MethodStateDelete, StateDelete("key"))
	_, err = StateList("", 1)
	check(MethodStateList, err)
	_, err = LookupExternalIDs("p", nil)
	check(MethodLookupExternalIDs, err)
	_, err = ListExtensions("slot")
	check(MethodExtensionList, err)
	_, err = InvokeExtension("child", "slot", "lookup", nil)
	check(MethodExtensionInvoke, err)
	_, err = CatalogSearch("q", "l", "p", 1)
	check(MethodCatalogSearch, err)
	_, err = CatalogGetMedia("m", "p")
	check(MethodCatalogGetMedia, err)
	check(MethodCatalogWriteMetadata, CatalogWriteMetadata("m", []MetadataFieldWrite{{Name: "title", Type: "text", Text: "A"}}))
	_, err = CatalogCreateCollection("l", "A", "")
	check(MethodCatalogCreateCollection, err)
	check(MethodCatalogAddCollectionMedia, CatalogAddCollectionMedia("col", []string{"m"}))
	check(MethodCatalogSetArtwork, CatalogSetArtwork("m", "primary", []byte("image")))
	check(MethodCatalogWriteMarkers, CatalogWriteMarkers("m", "detector", []MarkerWrite{{Title: "Start"}}))
	_, err = PlaybackReadState("p", "m")
	check(MethodPlaybackReadState, err)
	check(MethodPlaybackSetWatched, PlaybackSetWatched("p", "m", true))
}
