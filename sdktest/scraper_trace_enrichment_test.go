package sdktest

import (
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
)

// imageEnricherSpec is a fanart-like entity-keyed enricher (CORE-4265): one
// lookup keyed by an artist's MusicBrainz ID, a project key and a personal
// key both in the query, and several artwork slots plus a biography.
func imageEnricherSpec() sdk.ScraperSpec {
	return sdk.ScraperSpec{
		ID: "artist-images", Kind: "http-json", Endpoint: "https://images.example.test/v3",
		LookupTemplate: "/music/{id}",
		AuthRef:        "images-project-key", AuthStyle: "query:api_key", OptionalAuth: true,
		ClientAuth:  &sdk.ClientAuthSpec{AuthRef: "images-personal-key", AuthStyle: "query:client_key"},
		Attribution: &sdk.Attribution{Text: sdk.LocaleString{"en": "Images from example.test"}, URL: "https://images.example.test"},
		EntityEnrichment: &sdk.EntityEnrichmentSpec{
			Kind: "artist", KeyField: "musicbrainz-id", ArtworkPrecedence: 1,
			FieldMap: map[string]string{"biography": "bio"},
			ArtworkMap: map[string]string{
				"poster": "artistthumb.0.url", "backdrop": "artistbackground.0.url",
				"logo": "hdmusiclogo.0.url", "banner": "musicbanner.0.url",
			},
		},
	}
}

func imageEnricherInput() TraceInput {
	return TraceInput{ID: "mbid-1", LookupDoc: map[string]any{
		"bio":              "An artist.",
		"artistthumb":      []any{map[string]any{"url": "https://assets.example.test/thumb.jpg"}},
		"artistbackground": []any{map[string]any{"url": "https://assets.example.test/bg.jpg"}},
		"hdmusiclogo":      []any{map[string]any{"url": "https://assets.example.test/logo.png"}},
	}}
}

// TestScraperTraceEntityEnrichment: an enricher compiles one lookup carrying
// the project key and the personal key in their own placements, and emits
// its Entity fields and artwork, never Media fields; an unresolved slot is
// omitted.
func TestScraperTraceEntityEnrichment(t *testing.T) {
	want := ScraperTrace{
		Requests: []TraceRequest{{
			Role: "lookup", Method: "GET", URL: "https://images.example.test/v3/music/mbid-1",
			Auth:       AuthPlacement{Location: "query", Name: "api_key", InURL: true},
			ClientAuth: AuthPlacement{Location: "query", Name: "client_key", InURL: true},
		}},
		EntityFields: map[string]string{"biography": "An artist."},
		EntityArtwork: map[string]string{
			"poster":   "https://assets.example.test/thumb.jpg",
			"backdrop": "https://assets.example.test/bg.jpg",
			"logo":     "https://assets.example.test/logo.png",
		},
	}
	got := CompileScraperTrace(imageEnricherSpec(), imageEnricherInput())
	if reasons := scraperTraceViolations(want, got); len(reasons) != 0 {
		t.Fatalf("enricher trace diverged:\n%s", strings.Join(reasons, "\n"))
	}
	RunScraperTraceConformance(t, []ScraperTraceVector{{Name: "artist-images", Spec: imageEnricherSpec(), Input: imageEnricherInput(), Want: want}})

	noClient := want
	noClient.Requests = []TraceRequest{want.Requests[0]}
	noClient.Requests[0].ClientAuth = AuthPlacement{}
	if reasons := scraperTraceViolations(noClient, got); !containsReason(reasons, "client-auth-placement") {
		t.Errorf("a missing personal-key placement was not reported: %v", reasons)
	}
	lostSlot := want
	lostSlot.EntityArtwork = map[string]string{"poster": want.EntityArtwork["poster"]}
	if reasons := scraperTraceViolations(lostSlot, got); !containsReason(reasons, "entity artwork \"backdrop\": unexpected") {
		t.Errorf("an extra enrichment slot was not reported: %v", reasons)
	}
}

func TestRootArtworkPredicate(t *testing.T) {
	const path = "$[cover-art-archive.front=true].id"
	spec := imageEnricherSpec()
	spec.EntityEnrichment.ArtworkMap = map[string]string{"poster": path}
	spec.ArtworkURLTemplates = map[string]string{"poster": "https://images.example.test/{value}/front"}
	for _, tc := range []struct {
		front any
		want  string
	}{
		{true, "https://images.example.test/abc/front"},
		{false, ""},
		{nil, ""},
		{[]any{true}, ""},
	} {
		doc := map[string]any{"id": "abc", "cover-art-archive": map[string]any{"front": tc.front}}
		got := CompileScraperTrace(spec, TraceInput{ID: "abc", LookupDoc: doc})
		if value, exists := got.EntityArtwork["poster"]; value != tc.want || exists != (tc.want != "") {
			t.Errorf("front=%v: got %v, want %q", tc.front, got.EntityArtwork, tc.want)
		}
	}
	if _, ok := resolveNode([]any{map[string]any{"front": true, "id": "abc"}}, "$[front=true].id"); ok {
		t.Error("root object guard selected an array element")
	}
}

func containsReason(reasons []string, fragment string) bool {
	for _, reason := range reasons {
		if strings.Contains(reason, fragment) {
			return true
		}
	}
	return false
}
