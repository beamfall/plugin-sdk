package sdk

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateBundleLayoutCreditRole(t *testing.T) {
	for _, role := range []string{"", "author", "narrator"} {
		b := sourceSectionBundle(SourceSpec{Kind: "entity-items", EntityKind: "contributor", CreditRole: role})
		b.EntityKinds = []EntityKind{{Name: "contributor", Archetype: "person"}}
		if err := ValidateBundle(b); err != nil {
			t.Errorf("credit role %q: %v", role, err)
		}
	}

	b := sourceSectionBundle(SourceSpec{Kind: "entity-items", EntityKind: "person", CreditRole: "translator"})
	b.EntityKinds = []EntityKind{{Name: "person", Archetype: "person"}}
	wantBundleError(t, b, `unknown credit role "translator"`)

	section := &b.Layouts[0].Sections[0]
	section.Source.CreditRole = "author"
	b.EntityKinds[0].Archetype = "category"
	wantBundleError(t, b, "a credit role filter requires a person entity kind")

	b.EntityKinds = nil
	wantBundleError(t, b, `lists undeclared entity kind "person"`)

	section.Source = SourceSpec{Kind: "all-items", CreditRole: "author"}
	wantBundleError(t, b, `source kind "all-items" does not take a credit role filter`)
}

func TestValidateBundleGridOptions(t *testing.T) {
	b := sourceSectionBundle(SourceSpec{Kind: "all-items"})
	section := &b.Layouts[0].Sections[0]
	section.Kind = "grid"
	for _, progress := range []string{"", "not-started", "in-progress", "finished"} {
		section.ProgressFilter = progress
		if err := ValidateBundle(b); err != nil {
			t.Errorf("progress filter %q: %v", progress, err)
		}
	}
	for _, sort := range []string{
		"", "title", "year", "added", "duration", "last-watched", "random",
		"rating", "release-date", "audience-score", "plays",
		"author", "series-order", "recently-added", "recently-played",
	} {
		section.SortKey = sort
		if err := ValidateBundle(b); err != nil {
			t.Errorf("sort key %q: %v", sort, err)
		}
	}

	section.ProgressFilter = "played"
	wantBundleError(t, b, `unknown progress filter "played"`)
	section.ProgressFilter = ""
	section.SortKey = "field:author"
	wantBundleError(t, b, `unknown sort key "field:author"`)

	section.Kind = "shelf"
	section.SortKey = "title"
	wantBundleError(t, b, "only grid sections take a progress filter or sort key")
	section.SortKey = ""
	section.ProgressFilter = "finished"
	wantBundleError(t, b, "only grid sections take a progress filter or sort key")
}

func TestBundleLayoutOptionsJSON(t *testing.T) {
	b := validBundle()
	b.EntityKinds = []EntityKind{{Name: "person", Archetype: "person"}}
	b.Layouts[0].Sections = []SectionSpec{
		{ID: "authors", Kind: "shelf", Source: SourceSpec{Kind: "entity-items", EntityKind: "person", CreditRole: "author"}},
		{ID: "narrators", Kind: "shelf", Source: SourceSpec{Kind: "entity-items", EntityKind: "person", CreditRole: "narrator"}},
		{ID: "items", Kind: "grid", Source: SourceSpec{Kind: "all-items"}, ProgressFilter: "in-progress", SortKey: "series-order"},
	}
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"CreditRole":"author"`, `"CreditRole":"narrator"`, `"ProgressFilter":"in-progress"`, `"SortKey":"series-order"`} {
		if !strings.Contains(string(raw), field) {
			t.Errorf("bundle JSON missing %s", field)
		}
	}
	var decoded Bundle
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBundle(decoded); err != nil {
		t.Fatal(err)
	}
	sections := decoded.Layouts[0].Sections
	if sections[0].Source.CreditRole != "author" || sections[1].Source.CreditRole != "narrator" {
		t.Errorf("credit roles lost in JSON: %q and %q", sections[0].Source.CreditRole, sections[1].Source.CreditRole)
	}
	grid := sections[2]
	if grid.ProgressFilter != "in-progress" || grid.SortKey != "series-order" {
		t.Errorf("grid settings lost in JSON: progress filter %q, sort key %q", grid.ProgressFilter, grid.SortKey)
	}

	raw, err = json.Marshal(sourceSectionBundle(SourceSpec{Kind: "all-items"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"CreditRole"`, `"ProgressFilter"`, `"SortKey"`} {
		if strings.Contains(string(raw), field) {
			t.Errorf("bundle JSON contains unset field %s", field)
		}
	}
	var legacy Bundle
	if err := json.Unmarshal(raw, &legacy); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBundle(legacy); err != nil {
		t.Fatalf("bundle without the new fields failed validation: %v", err)
	}
	section := legacy.Layouts[0].Sections[0]
	if section.Source.CreditRole != "" || section.ProgressFilter != "" || section.SortKey != "" {
		t.Errorf("absent layout fields decoded as nonempty: %+v", section)
	}
}
