package sdk

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"
)

func homeRow(id string) HomeRowSpec {
	return HomeRowSpec{SectionSpec: SectionSpec{
		ID:     id,
		Kind:   "shelf",
		Title:  L("Row " + id),
		Source: SourceSpec{Kind: "recently-added"},
	}}
}

func TestValidateBundleHomeRows(t *testing.T) {
	b := validBundle()
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("bundle without home rows: %v", err)
	}
	for i := range MaxHomeRows {
		row := homeRow("row-" + strconv.Itoa(i))
		row.Suggested = i < MaxSuggestedHomeRows
		row.Kind = HomeRowKinds()[i%len(HomeRowKinds())]
		b.HomeRows = append(b.HomeRows, row)
	}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("bundle with %d home rows, %d suggested: %v", MaxHomeRows, MaxSuggestedHomeRows, err)
	}
	over := b
	over.HomeRows = append(append([]HomeRowSpec{}, b.HomeRows...), homeRow("extra"))
	wantBundleError(t, over, "at most 8 home rows may be declared, got 9")

	tooSuggested := b
	tooSuggested.HomeRows = append([]HomeRowSpec{}, b.HomeRows...)
	tooSuggested.HomeRows[MaxSuggestedHomeRows].Suggested = true
	wantBundleError(t, tooSuggested, "at most 2 home rows may be suggested, got 3")

	cases := []struct {
		name   string
		mutate func(*HomeRowSpec)
		want   string
	}{
		{"empty ID", func(r *HomeRowSpec) { r.ID = "" }, `home row ID "" must be a lowercase slug`},
		{"invalid ID", func(r *HomeRowSpec) { r.ID = "New_Row" }, `home row ID "New_Row" must be a lowercase slug`},
		{"hero kind", func(r *HomeRowSpec) { r.Kind = "hero" }, `home row "r" kind "hero" is not in {shelf, grid, list}`},
		{"filter-bar kind", func(r *HomeRowSpec) { r.Kind = "filter-bar" }, `kind "filter-bar" is not in`},
		{"unknown kind", func(r *HomeRowSpec) { r.Kind = "carousel" }, `kind "carousel" is not in`},
		{"missing title", func(r *HomeRowSpec) { r.Title = nil }, `home row "r" title is required`},
		{"title without fallback", func(r *HomeRowSpec) { r.Title = LocaleString{"fr": "Récents"} }, `locale map must carry an "en" entry`},
		{"unknown card style", func(r *HomeRowSpec) { r.CardStyle = "tile" }, `unknown card style "tile"`},
		{"unknown source", func(r *HomeRowSpec) { r.Source = SourceSpec{Kind: "trending-everywhere"} }, `trending-everywhere`},
		{"entity-media source", func(r *HomeRowSpec) { r.Source = SourceSpec{Kind: "entity-media"} }, `needs an entity context`},
		{"undeclared entity kind", func(r *HomeRowSpec) { r.Source = SourceSpec{Kind: "entity-items", EntityKind: "artist"} }, `lists undeclared entity kind "artist"`},
		{"undeclared entity filter kind", func(r *HomeRowSpec) {
			r.Source.EntityFilter = &EntityFilter{Kind: "genre", Name: "Jazz"}
		}, `entity filter names undeclared entity kind "genre"`},
		{"undeclared media field", func(r *HomeRowSpec) { r.Source.FieldFilters = map[string]any{"genre": "jazz"} }, `filters undeclared media field "genre"`},
		{"limit out of range", func(r *HomeRowSpec) { r.Limit = 101 }, `limit 101 must be in [0, 100]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := validBundle()
			row := homeRow("r")
			tc.mutate(&row)
			b.HomeRows = []HomeRowSpec{row}
			wantBundleError(t, b, tc.want)
		})
	}

	dup := validBundle()
	dup.HomeRows = []HomeRowSpec{homeRow("r"), homeRow("r")}
	wantBundleError(t, dup, `duplicate home row ID "r"`)

	// A Home row ID lives in its own namespace: it may repeat a Layout Section ID.
	shared := sourceSectionBundle(SourceSpec{Kind: "recently-added"})
	shared.HomeRows = []HomeRowSpec{homeRow("s")}
	if err := ValidateBundle(shared); err != nil {
		t.Fatalf("home row reusing a section ID: %v", err)
	}
}

func TestHomeRowsJSONIsAdditive(t *testing.T) {
	legacy := validBundle()
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["HomeRows"]; ok {
		t.Fatalf("a bundle without home rows serializes HomeRows: %s", raw)
	}

	b := validBundle()
	row := homeRow("new-episodes")
	row.Suggested = true
	b.HomeRows = []HomeRowSpec{row}
	raw, err = json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Bundle
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded.HomeRows, b.HomeRows) {
		t.Fatalf("decoded home rows = %+v, want %+v", decoded.HomeRows, b.HomeRows)
	}
	var shape struct {
		HomeRows []map[string]json.RawMessage
	}
	if err := json.Unmarshal(raw, &shape); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"ID", "Kind", "Title", "Source", "Suggested"} {
		if _, ok := shape.HomeRows[0][key]; !ok {
			t.Errorf("home row JSON lacks flattened key %q: %s", key, raw)
		}
	}
}
