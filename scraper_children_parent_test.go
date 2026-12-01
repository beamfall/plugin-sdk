package sdk

import (
	"fmt"
	"testing"
)

func releaseTrackBundle() Bundle {
	bundle := childListingBundle(
		ChildListing{Level: "release", ListTemplate: "/release?artist={id}", ItemsPath: "releases", Key: "id", Label: "title", Year: "date"},
		ChildListing{Level: "track", ListTemplate: "/release/{parent}", ItemsPath: "media[*].tracks", Key: "recording.id", Label: "title", GroupSequence: "position", Index: "position"},
	)
	scraper := &bundle.Scrapers[0]
	scraper.ItemLookupTemplate = "/recording/{id}?release={parent}&disc={sequence}"
	scraper.ArtworkMap = map[string]string{"poster": "releases[id={parent}].cover || cover"}
	scraper.ItemArtworkMap = map[string]string{"poster": "releases[id={parent}].cover"}
	scraper.EntityMaps = []EntityMap{{Kind: "genre", Relation: "genres", Path: "releases[id={parent}].genres", LookupTemplate: "/genre/{id}?release={parent}", LookupIDPath: "id", MaxLookups: 3}}
	return bundle
}

func TestValidateBundleChildParentAndGroups(t *testing.T) {
	if err := ValidateBundle(releaseTrackBundle()); err != nil {
		t.Fatalf("ValidateBundle rejected {parent} maps and a grouped ItemsPath: %v", err)
	}
	bundle := releaseTrackBundle()
	bundle.Scrapers[0].Children[1].ItemsPath = "$[*].tracks"
	if err := ValidateBundle(bundle); err != nil {
		t.Fatalf("ValidateBundle rejected a root group ItemsPath: %v", err)
	}
}

func TestValidateBundleRejectsInvalidChildParentAndGroups(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ScraperSpec)
		want   string
	}{
		{"parent in lookup", func(s *ScraperSpec) { s.LookupTemplate = "/lookup/{parent}" }, "LookupTemplate may not use {parent}"},
		{"parent in search", func(s *ScraperSpec) { s.SearchTemplate += "&p={parent}" }, "SearchTemplate may not use {parent}"},
		{"parent in lookup by ID", func(s *ScraperSpec) { s.LookupByIDTemplate = map[string]string{"tmdb": "/x/{id}/{parent}"} }, `LookupByIDTemplate["tmdb"] may not use {parent}`},
		{"parent with one level", func(s *ScraperSpec) { s.Children = s.Children[1:]; s.Children[0].ListTemplate = "/release/{id}" }, "requires two or more Children levels"},
		{"two group markers", func(s *ScraperSpec) { s.Children[1].ItemsPath = "media[*].discs[*].tracks" }, `only one "[*]" marker`},
		{"trailing group marker", func(s *ScraperSpec) { s.Children[1].ItemsPath = "media[*]" }, `continue a "[*]" marker`},
		{"list syntax group", func(s *ScraperSpec) { s.Children[1].ItemsPath = "media[?kind=cd][*].tracks" }, "ItemsPath group"},
		{"malformed grouped items", func(s *ScraperSpec) { s.Children[1].ItemsPath = "media[*].tracks..x" }, "ItemsPath must be a non-empty JSON path"},
		{"group sequence without marker", func(s *ScraperSpec) { s.Children[1].ItemsPath = "media.0.tracks" }, `GroupSequence requires an ItemsPath`},
		{"group sequence and sequence", func(s *ScraperSpec) { s.Children[1].Sequence = "disc" }, "mutually exclusive"},
		{"malformed group sequence", func(s *ScraperSpec) { s.Children[1].GroupSequence = "a..b" }, "GroupSequence must be a non-empty JSON path"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bundle := releaseTrackBundle()
			tc.mutate(&bundle.Scrapers[0])
			wantBundleError(t, bundle, fmt.Sprintf("plugin smoke: scraper %q", "example"))
			wantBundleError(t, bundle, tc.want)
		})
	}
}
