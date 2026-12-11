package sdk

import (
	"maps"
	"strings"
	"testing"
)

// containerExtrasBundle is containerScraperBundle with a series → genre
// relation and a genre map the series map can link through it.
func containerExtrasBundle() Bundle {
	bundle := containerScraperBundle()
	series := &bundle.EntityKinds[len(bundle.EntityKinds)-1]
	series.Relations = append(series.Relations, RelationSpec{Name: "in-genre", ToKind: "genre"})
	return bundle
}

// TestValidateBundleContainerMapExtras: a container map with an artwork map,
// a title path and a sibling relation validates, as does one that only sets
// the title; unknown slots, blank paths, a duplicated poster, undeclared or
// Media-targeted container relations, a relation no sibling map declares, one
// a map of another kind shares and
// the fields on a non-container map are rejected.
func TestValidateBundleContainerMapExtras(t *testing.T) {
	genreMap := EntityMap{Kind: "genre", Relation: "genres", Path: "genres", NamePath: "name"}
	base := EntityMap{
		Kind: "series", Container: true, ArtworkPath: "poster_path",
		ArtworkMap:         map[string]string{"backdrop": "backdrop_path"},
		TitlePath:          "name",
		ContainerRelations: map[string]string{"in-genre": "genres"},
	}
	valid := containerExtrasBundle()
	valid.Scrapers[0].EntityMaps = []EntityMap{genreMap, base}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected a valid container map: %v", err)
	}
	titleOnly := containerExtrasBundle()
	titleOnly.Scrapers[0].EntityMaps = []EntityMap{{Kind: "series", Container: true, TitlePath: "name"}}
	if err := ValidateBundle(titleOnly); err != nil {
		t.Fatalf("ValidateBundle rejected a title-only container map: %v", err)
	}

	cases := map[string]struct {
		mutate func(*EntityMap)
		want   string
	}{
		"unknown slot":        {func(m *EntityMap) { m.ArtworkMap["nope"] = "x" }, "unknown artwork slot"},
		"blank slot path":     {func(m *EntityMap) { m.ArtworkMap["backdrop"] = " " }, "blank path"},
		"duplicated poster":   {func(m *EntityMap) { m.ArtworkMap["poster"] = "poster_path" }, "both artwork path and artwork map"},
		"blank title path":    {func(m *EntityMap) { m.TitlePath = " " }, "blank title path"},
		"undeclared relation": {func(m *EntityMap) { m.ContainerRelations["nope"] = "genres" }, "does not declare"},
		"media relation":      {func(m *EntityMap) { m.ContainerRelations["holds"] = "genres" }, "does not declare"},
		"no sibling map":      {func(m *EntityMap) { m.ContainerRelations["in-genre"] = "other" }, "no \"genre\" entity map"},
		"not a container": {func(m *EntityMap) {
			*m = EntityMap{Kind: "genre", Relation: "genres", Path: "genres", TitlePath: "name"}
		}, "without being a container map"},
	}
	ambiguous := containerExtrasBundle()
	ambiguous.EntityKinds = append(ambiguous.EntityKinds, EntityKind{
		Name: "tag", Archetype: "category", Relations: []RelationSpec{{Name: "genres", ToKind: MediaKindName}},
	})
	ambiguous.Scrapers[0].EntityMaps = []EntityMap{genreMap, {Kind: "tag", Relation: "genres", Path: "tags"}, base}
	if err := ValidateBundle(ambiguous); err == nil || !strings.Contains(err.Error(), "of a kind other than") {
		t.Fatalf("ValidateBundle = %v, want the shared sibling relation rejected", err)
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			bundle := containerExtrasBundle()
			entityMap := base
			entityMap.ArtworkMap = maps.Clone(base.ArtworkMap)
			entityMap.ContainerRelations = maps.Clone(base.ContainerRelations)
			tc.mutate(&entityMap)
			bundle.Scrapers[0].EntityMaps = []EntityMap{genreMap, entityMap}
			err := ValidateBundle(bundle)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ValidateBundle = %v, want an error containing %q", err, tc.want)
			}
		})
	}
}

// releaseEntityBundle is scraperBundle with an album kind (a Media relation
// and an album-artist relation) and an artist kind, so an album map at the
// document root can link the artists a sibling map hydrates.
func releaseEntityBundle() Bundle {
	bundle := scraperBundle()
	bundle.EntityKinds = append(bundle.EntityKinds,
		EntityKind{Name: "album", Archetype: "category", Relations: []RelationSpec{
			{Name: "album-track", ToKind: MediaKindName},
			{Name: "album-artist", ToKind: "artist"},
		}},
		EntityKind{Name: "artist", Archetype: "person", Relations: []RelationSpec{{Name: "artist-credit", ToKind: MediaKindName}}},
	)
	return bundle
}

// TestValidateBundleKindRelationsAndRootPath: a non-container map at Path "$"
// with a NamePath and KindRelations resolving to a sibling map validates; "$"
// without a NamePath or on a container map, kind relations that are
// undeclared, Media-targeted, unmatched or shared with another kind, kind
// relations on a container map, and {parent} in an entity map lookup are
// rejected.
func TestValidateBundleKindRelationsAndRootPath(t *testing.T) {
	artistMap := EntityMap{Kind: "artist", Relation: "artist-credit", Path: "artist-credit", NamePath: "artist.name"}
	albumMap := EntityMap{
		Kind: "album", Relation: "album-track", Path: "$", NamePath: "title",
		KindRelations: map[string]string{"album-artist": "artist-credit"},
	}
	valid := releaseEntityBundle()
	valid.Scrapers[0].EntityMaps = []EntityMap{artistMap, albumMap}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected a valid album map: %v", err)
	}
	trimmed := releaseEntityBundle()
	rootOnly := albumMap
	rootOnly.Path, rootOnly.KindRelations = " $ ", nil
	trimmed.Scrapers[0].EntityMaps = []EntityMap{rootOnly}
	if err := ValidateBundle(trimmed); err != nil {
		t.Fatalf("ValidateBundle rejected a root-element map without kind relations: %v", err)
	}

	cases := map[string]struct {
		mutate func(*Bundle, *EntityMap)
		want   string
	}{
		"root path without name path": {func(_ *Bundle, m *EntityMap) { m.NamePath = " " }, `with path "$" requires a name path`},
		"other list syntax path":      {func(_ *Bundle, m *EntityMap) { m.Path = "$[?status=Official]" }, "allowed only in CandidatesPath and ItemsPath"},
		"undeclared kind relation": {func(_ *Bundle, m *EntityMap) { m.KindRelations = map[string]string{"nope": "artist-credit"} },
			`entity map for kind "album" links relation "nope" that the kind does not declare toward an entity kind`},
		"media kind relation": {func(_ *Bundle, m *EntityMap) { m.KindRelations = map[string]string{"album-track": "artist-credit"} },
			"does not declare toward an entity kind"},
		"no sibling map": {func(_ *Bundle, m *EntityMap) { m.KindRelations["album-artist"] = "other" },
			`which no "artist" entity map in the scraper declares`},
		"shared sibling relation": {func(b *Bundle, _ *EntityMap) {
			b.EntityKinds[0].Relations = append(b.EntityKinds[0].Relations, RelationSpec{Name: "artist-credit", ToKind: MediaKindName})
			b.Scrapers[0].EntityMaps = append(b.Scrapers[0].EntityMaps, EntityMap{Kind: "genre", Relation: "artist-credit", Path: "genres"})
		}, `which an entity map of a kind other than "artist" also declares`},
		"entity lookup parent": {func(_ *Bundle, m *EntityMap) {
			m.LookupTemplate, m.LookupIDPath, m.MaxLookups = "/release/{id}?medium={parent}", "id", 1
		}, "reference lookup template uses {parent} outside LookupTemplate and ItemLookupTemplate"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			bundle := releaseEntityBundle()
			entityMap := albumMap
			entityMap.KindRelations = maps.Clone(albumMap.KindRelations)
			bundle.Scrapers[0].EntityMaps = []EntityMap{artistMap}
			tc.mutate(&bundle, &entityMap)
			bundle.Scrapers[0].EntityMaps = append(bundle.Scrapers[0].EntityMaps, entityMap)
			err := ValidateBundle(bundle)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ValidateBundle = %v, want an error containing %q", err, tc.want)
			}
		})
	}

	containerRoot := containerExtrasBundle()
	containerRoot.Scrapers[0].EntityMaps = []EntityMap{{Kind: "series", Container: true, Path: "$", TitlePath: "name"}}
	if err := ValidateBundle(containerRoot); err == nil || !strings.Contains(err.Error(), "allowed only in CandidatesPath and ItemsPath") {
		t.Fatalf("ValidateBundle = %v, want a container map at \"$\" rejected", err)
	}
	containerKindRelations := containerExtrasBundle()
	containerKindRelations.Scrapers[0].EntityMaps = []EntityMap{
		{Kind: "genre", Relation: "genres", Path: "genres", NamePath: "name"},
		{Kind: "series", Container: true, TitlePath: "name", KindRelations: map[string]string{"in-genre": "genres"}},
	}
	if err := ValidateBundle(containerKindRelations); err == nil || !strings.Contains(err.Error(), "must not declare kind relations") {
		t.Fatalf("ValidateBundle = %v, want kind relations on a container map rejected", err)
	}
}
