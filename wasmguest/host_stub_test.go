//go:build !wasip1 || !wasm

package wasmguest

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func mockHostSuccess(t *testing.T, wantMethod string, checkReq func(json.RawMessage), respData any) func() {
	t.Helper()
	return SetTestHostCall(func(raw []byte) ([]byte, error) {
		var req HostCallRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			t.Fatalf("decode HostCallRequest: %v", err)
		}
		if req.Method != wantMethod {
			t.Fatalf("HostCall method = %q, want %q", req.Method, wantMethod)
		}
		if checkReq != nil {
			checkReq(req.Payload)
		}
		var data json.RawMessage
		if respData != nil {
			b, err := json.Marshal(respData)
			if err != nil {
				t.Fatalf("marshal mock host data: %v", err)
			}
			data = b
		}
		return json.Marshal(HostCallResponse{OK: true, Data: data})
	})
}

func TestHostCallHelpersAndMocks(t *testing.T) {
	// Without a test stub installed, rawHostCall fails closed.
	restoreNil := SetTestHostCall(nil)
	defer restoreNil()
	if err := Log("info", "unmocked", nil); !errors.Is(err, ErrHostUnavailable) {
		t.Fatalf("unmocked Log = %v, want ErrHostUnavailable", err)
	}

	t.Run("Log", func(t *testing.T) {
		restore := mockHostSuccess(t, MethodLog, func(payload json.RawMessage) {
			var req LogRequest
			if err := json.Unmarshal(payload, &req); err != nil {
				t.Fatal(err)
			}
			if req.Level != "info" || req.Message != "hello" || req.Fields["k"] != "v" {
				t.Fatalf("unexpected LogRequest: %+v", req)
			}
		}, nil)
		defer restore()
		if err := Log("", "hello", map[string]any{"k": "v"}); err != nil {
			t.Fatalf("Log: %v", err)
		}
		// Calling restore twice must be safe and idempotent.
		restore()
	})

	t.Run("WireHTTPRequestCall", func(t *testing.T) {
		if _, err := WireHTTPRequestCall(WireHTTPRequest{}); err == nil {
			t.Fatal("expected error for empty URL")
		}
		restore := mockHostSuccess(t, MethodHTTPRequest, func(payload json.RawMessage) {
			var req WireHTTPRequest
			if err := json.Unmarshal(payload, &req); err != nil {
				t.Fatal(err)
			}
			if req.Method != "GET" || req.URL != "https://api.example.test/v1/items" {
				t.Fatalf("unexpected method/URL: %+v", req)
			}
			if req.SecretHeaders["X-Api-Key"] != "api-key" || req.SecretQuery["token"] != "query-token" {
				t.Fatalf("unexpected secret bindings: headers=%v query=%v", req.SecretHeaders, req.SecretQuery)
			}
			if req.Headers["Accept"] != "application/json" || req.Body != "ping" {
				t.Fatalf("unexpected headers/body: %+v", req)
			}
		}, WireHTTPResponse{
			StatusCode: 200,
			Headers:    map[string]string{"Content-Type": "application/json"},
			Body:       `{"ok":true}`,
		})
		defer restore()

		resp, err := WireHTTPRequestCall(WireHTTPRequest{
			URL:           "https://api.example.test/v1/items",
			Headers:       map[string]string{"Accept": "application/json"},
			SecretHeaders: map[string]string{"X-Api-Key": "api-key"},
			SecretQuery:   map[string]string{"token": "query-token"},
			Body:          "ping",
		})
		if err != nil {
			t.Fatalf("HTTPRequestCall: %v", err)
		}
		if resp.StatusCode != 200 || resp.Headers["Content-Type"] != "application/json" || resp.Body != `{"ok":true}` {
			t.Fatalf("unexpected HTTPResponse: %+v", resp)
		}
	})

	t.Run("StateGet StatePut StateDelete StateList", func(t *testing.T) {
		now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

		if _, err := StateGet("  "); err == nil {
			t.Fatal("expected error on empty StateGet key")
		}
		if err := StatePut("", json.RawMessage(`{}`)); err == nil {
			t.Fatal("expected error on empty StatePut key")
		}
		if err := StatePut("k", json.RawMessage(`{bad`)); err == nil {
			t.Fatal("expected error on invalid StatePut JSON")
		}
		if err := StateDelete(""); err == nil {
			t.Fatal("expected error on empty StateDelete key")
		}
		if _, err := StateList("", -1); err == nil {
			t.Fatal("expected error on negative StateList limit")
		}

		// StateGet found (canonical {found, entry} envelope)
		r1 := mockHostSuccess(t, MethodStateGet, func(payload json.RawMessage) {
			var req StateGetRequest
			_ = json.Unmarshal(payload, &req)
			if req.Key != "cursor" {
				t.Fatalf("key = %q, want cursor", req.Key)
			}
		}, StateGetResponse{Found: true, Entry: &StateEntry{Key: "cursor", Value: json.RawMessage(`{"page":2}`), UpdatedAt: now}})
		entry, err := StateGet("cursor")
		r1()
		if err != nil || entry == nil || entry.Key != "cursor" || string(entry.Value) != `{"page":2}` {
			t.Fatalf("StateGet = %+v, %v", entry, err)
		}

		// StateGet not found (canonical {found: false} and null)
		rNotFound := mockHostSuccess(t, MethodStateGet, nil, StateGetResponse{Found: false})
		missingWrap, err := StateGet("missing")
		rNotFound()
		if err != nil || missingWrap != nil {
			t.Fatalf("missing StateGet (envelope) = %+v, %v, want (nil, nil)", missingWrap, err)
		}

		rNull := mockHostSuccess(t, MethodStateGet, nil, nil)
		missing, err := StateGet("missing")
		rNull()
		if err != nil || missing != nil {
			t.Fatalf("missing StateGet = %+v, %v, want (nil, nil)", missing, err)
		}

		// StatePut
		rPut := mockHostSuccess(t, MethodStatePut, func(payload json.RawMessage) {
			var req StatePutRequest
			_ = json.Unmarshal(payload, &req)
			if req.Key != "cursor" || string(req.Value) != `{"page":3}` {
				t.Fatalf("unexpected StatePutRequest: %+v", req)
			}
		}, nil)
		if err := StatePut("cursor", json.RawMessage(`{"page":3}`)); err != nil {
			t.Fatalf("StatePut: %v", err)
		}
		rPut()

		// StateDelete
		rDel := mockHostSuccess(t, MethodStateDelete, func(payload json.RawMessage) {
			var req StateDeleteRequest
			_ = json.Unmarshal(payload, &req)
			if req.Key != "cursor" {
				t.Fatalf("unexpected StateDeleteRequest: %+v", req)
			}
		}, nil)
		if err := StateDelete("cursor"); err != nil {
			t.Fatalf("StateDelete: %v", err)
		}
		rDel()

		// StateList bare array
		wantEntries := []StateEntry{{Key: "item/1", Value: json.RawMessage(`1`), UpdatedAt: now}}
		rListArr := mockHostSuccess(t, MethodStateList, func(payload json.RawMessage) {
			var req StateListRequest
			_ = json.Unmarshal(payload, &req)
			if req.Prefix != "item/" || req.Limit != 10 {
				t.Fatalf("unexpected StateListRequest: %+v", req)
			}
		}, wantEntries)
		gotArr, err := StateList("item/", 10)
		rListArr()
		if err != nil || !reflect.DeepEqual(gotArr, wantEntries) {
			t.Fatalf("StateList array = %+v, %v", gotArr, err)
		}

		// StateList wrapped {entries: [...]} and null
		rListObj := mockHostSuccess(t, MethodStateList, nil, map[string]any{"entries": wantEntries})
		gotObj, err := StateList("item/", 10)
		rListObj()
		if err != nil || !reflect.DeepEqual(gotObj, wantEntries) {
			t.Fatalf("StateList wrapper = %+v, %v", gotObj, err)
		}

		rListNull := mockHostSuccess(t, MethodStateList, nil, nil)
		gotNull, err := StateList("", 0)
		rListNull()
		if err != nil || gotNull != nil {
			t.Fatalf("StateList null = %+v, %v", gotNull, err)
		}
	})

	t.Run("LookupExternalIDs", func(t *testing.T) {
		r := mockHostSuccess(t, MethodLookupExternalIDs, func(payload json.RawMessage) {
			var req WireExternalIDLookupRequest
			_ = json.Unmarshal(payload, &req)
			if req.ProfileID != "prof-1" || len(req.Queries) != 1 || req.Queries[0].Scheme != "tmdb" || req.Queries[0].Value != "550" {
				t.Fatalf("unexpected ExternalIDLookupRequest: %+v", req)
			}
		}, ExternalIDLookupResponse{Matches: map[string]string{"tmdb:550": "media-550"}})
		matches, err := LookupExternalIDs("prof-1", []ExternalIDQuery{{Scheme: "tmdb", Value: "550"}})
		r()
		if err != nil || matches["tmdb:550"] != "media-550" {
			t.Fatalf("LookupExternalIDs = %v, %v", matches, err)
		}

		rNil := mockHostSuccess(t, MethodLookupExternalIDs, nil, nil)
		emptyMatches, err := LookupExternalIDs("", nil)
		rNil()
		if err != nil || emptyMatches == nil || len(emptyMatches) != 0 {
			t.Fatalf("LookupExternalIDs nil = %v, %v", emptyMatches, err)
		}
	})

	t.Run("WireListExtensions and InvokeExtension", func(t *testing.T) {
		want := []WireExtensionDescriptor{{
			PluginID:         "child-meta",
			ExtensionPointID: "metadata-slot",
			Interface:        "beamfall.metadata",
			InterfaceVersion: "1.0.0",
			Title:            "Child Metadata",
		}}
		rList := mockHostSuccess(t, MethodExtensionList, func(payload json.RawMessage) {
			var req ExtensionListRequest
			_ = json.Unmarshal(payload, &req)
			if req.ExtensionPointID != "metadata-slot" {
				t.Fatalf("unexpected ExtensionListRequest: %+v", req)
			}
		}, WireExtensionListResult{Extensions: append([]WireExtensionDescriptor{{ExtensionPointID: "other"}}, want...)})
		got, err := WireListExtensions(" metadata-slot ")
		rList()
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("WireListExtensions = %+v, %v", got, err)
		}

		rArr := mockHostSuccess(t, MethodExtensionList, nil, want)
		gotArr, err := WireListExtensions("")
		rArr()
		if err != nil || !reflect.DeepEqual(gotArr, want) {
			t.Fatalf("WireListExtensions array = %+v, %v", gotArr, err)
		}

		rNull := mockHostSuccess(t, MethodExtensionList, nil, nil)
		gotNull, err := WireListExtensions("")
		rNull()
		if err != nil || gotNull != nil {
			t.Fatalf("WireListExtensions null = %+v, %v", gotNull, err)
		}

		if _, err := InvokeExtension("", "slot", "op", nil); err == nil {
			t.Fatal("expected error for missing childPluginID")
		}
		if _, err := InvokeExtension("child", "slot", "op", json.RawMessage("{bad")); err == nil {
			t.Fatal("expected error for invalid payload JSON")
		}

		rInv := mockHostSuccess(t, MethodExtensionInvoke, func(payload json.RawMessage) {
			var req WireExtensionInvokeRequest
			_ = json.Unmarshal(payload, &req)
			if req.ChildPluginID != "child-meta" || req.ExtensionPointID != "metadata-slot" || req.Interface != "enrich" || string(req.Input) != `{"id":"1"}` {
				t.Fatalf("unexpected ExtensionInvokeRequest: %+v", req)
			}
		}, ExtensionInvokeResponse{OK: true, Output: json.RawMessage(`{"score":1}`)})
		invData, err := InvokeExtension("child-meta", "metadata-slot", "enrich", json.RawMessage(`{"id":"1"}`))
		rInv()
		if err != nil || string(invData) != `{"score":1}` {
			t.Fatalf("InvokeExtension = %s, %v", string(invData), err)
		}

		rInvErr := mockHostSuccess(t, MethodExtensionInvoke, nil, ExtensionInvokeResponse{OK: false, Error: "child failed"})
		if _, err := InvokeExtension("child-meta", "metadata-slot", "enrich", json.RawMessage(`{"id":"1"}`)); err == nil || !strings.Contains(err.Error(), "child failed") {
			rInvErr()
			t.Fatalf("InvokeExtension error = %v, want child failed", err)
		}
		rInvErr()

		rInvEmpty := mockHostSuccess(t, MethodExtensionInvoke, nil, nil)
		invEmpty, err := InvokeExtension("child-meta", "metadata-slot", "", nil)
		rInvEmpty()
		if err != nil || invEmpty != nil {
			t.Fatalf("InvokeExtension empty = %v, %v", invEmpty, err)
		}
	})

	t.Run("WireCatalogSearch and WireCatalogGetMedia", func(t *testing.T) {
		if _, err := WireCatalogSearch("q", "", "", -1); err == nil {
			t.Fatal("expected error for negative WireCatalogSearch limit")
		}
		if _, err := WireCatalogGetMedia("  ", ""); err == nil {
			t.Fatal("expected error for empty WireCatalogGetMedia mediaID")
		}

		wantSummaries := []WireCatalogMediaSummary{{
			MediaID:         "m-1",
			LibraryID:       "lib-1",
			Title:           "Horizon",
			Year:            2024,
			MediaClass:      "video",
			DurationSeconds: 5400,
			Sequence:        "1",
			Index:           2,
			ExternalIDs:     map[string]string{"tmdb": "550"},
		}}

		// Bare array response
		rArr := mockHostSuccess(t, MethodCatalogSearch, func(payload json.RawMessage) {
			var req CatalogSearchRequest
			_ = json.Unmarshal(payload, &req)
			if req.Query != "horizon" || req.LibraryID != "lib-1" || req.ProfileID != "prof-1" || req.Limit != 25 {
				t.Fatalf("unexpected CatalogSearchRequest: %+v", req)
			}
		}, wantSummaries)
		gotArr, err := WireCatalogSearch(" horizon ", " lib-1 ", " prof-1 ", 25)
		rArr()
		if err != nil || !reflect.DeepEqual(gotArr, wantSummaries) {
			t.Fatalf("WireCatalogSearch array = %+v, %v", gotArr, err)
		}

		// Wrapped {items: [...]} response
		rItems := mockHostSuccess(t, MethodCatalogSearch, nil, map[string]any{"items": wantSummaries})
		gotItems, err := WireCatalogSearch("horizon", "", "", 10)
		rItems()
		if err != nil || !reflect.DeepEqual(gotItems, wantSummaries) {
			t.Fatalf("WireCatalogSearch items = %+v, %v", gotItems, err)
		}

		// Wrapped {results: [...]} response
		rResults := mockHostSuccess(t, MethodCatalogSearch, nil, map[string]any{"results": wantSummaries})
		gotResults, err := WireCatalogSearch("horizon", "", "", 10)
		rResults()
		if err != nil || !reflect.DeepEqual(gotResults, wantSummaries) {
			t.Fatalf("WireCatalogSearch results = %+v, %v", gotResults, err)
		}

		// Null response
		rNull := mockHostSuccess(t, MethodCatalogSearch, nil, nil)
		gotNull, err := WireCatalogSearch("", "", "", 0)
		rNull()
		if err != nil || gotNull != nil {
			t.Fatalf("WireCatalogSearch null = %+v, %v", gotNull, err)
		}

		// Host error propagation
		rErr := SetTestHostCall(func([]byte) ([]byte, error) {
			return json.Marshal(HostCallResponse{OK: false, Error: "read-catalog denied"})
		})
		if _, err := WireCatalogSearch("x", "", "", 5); err == nil {
			t.Fatal("expected WireCatalogSearch host error")
		}
		if _, err := WireCatalogGetMedia("m-1", ""); err == nil {
			t.Fatal("expected WireCatalogGetMedia host error")
		}
		rErr()

		// WireCatalogGetMedia direct object
		wantDetail := WireCatalogMediaDetail{
			MediaID:         "m-1",
			LibraryID:       "lib-1",
			Title:           "Horizon",
			Year:            2024,
			Summary:         "A voyage",
			MediaClass:      "video",
			DurationSeconds: 5400,
			ExternalIDs:     map[string]string{"tmdb": "550"},
			Fields:          map[string]any{"studio": "Example"},
			Tags:            []string{"sci-fi"},
		}
		rDirect := mockHostSuccess(t, MethodCatalogGetMedia, func(payload json.RawMessage) {
			var req CatalogGetMediaRequest
			_ = json.Unmarshal(payload, &req)
			if req.MediaID != "m-1" || req.ProfileID != "prof-1" {
				t.Fatalf("unexpected CatalogGetMediaRequest: %+v", req)
			}
		}, wantDetail)
		gotDetail, err := WireCatalogGetMedia(" m-1 ", " prof-1 ")
		rDirect()
		if err != nil || gotDetail == nil || !reflect.DeepEqual(*gotDetail, wantDetail) {
			t.Fatalf("WireCatalogGetMedia direct = %+v, %v", gotDetail, err)
		}

		// WireCatalogGetMedia wrapped {found: true, media: {...}}, {found: false}, {found: true, media: null}, and null
		rFound := mockHostSuccess(t, MethodCatalogGetMedia, nil, map[string]any{"found": true, "media": wantDetail})
		gotFound, err := WireCatalogGetMedia("m-1", "")
		rFound()
		if err != nil || gotFound == nil || gotFound.Title != "Horizon" {
			t.Fatalf("WireCatalogGetMedia found wrapper = %+v, %v", gotFound, err)
		}

		rNotFound := mockHostSuccess(t, MethodCatalogGetMedia, nil, map[string]any{"found": false})
		gotNotFound, err := WireCatalogGetMedia("m-missing", "")
		rNotFound()
		if err != nil || gotNotFound != nil {
			t.Fatalf("WireCatalogGetMedia not found = %+v, %v", gotNotFound, err)
		}

		rFoundNull := mockHostSuccess(t, MethodCatalogGetMedia, nil, map[string]any{"found": true, "media": nil})
		gotFoundNull, err := WireCatalogGetMedia("m-null", "")
		rFoundNull()
		if err != nil || gotFoundNull != nil {
			t.Fatalf("WireCatalogGetMedia found null = %+v, %v", gotFoundNull, err)
		}

		rGetNull := mockHostSuccess(t, MethodCatalogGetMedia, nil, nil)
		gotGetNull, err := WireCatalogGetMedia("m-null", "")
		rGetNull()
		if err != nil || gotGetNull != nil {
			t.Fatalf("WireCatalogGetMedia null = %+v, %v", gotGetNull, err)
		}
	})

	t.Run("CatalogWriteMetadata Collections Artwork Markers", func(t *testing.T) {
		now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

		// CatalogWriteMetadata validation
		if err := CatalogWriteMetadata("", []MetadataFieldWrite{{Name: "summary", Type: "text", Text: "x"}}); err == nil {
			t.Fatal("expected error for empty mediaID")
		}
		if err := CatalogWriteMetadata("m-1", nil); err == nil {
			t.Fatal("expected error for empty fields")
		}
		if err := CatalogWriteMetadata("m-1", []MetadataFieldWrite{{Name: "", Type: "text"}}); err == nil {
			t.Fatal("expected error for blank field name")
		}
		if err := CatalogWriteMetadata("m-1", []MetadataFieldWrite{{Name: "rating", Type: "number", Number: math.NaN()}}); err == nil {
			t.Fatal("expected error for NaN number")
		}

		rMeta := mockHostSuccess(t, MethodCatalogWriteMetadata, func(payload json.RawMessage) {
			var req CatalogWriteMetadataRequest
			_ = json.Unmarshal(payload, &req)
			if req.MediaID != "m-1" || len(req.Fields) != 2 || req.Fields[0].Name != "summary" || req.Fields[1].Date == nil {
				t.Fatalf("unexpected CatalogWriteMetadataRequest: %+v", req)
			}
		}, nil)
		err := CatalogWriteMetadata("m-1", []MetadataFieldWrite{
			{Name: "summary", Type: "text", Text: "Updated"},
			{Name: "premiered", Type: "date", Date: &now},
		})
		rMeta()
		if err != nil {
			t.Fatalf("CatalogWriteMetadata: %v", err)
		}

		// CatalogCreateCollection validation & both collectionID and id response shapes
		if _, err := CatalogCreateCollection("", "Sci-Fi", ""); err == nil {
			t.Fatal("expected error for empty libraryID")
		}
		if _, err := CatalogCreateCollection("lib-1", "  ", ""); err == nil {
			t.Fatal("expected error for empty name")
		}

		rCol := mockHostSuccess(t, MethodCatalogCreateCollection, func(payload json.RawMessage) {
			var req CatalogCreateCollectionRequest
			_ = json.Unmarshal(payload, &req)
			if req.LibraryID != "lib-1" || req.Name != "Favorites" || req.Description != "Auto list" {
				t.Fatalf("unexpected CatalogCreateCollectionRequest: %+v", req)
			}
		}, WireCatalogCreateCollectionResponse{Collection: &CatalogCollection{ID: "col-1", LibraryID: "lib-1", Name: "Favorites"}})
		colID, err := CatalogCreateCollection("lib-1", "Favorites", "Auto list")
		rCol()
		if err != nil || colID != "col-1" {
			t.Fatalf("CatalogCreateCollection = %q, %v", colID, err)
		}

		rColAlt := mockHostSuccess(t, MethodCatalogCreateCollection, nil, map[string]string{"id": "col-2"})
		colID2, err := CatalogCreateCollection("lib-1", "Alt", "")
		rColAlt()
		if err != nil || colID2 != "col-2" {
			t.Fatalf("CatalogCreateCollection alt = %q, %v", colID2, err)
		}

		rColEmpty := mockHostSuccess(t, MethodCatalogCreateCollection, nil, map[string]string{})
		if _, err := CatalogCreateCollection("lib-1", "Empty", ""); err == nil {
			t.Fatal("expected error when response omits collectionID")
		}
		rColEmpty()

		// CatalogAddCollectionMedia validation & success
		if err := CatalogAddCollectionMedia("", []string{"m-1"}); err == nil {
			t.Fatal("expected error for empty collectionID")
		}
		if err := CatalogAddCollectionMedia("col-1", nil); err == nil {
			t.Fatal("expected error for empty mediaIDs")
		}
		if err := CatalogAddCollectionMedia("col-1", []string{"m-1", "  "}); err == nil {
			t.Fatal("expected error for blank mediaID entry")
		}
		rAdd := mockHostSuccess(t, MethodCatalogAddCollectionMedia, func(payload json.RawMessage) {
			var req CatalogAddCollectionMediaRequest
			_ = json.Unmarshal(payload, &req)
			if req.CollectionID != "col-1" || len(req.MediaIDs) != 2 || req.MediaIDs[1] != "m-2" {
				t.Fatalf("unexpected CatalogAddCollectionMediaRequest: %+v", req)
			}
		}, nil)
		if err := CatalogAddCollectionMedia("col-1", []string{"m-1", " m-2 "}); err != nil {
			t.Fatalf("CatalogAddCollectionMedia: %v", err)
		}
		rAdd()

		// CatalogSetArtwork validation & success
		if err := CatalogSetArtwork("", "primary", []byte{1, 2}); err == nil {
			t.Fatal("expected error for empty mediaID")
		}
		if err := CatalogSetArtwork("m-1", "", []byte{1, 2}); err == nil {
			t.Fatal("expected error for empty slot")
		}
		if err := CatalogSetArtwork("m-1", "primary", nil); err == nil {
			t.Fatal("expected error for empty image")
		}
		rArt := mockHostSuccess(t, MethodCatalogSetArtwork, func(payload json.RawMessage) {
			var req WireCatalogSetArtworkRequest
			_ = json.Unmarshal(payload, &req)
			if req.MediaID != "m-1" || req.Slot != "primary" || string(req.Image) != "pngdata" {
				t.Fatalf("unexpected CatalogSetArtworkRequest: %+v", req)
			}
		}, nil)
		if err := CatalogSetArtwork("m-1", "primary", []byte("pngdata")); err != nil {
			t.Fatalf("CatalogSetArtwork: %v", err)
		}
		rArt()

		// CatalogWriteMarkers validation & success
		endOK := 95.5
		endBad := 10.0
		endNaN := math.NaN()
		if err := CatalogWriteMarkers("", "fp", []MarkerWrite{{StartSeconds: 10}}); err == nil {
			t.Fatal("expected error for empty mediaID")
		}
		if err := CatalogWriteMarkers("m-1", "", []MarkerWrite{{StartSeconds: 10}}); err == nil {
			t.Fatal("expected error for empty method")
		}
		if err := CatalogWriteMarkers("m-1", "fp", nil); err == nil {
			t.Fatal("expected error for empty markers")
		}
		if err := CatalogWriteMarkers("m-1", "fp", []MarkerWrite{{StartSeconds: -1}}); err == nil {
			t.Fatal("expected error for negative startSeconds")
		}
		if err := CatalogWriteMarkers("m-1", "fp", []MarkerWrite{{StartSeconds: 20, EndSeconds: &endBad}}); err == nil {
			t.Fatal("expected error for endSeconds <= startSeconds")
		}
		if err := CatalogWriteMarkers("m-1", "fp", []MarkerWrite{{StartSeconds: 20, EndSeconds: &endNaN}}); err == nil {
			t.Fatal("expected error for NaN endSeconds")
		}
		if err := CatalogWriteMarkers("m-1", "fp", []MarkerWrite{{StartSeconds: 10, Confidence: 1.5}}); err == nil {
			t.Fatal("expected error for out-of-range confidence")
		}
		rMarkers := mockHostSuccess(t, MethodCatalogWriteMarkers, func(payload json.RawMessage) {
			var req CatalogWriteMarkersRequest
			_ = json.Unmarshal(payload, &req)
			if req.MediaID != "m-1" || req.Method != "audio-fingerprint" || len(req.Markers) != 1 || req.Markers[0].SegmentKind != SegmentKindIntro || *req.Markers[0].EndSeconds != 95.5 {
				t.Fatalf("unexpected CatalogWriteMarkersRequest: %+v", req)
			}
		}, nil)
		if err := CatalogWriteMarkers("m-1", "audio-fingerprint", []MarkerWrite{{
			Title:        "Opening Credits",
			StartSeconds: 12.0,
			EndSeconds:   &endOK,
			SegmentKind:  SegmentKindIntro,
			Confidence:   0.94,
			Tags:         []string{"opening"},
		}}); err != nil {
			t.Fatalf("CatalogWriteMarkers: %v", err)
		}
		rMarkers()
	})

	t.Run("PlaybackReadState and PlaybackSetWatched", func(t *testing.T) {
		now := time.Date(2026, 12, 7, 16, 0, 0, 0, time.UTC)

		if _, err := PlaybackReadState("prof-1", ""); err == nil {
			t.Fatal("expected error for empty mediaID")
		}
		if err := PlaybackSetWatched("prof-1", "", true); err == nil {
			t.Fatal("expected error for empty mediaID")
		}

		wantState := PlaybackState{
			MediaID:         "m-1",
			Found:           true,
			PositionSeconds: 1200,
			DurationSeconds: 5400,
			Watched:         false,
			PlayCount:       1,
			UpdatedAt:       now,
		}
		rRead := mockHostSuccess(t, MethodPlaybackReadState, func(payload json.RawMessage) {
			var req PlaybackReadStateRequest
			_ = json.Unmarshal(payload, &req)
			if req.ProfileID != "prof-1" || req.MediaID != "m-1" {
				t.Fatalf("unexpected PlaybackReadStateRequest: %+v", req)
			}
		}, wantState)
		gotState, err := PlaybackReadState("prof-1", "m-1")
		rRead()
		if err != nil || gotState == nil || !reflect.DeepEqual(*gotState, wantState) {
			t.Fatalf("PlaybackReadState = %+v, %v", gotState, err)
		}

		rReadNull := mockHostSuccess(t, MethodPlaybackReadState, nil, nil)
		gotNilState, err := PlaybackReadState("prof-1", "m-2")
		rReadNull()
		if err != nil || gotNilState != nil {
			t.Fatalf("PlaybackReadState null = %+v, %v", gotNilState, err)
		}

		rWatched := mockHostSuccess(t, MethodPlaybackSetWatched, func(payload json.RawMessage) {
			var req PlaybackSetWatchedRequest
			_ = json.Unmarshal(payload, &req)
			if req.ProfileID != "prof-1" || req.MediaID != "m-1" || !req.Watched {
				t.Fatalf("unexpected PlaybackSetWatchedRequest: %+v", req)
			}
		}, nil)
		if err := PlaybackSetWatched("prof-1", "m-1", true); err != nil {
			t.Fatalf("PlaybackSetWatched: %v", err)
		}
		rWatched()
	})

	t.Run("Host call failure modes", func(t *testing.T) {
		rTransport := SetTestHostCall(func([]byte) ([]byte, error) {
			return nil, errors.New("transport failed")
		})
		if err := Log("warn", "x", nil); err == nil || !strings.Contains(err.Error(), "transport failed") {
			t.Fatalf("got %v, want transport failed", err)
		}
		rTransport()

		rBadReply := SetTestHostCall(func([]byte) ([]byte, error) {
			return []byte("{bad"), nil
		})
		if err := Log("warn", "x", nil); err == nil || !strings.Contains(err.Error(), "decode log host reply") {
			t.Fatalf("got %v, want decode reply error", err)
		}
		rBadReply()

		rErrMsg := SetTestHostCall(func([]byte) ([]byte, error) {
			return json.Marshal(HostCallResponse{OK: false, Error: "permission denied"})
		})
		if _, err := StateGet("k"); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Fatalf("got %v, want permission denied", err)
		}
		if _, err := PlaybackReadState("p", "m"); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Fatalf("got %v, want permission denied", err)
		}
		if _, err := CatalogCreateCollection("lib", "name", ""); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Fatalf("got %v, want permission denied", err)
		}
		rErrMsg()

		rEmptyErr := SetTestHostCall(func([]byte) ([]byte, error) {
			return json.Marshal(HostCallResponse{OK: false})
		})
		if err := StateDelete("k"); err == nil || !strings.Contains(err.Error(), "host call failed") {
			t.Fatalf("got %v, want host call failed", err)
		}
		rEmptyErr()

		// Decode errors on typed helpers when host returns malformed Data.
		rBadData := SetTestHostCall(func([]byte) ([]byte, error) {
			return json.Marshal(HostCallResponse{OK: true, Data: json.RawMessage(`123`)})
		})
		defer rBadData()
		if _, err := WireHTTPRequestCall(WireHTTPRequest{URL: "https://x.test"}); err == nil {
			t.Fatal("expected WireHTTPRequestCall decode error")
		}
		if _, err := StateGet("k"); err == nil {
			t.Fatal("expected StateGet decode error")
		}
		if _, err := StateList("", 0); err == nil {
			t.Fatal("expected StateList decode error")
		}
		if _, err := LookupExternalIDs("", nil); err == nil {
			t.Fatal("expected LookupExternalIDs decode error")
		}
		if _, err := WireListExtensions(""); err == nil {
			t.Fatal("expected WireListExtensions decode error")
		}
		if _, err := WireCatalogSearch("", "", "", 0); err == nil {
			t.Fatal("expected WireCatalogSearch decode error")
		}
		if _, err := WireCatalogGetMedia("m-1", ""); err == nil {
			t.Fatal("expected WireCatalogGetMedia decode error")
		}
		if _, err := CatalogCreateCollection("lib-1", "Col", ""); err == nil {
			t.Fatal("expected CatalogCreateCollection decode error")
		}
		if _, err := PlaybackReadState("prof-1", "m-1"); err == nil {
			t.Fatal("expected PlaybackReadState decode error")
		}

		// Object-wrapped state.list / catalog.search / catalog.get_media & array extension.list decode errors.
		rBadObj := SetTestHostCall(func([]byte) ([]byte, error) {
			return json.Marshal(HostCallResponse{OK: true, Data: json.RawMessage(`{"entries":123,"items":123,"found":"yes"}`)})
		})
		if _, err := StateList("", 0); err == nil {
			t.Fatal("expected StateList wrapper decode error")
		}
		if _, err := WireCatalogSearch("", "", "", 0); err == nil {
			t.Fatal("expected WireCatalogSearch wrapper decode error")
		}
		if _, err := WireCatalogGetMedia("m-1", ""); err == nil {
			t.Fatal("expected WireCatalogGetMedia found wrapper decode error")
		}
		rBadObj()

		rBadGetMedia := SetTestHostCall(func([]byte) ([]byte, error) {
			return json.Marshal(HostCallResponse{OK: true, Data: json.RawMessage(`{"found":true,"media":123}`)})
		})
		if _, err := WireCatalogGetMedia("m-1", ""); err == nil {
			t.Fatal("expected WireCatalogGetMedia inner media decode error")
		}
		rBadGetMedia()

		rBadArr := SetTestHostCall(func([]byte) ([]byte, error) {
			return json.Marshal(HostCallResponse{OK: true, Data: json.RawMessage(`[123]`)})
		})
		if _, err := WireListExtensions(""); err == nil {
			t.Fatal("expected WireListExtensions array decode error")
		}
		rBadArr()
	})
}

func TestSetTestHostCallConcurrency(t *testing.T) {
	restore := SetTestHostCall(func([]byte) ([]byte, error) {
		return json.Marshal(HostCallResponse{OK: true})
	})
	defer restore()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = Log("debug", "concurrent", nil)
			}
		}()
	}
	wg.Wait()
}

func TestCompileGuestWASIP1WASM(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// Read the SDK directive in the test process so a module patch bump
	// invalidates the test cache as well as the nested guest build.
	sdkMod, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	var goVersion string
	for line := range strings.Lines(string(sdkMod)) {
		if fields := strings.Fields(line); len(fields) >= 2 && fields[0] == "go" {
			goVersion = fields[1]
			break
		}
	}
	if goVersion == "" {
		t.Fatal("SDK go.mod lacks a go directive")
	}
	goMod := "module example.com/guestcompile\n\ngo " + goVersion + "\n\nrequire github.com/beamfall/plugin-sdk v0.6.0\n\nreplace github.com/beamfall/plugin-sdk => " + repoRoot + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o600); err != nil {
		t.Fatal(err)
	}
	mainSrc := `package main

import (
	"encoding/json"

	wasmguest "github.com/beamfall/plugin-sdk/wasmguest/abiv1"
)

func main() {
	end := 90.0
	wasmguest.Run(wasmguest.Handler{
		ParseFilename: func(_ map[string]string, req wasmguest.ParseFilenameRequest) (wasmguest.ParseFilenameResponse, error) {
			_ = wasmguest.Log("info", "parse", map[string]any{"path": req.Path})
			_, _ = wasmguest.StateGet("cursor")
			_ = wasmguest.StatePut("cursor", json.RawMessage("1"))
			_ = wasmguest.StateDelete("cursor")
			_, _ = wasmguest.StateList("", 5)
			_, _ = wasmguest.LookupExternalIDs("", []wasmguest.ExternalIDQuery{{Scheme: "tmdb", Value: "1"}})
			_, _ = wasmguest.ListExtensions("")
			_, _ = wasmguest.InvokeExtension("child", "slot", "op", json.RawMessage("{}"))
			_, _ = wasmguest.CatalogSearch("horizon", "lib-1", "prof-1", 10)
			_, _ = wasmguest.CatalogGetMedia("m-1", "prof-1")
			_ = wasmguest.CatalogWriteMetadata("m-1", []wasmguest.MetadataFieldWrite{{Name: "summary", Type: "text", Text: "ok"}})
			colID, _ := wasmguest.CatalogCreateCollection("lib-1", "Sci-Fi", "desc")
			_ = wasmguest.CatalogAddCollectionMedia(colID, []string{"m-1"})
			_ = wasmguest.CatalogSetArtwork("m-1", "primary", []byte{0x89, 'P', 'N', 'G'})
			_ = wasmguest.CatalogWriteMarkers("m-1", "fingerprint", []wasmguest.MarkerWrite{{StartSeconds: 5, EndSeconds: &end, SegmentKind: wasmguest.SegmentKindIntro, Confidence: 0.9}})
			_, _ = wasmguest.PlaybackReadState("prof-1", "m-1")
			_ = wasmguest.PlaybackSetWatched("prof-1", "m-1", true)
			_, _ = wasmguest.HTTPRequestCall(wasmguest.HTTPRequest{
				Method:        "GET",
				URL:           "https://api.example.test/ping",
				SecretHeaders: map[string]string{"X-Api-Key": "api-key"},
			})
			return wasmguest.ParseFilenameResponse{
				Matched: true,
				Parsed:  wasmguest.ParsedMedia{Title: req.Path},
			}, nil
		},
		SubtitleSearch: func(_ map[string]string, _ wasmguest.SubtitleSearchRequest) (wasmguest.SubtitleSearchResponse, error) {
			return wasmguest.SubtitleSearchResponse{Results: []wasmguest.SubtitleSearchResult{{FileID: "f1", Language: "en"}}}, nil
		},
		SubtitleDownload: func(_ map[string]string, _ wasmguest.SubtitleDownloadRequest) (wasmguest.SubtitleDownloadResponse, error) {
			return wasmguest.SubtitleDownloadResponse{Content: "WEBVTT\n", Format: "vtt"}, nil
		},
		RunScheduledTask: func(_ map[string]string, req wasmguest.RunScheduledTaskRequest) (wasmguest.RunScheduledTaskResponse, error) {
			return wasmguest.RunScheduledTaskResponse{OK: true, Summary: req.ScheduleID, ItemsProcessed: 1}, nil
		},
		OnEvent: func(_ map[string]string, req wasmguest.EventRequest) (wasmguest.EventResponse, error) {
			return wasmguest.EventResponse{OK: true, Handled: req.Event != ""}, nil
		},
		MetadataSearch: func(_ map[string]string, _ wasmguest.MetadataSearchRequest) (wasmguest.MetadataSearchResponse, error) {
			return wasmguest.MetadataSearchResponse{Candidates: []wasmguest.MetadataCandidate{{ExternalID: "1", Title: "A"}}}, nil
		},
		MetadataFetch: func(_ map[string]string, req wasmguest.MetadataFetchRequest) (wasmguest.MetadataFetchResponse, error) {
			return wasmguest.MetadataFetchResponse{Title: req.ExternalID}, nil
		},
		QuerySurface: func(_ map[string]string, req wasmguest.SurfaceQueryRequest) (wasmguest.SurfaceQueryResponse, error) {
			return wasmguest.SurfaceQueryResponse{Title: req.MediaID + req.EntityID}, nil
		},
		InvokeSurfaceAction: func(_ map[string]string, req wasmguest.SurfaceActionRequest) (wasmguest.SurfaceActionResponse, error) {
			return wasmguest.SurfaceActionResponse{OK: true, Message: req.MediaID + req.EntityID}, nil
		},
	})
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainSrc), 0o600); err != nil {
		t.Fatal(err)
	}

	outWASM := filepath.Join(dir, "plugin.wasm")
	cmd := exec.Command("go", "build", "-o", outWASM, ".")
	cmd.Dir = dir

	env := make([]string, 0, len(os.Environ())+4)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GOWORK=") || strings.HasPrefix(kv, "GOOS=") ||
			strings.HasPrefix(kv, "GOARCH=") || strings.HasPrefix(kv, "GOTOOLCHAIN=") ||
			strings.HasPrefix(kv, "CGO_ENABLED=") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env,
		"GOWORK=off",
		"GOOS=wasip1",
		"GOARCH=wasm",
		"GOTOOLCHAIN=local",
		"CGO_ENABLED=0",
	)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile wasip1/wasm guest: %v\n%s", err, string(out))
	}

	raw, err := os.ReadFile(outWASM)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 4 || !bytes.Equal(raw[:4], []byte{0x00, 'a', 's', 'm'}) {
		t.Fatalf("compiled binary lacks WASM magic header (len=%d)", len(raw))
	}
}
