package wasmguest

import (
	"encoding/base64"
	"errors"
	"unicode/utf8"
)

// HTTPRequestCall sends text as UTF-8 and binary bodies as base64.
// ABI v1 permits one value per header; repeated values return an error.
func HTTPRequestCall(req HTTPRequest) (HTTPResponse, error) {
	wire := WireHTTPRequest{
		Method: req.Method, URL: req.URL, SecretHeaders: req.SecretHeaders, SecretQuery: req.SecretQuery,
		Headers: make(map[string]string, len(req.Headers)),
	}
	for name, values := range req.Headers {
		switch len(values) {
		case 0:
			continue
		case 1:
			wire.Headers[name] = values[0]
		default:
			return HTTPResponse{}, errors.New("wasmguest: ABI v1 requires single-valued HTTP headers")
		}
	}
	if utf8.Valid(req.Body) {
		wire.Body = string(req.Body)
	} else {
		wire.BodyBase64 = base64.StdEncoding.EncodeToString(req.Body)
	}
	resp, err := WireHTTPRequestCall(wire)
	if err != nil {
		return HTTPResponse{}, err
	}
	out := HTTPResponse{StatusCode: resp.StatusCode, Header: make(map[string][]string, len(resp.Headers))}
	for k, v := range resp.Headers {
		out.Header[k] = []string{v}
	}
	if resp.BodyBase64 != "" {
		if resp.Body != "" {
			return HTTPResponse{}, errors.New("wasmguest: ambiguous HTTP response body")
		}
		out.Body, err = base64.StdEncoding.DecodeString(resp.BodyBase64)
		if err != nil {
			return HTTPResponse{}, err
		}
	} else if resp.Body != "" {
		out.Body = []byte(resp.Body)
	}
	return out, nil
}

// ListExtensions lists the calling parent's bindings at the requested point,
// or all its bindings for an empty point.
func ListExtensions(extensionPointID string) ([]ExtensionDescriptor, error) {
	list, err := WireListExtensions(extensionPointID)
	var out []ExtensionDescriptor
	for _, e := range list {
		out = append(out, ExtensionDescriptor{
			PluginID: e.PluginID, ExtensionPointID: e.ExtensionPointID, Interface: e.Interface,
			InterfaceVersion: e.InterfaceVersion, Title: e.Title,
		})
	}
	return out, err
}

// CatalogSearch returns Reveal-filtered catalog matches.
func CatalogSearch(query, libraryID, profileID string, limit int) ([]CatalogMediaSummary, error) {
	items, err := WireCatalogSearch(query, libraryID, profileID, limit)
	var out []CatalogMediaSummary
	for _, m := range items {
		out = append(out, CatalogMediaSummary{
			MediaID: m.MediaID, LibraryID: m.LibraryID, Title: m.Title, Year: m.Year,
			MediaClass: m.MediaClass, DurationSeconds: m.DurationSeconds,
			Sequence: m.Sequence, Index: m.Index, ExternalIDs: m.ExternalIDs,
		})
	}
	return out, err
}

// CatalogGetMedia returns a visible media item or nil if not found.
func CatalogGetMedia(mediaID, profileID string) (*CatalogMediaDetail, error) {
	m, err := WireCatalogGetMedia(mediaID, profileID)
	if m == nil {
		return nil, err
	}
	return &CatalogMediaDetail{
		MediaID: m.MediaID, LibraryID: m.LibraryID, Title: m.Title, Year: m.Year,
		MediaClass: m.MediaClass, DurationSeconds: m.DurationSeconds, Summary: m.Summary,
		Sequence: m.Sequence, Index: m.Index, ExternalIDs: m.ExternalIDs, Fields: m.Fields, Tags: m.Tags,
	}, nil
}
