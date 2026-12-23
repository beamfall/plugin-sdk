package sdk

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"
)

// enrichmentBundle adds a person kind and a container kind to scraperBundle,
// and two entity-keyed enrichers behind a project key and an optional
// personal key: a ranked one filling artist artwork and a biography, and an
// unranked one completing a show's empty slots (CORE-4265).
func enrichmentBundle() Bundle {
	b := scraperBundle()
	b.EntityKinds = append(b.EntityKinds,
		EntityKind{
			Name: "artist", Archetype: "person",
			Fields:    []FieldSpec{{Name: "musicbrainz-id", Type: "text"}, {Name: "biography", Type: "text"}},
			Relations: []RelationSpec{{Name: "performs", ToKind: MediaKindName}},
		},
		EntityKind{
			Name: "show", Archetype: "container",
			Fields:    []FieldSpec{{Name: "tvdb-id", Type: "text"}},
			Relations: []RelationSpec{{Name: "episodes", ToKind: MediaKindName, Cardinality: "one"}},
		},
	)
	enricher := func(id, kind, key, path string, rank int, artwork map[string]string) ScraperSpec {
		return ScraperSpec{
			ID: id, Kind: "http-json", Endpoint: "https://images.example.test/v3",
			LookupTemplate: path, AuthRef: "images-project-key", AuthStyle: "query:api_key", OptionalAuth: true,
			ClientAuth: &ClientAuthSpec{
				AuthRef: "images-personal-key", AuthStyle: "query:client_key",
				CredentialHelp: &CredentialHelp{Label: L("Personal key"), HelpURL: "https://images.example.test/keys", HelpLabel: L("Get a personal key")},
			},
			MinRequestIntervalMS: 250,
			Attribution:          &Attribution{Text: L("Images from example.test"), URL: "https://images.example.test"},
			EntityEnrichment:     &EntityEnrichmentSpec{Kind: kind, KeyField: key, ArtworkMap: artwork, ArtworkPrecedence: rank},
		}
	}
	artist := enricher("artist-images", "artist", "musicbrainz-id", "/music/{id}", 1, map[string]string{
		"poster": "artistthumb.0.url", "backdrop": "artistbackground.0.url", "logo": "hdmusiclogo.0.url",
	})
	artist.EntityEnrichment.FieldMap = map[string]string{"biography": "bio"}
	show := enricher("show-images", "show", "tvdb-id", "/tv/{id}", 0, map[string]string{
		"logo": "hdtvlogo.0.url", "clearart": "hdclearart.0.url", "banner": "tvbanner.0.url", "disc": "tvdisc.0.url",
	})
	b.Scrapers = append(b.Scrapers, artist, show)
	return b
}

func TestValidateRootArtworkPredicate(t *testing.T) {
	b := enrichmentBundle()
	art := b.Scrapers[1].EntityEnrichment.ArtworkMap
	art["poster"] = "$[cover-art-archive.front=true].id"
	if err := ValidateBundle(b); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"$[?front=true].id", "$[front=true]", "$[front].id", "nested.$[front=true].id"} {
		art["poster"] = path
		if err := ValidateBundle(b); err == nil {
			t.Errorf("accepted invalid artwork predicate %q", path)
		}
	}
}

// TestValidateBundleEntityEnrichment: an enricher keyed on a person kind's
// field with several artwork slots, and an unranked one on a container
// kind, validate beside an ordinary identifying scraper.
func TestValidateBundleEntityEnrichment(t *testing.T) {
	if err := ValidateBundle(enrichmentBundle()); err != nil {
		t.Fatalf("ValidateBundle rejected entity enrichment: %v", err)
	}
	noClient := enrichmentBundle()
	noClient.Scrapers[1].ClientAuth = nil
	noClient.Scrapers[2].Attribution = nil
	noClient.Scrapers[2].EntityEnrichment.ArtworkMap = nil
	noClient.Scrapers[2].EntityEnrichment.FieldMap = map[string]string{}
	if err := ValidateBundle(noClient); err == nil || !strings.Contains(err.Error(), "maps no fields and no artwork") {
		t.Fatalf("ValidateBundle = %v, want an empty-enrichment refusal", err)
	}
}

// TestValidateBundleEntityEnrichmentRefusals: each enrichment invariant is
// refused on its own.
func TestValidateBundleEntityEnrichmentRefusals(t *testing.T) {
	cases := map[string]struct {
		mutate func(*Bundle)
		want   string
	}{
		"graphql transport": {func(b *Bundle) { b.Scrapers[1].Kind = "http-graphql" }, "requires the http-json kind"},
		"lookup without id": {func(b *Bundle) { b.Scrapers[1].LookupTemplate = "/music/all" }, "must contain {id}"},
		"search template":   {func(b *Bundle) { b.Scrapers[1].SearchTemplate = "/search?q={query}" }, "never identifies Media"},
		"lookup by id":      {func(b *Bundle) { b.Scrapers[1].LookupByIDTemplate = map[string]string{"tmdb": "/x/{id}"} }, "never identifies Media"},
		"media field map":   {func(b *Bundle) { b.Scrapers[1].FieldMap = map[string]string{"title": "name"} }, "not the scraper's Media maps"},
		"media artwork map": {func(b *Bundle) { b.Scrapers[1].ArtworkMap = map[string]string{"poster": "p"} }, "not the scraper's Media maps"},
		"entity maps": {func(b *Bundle) {
			b.Scrapers[1].EntityMaps = []EntityMap{{Kind: "genre", Relation: "genres", Path: "g"}}
		}, "not the scraper's Media maps"},
		"undeclared kind":     {func(b *Bundle) { b.Scrapers[1].EntityEnrichment.Kind = "label" }, "undeclared kind"},
		"undeclared key":      {func(b *Bundle) { b.Scrapers[1].EntityEnrichment.KeyField = "mbid" }, "key field"},
		"undeclared field":    {func(b *Bundle) { b.Scrapers[1].EntityEnrichment.FieldMap["nope"] = "x" }, "undeclared field"},
		"rewrites key":        {func(b *Bundle) { b.Scrapers[1].EntityEnrichment.FieldMap["musicbrainz-id"] = "id" }, "key field"},
		"unknown slot":        {func(b *Bundle) { b.Scrapers[1].EntityEnrichment.ArtworkMap["nope"] = "x" }, "unknown artwork slot"},
		"blank artwork path":  {func(b *Bundle) { b.Scrapers[1].EntityEnrichment.ArtworkMap["logo"] = " " }, "blank path"},
		"list artwork path":   {func(b *Bundle) { b.Scrapers[1].EntityEnrichment.ArtworkMap["logo"] = "$" }, "uses $"},
		"no attribution":      {func(b *Bundle) { b.Scrapers[1].Attribution = nil }, "requires an Attribution"},
		"negative precedence": {func(b *Bundle) { b.Scrapers[1].EntityEnrichment.ArtworkPrecedence = -1 }, "must not be negative"},
		"shared precedence": {func(b *Bundle) {
			b.Scrapers[2].EntityEnrichment.Kind, b.Scrapers[2].EntityEnrichment.KeyField = "artist", "musicbrainz-id"
			b.Scrapers[2].EntityEnrichment.ArtworkPrecedence = 1
		}, "already used by scraper"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			b := enrichmentBundle()
			b.Scrapers[1].EntityEnrichment.FieldMap = maps.Clone(b.Scrapers[1].EntityEnrichment.FieldMap)
			tc.mutate(&b)
			wantBundleError(t, b, tc.want)
		})
	}
}

// TestValidateBundleClientAuth: the personal key needs the project key, its
// own plain ref, a header or query placement of its own, and well-formed
// help.
func TestValidateBundleClientAuth(t *testing.T) {
	headerKeys := enrichmentBundle()
	headerKeys.Scrapers[1].AuthStyle = "bearer"
	headerKeys.Scrapers[1].ClientAuth.AuthStyle = "header:X-Client-Key"
	if err := ValidateBundle(headerKeys); err != nil {
		t.Fatalf("ValidateBundle rejected a header personal key beside a bearer project key: %v", err)
	}
	cases := map[string]struct {
		mutate func(*ScraperSpec)
		want   string
	}{
		"no project key": {func(s *ScraperSpec) { s.AuthRef, s.AuthStyle, s.OptionalAuth = "", "", false }, "without an AuthRef"},
		"bad ref":        {func(s *ScraperSpec) { s.ClientAuth.AuthRef = "keys/personal" }, "plain credential name"},
		"same ref":       {func(s *ScraperSpec) { s.ClientAuth.AuthRef = s.AuthRef }, "must differ from the scraper AuthRef"},
		"bearer style":   {func(s *ScraperSpec) { s.ClientAuth.AuthStyle = "bearer" }, "must be \"header:<name>\""},
		"empty style":    {func(s *ScraperSpec) { s.ClientAuth.AuthStyle = "" }, "must be \"header:<name>\""},
		"signature":      {func(s *ScraperSpec) { s.ClientAuth.AuthStyle = "signature:podcast-index-sha1" }, "must be \"header:<name>\""},
		"same query":     {func(s *ScraperSpec) { s.ClientAuth.AuthStyle = "query:api_key" }, "reuses the scraper's own"},
		"authorization header": {func(s *ScraperSpec) {
			s.AuthStyle, s.ClientAuth.AuthStyle = "bearer", "header:authorization"
		}, "reuses the scraper's own"},
		"help without label": {func(s *ScraperSpec) { s.ClientAuth.CredentialHelp.Label = nil }, "credential help"},
		"login secret ref": {func(s *ScraperSpec) {
			s.AuthStyle = "login-bearer"
			s.Login = &LoginSpec{Path: "/login", SecretField: "pin", TokenPath: "token", SecretFields: map[string]string{"key": "images-personal-key"}}
		}, "login secret refs"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			b := enrichmentBundle()
			client := *b.Scrapers[1].ClientAuth
			help := *client.CredentialHelp
			client.CredentialHelp = &help
			b.Scrapers[1].ClientAuth = &client
			tc.mutate(&b.Scrapers[1])
			wantBundleError(t, b, tc.want)
		})
	}
	local := enrichmentBundle()
	local.Scrapers = append(local.Scrapers, ScraperSpec{
		ID: "sidecar", Kind: "exif", ClientAuth: &ClientAuthSpec{AuthRef: "x", AuthStyle: "query:x"},
	})
	wantBundleError(t, local, "must not declare auth")
	local.Scrapers[3].ClientAuth = nil
	local.Scrapers[3].EntityEnrichment = &EntityEnrichmentSpec{Kind: "artist", KeyField: "musicbrainz-id"}
	wantBundleError(t, local, "must not declare entity maps or entity enrichment")
}

// TestEntityEnrichmentAdditive: a bundle without the new declarations
// serializes without their keys, so existing bundles round-trip and
// validate unchanged.
func TestEntityEnrichmentAdditive(t *testing.T) {
	raw, err := json.Marshal(scraperBundle().Scrapers[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"ClientAuth", "EntityEnrichment"} {
		if strings.Contains(string(raw), key) {
			t.Errorf("an ordinary scraper serializes %s: %s", key, raw)
		}
	}
	if err := ValidateBundle(scraperBundle()); err != nil {
		t.Fatalf("ValidateBundle rejected the unchanged bundle: %v", err)
	}
}

// TestValidateBundleAttributionNotice: the optional provider notice is a
// locale map with an "en" anchor and a bounded length.
func TestValidateBundleAttributionNotice(t *testing.T) {
	ok := enrichmentBundle()
	ok.Scrapers[1].Attribution.Notice = L("Uses the Example API but is not endorsed by Example.")
	if err := ValidateBundle(ok); err != nil {
		t.Fatalf("ValidateBundle rejected a valid notice: %v", err)
	}
	noAnchor := enrichmentBundle()
	noAnchor.Scrapers[1].Attribution.Notice = LocaleString{"de": "Hinweis"}
	if err := ValidateBundle(noAnchor); err == nil || !strings.Contains(err.Error(), "notice") {
		t.Fatalf("ValidateBundle = %v, want a notice refusal for a missing en anchor", err)
	}
	long := enrichmentBundle()
	long.Scrapers[1].Attribution.Notice = L(strings.Repeat("x", MaxAttributionNoticeBytes+1))
	if err := ValidateBundle(long); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("ValidateBundle = %v, want an oversize refusal", err)
	}
}
