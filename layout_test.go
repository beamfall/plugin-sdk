package sdk

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestValidateBundleCreditRoleDeclarations(t *testing.T) {
	cases := []struct {
		name  string
		roles []CreditRoleSpec
		want  string
	}{
		{"empty ID", []CreditRoleSpec{{Label: L("Contributor")}}, `credit role ID "" must be a lowercase slug`},
		{"invalid ID", []CreditRoleSpec{{ID: "Voice_Actor", Label: L("Voice actor")}}, `credit role ID "Voice_Actor" must be a lowercase slug`},
		{"duplicate ID", []CreditRoleSpec{{ID: "editor", Label: L("Editor")}, {ID: "editor", Label: L("Other editor")}}, `duplicate credit role ID "editor"`},
		{"missing label", []CreditRoleSpec{{ID: "editor"}}, `credit role "editor" label is required`},
		{"missing fallback", []CreditRoleSpec{{ID: "editor", Label: LocaleString{"fr": "Éditeur"}}}, `locale map must carry an "en" entry`},
		{"invalid locale", []CreditRoleSpec{{ID: "editor", Label: LocaleString{"en": "Editor", "FR": "Éditeur"}}}, `locale map tag "FR" is not a lowercase BCP-47 tag`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := validBundle()
			b.CreditRoles = tc.roles
			wantBundleError(t, b, tc.want)
		})
	}

	b := validBundle()
	for i := range 16 {
		b.CreditRoles = append(b.CreditRoles, CreditRoleSpec{ID: "role-" + strconv.Itoa(i), Label: L("Contributor")})
	}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("bundle with 16 credit roles: %v", err)
	}
	b.CreditRoles = append(b.CreditRoles, CreditRoleSpec{ID: "extra-role", Label: L("Extra role")})
	wantBundleError(t, b, "at most 16 credit roles may be declared")
}

func TestValidateBundleLayoutCreditRole(t *testing.T) {
	b := sourceSectionBundle(SourceSpec{Kind: "entity-items", EntityKind: "person"})
	b.EntityKinds = []EntityKind{{Name: "person", Archetype: "person"}}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("unfiltered source without role declarations: %v", err)
	}

	section := &b.Layouts[0].Sections[0]
	section.Source.CreditRole = "author"
	wantBundleError(t, b, `filters by undeclared credit role "author"`)
	b.CreditRoles = []CreditRoleSpec{{ID: "translator", Label: L("Translator")}}
	wantBundleError(t, b, `filters by undeclared credit role "author"`)

	section.Source.CreditRole = "translator"
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("source with declared role: %v", err)
	}
	b.EntityKinds[0].Archetype = "category"
	wantBundleError(t, b, "a credit role filter requires a person entity kind")

	b.EntityKinds = nil
	wantBundleError(t, b, `lists undeclared entity kind "person"`)

	section.Source = SourceSpec{Kind: "all-items", CreditRole: "translator"}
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
		"ordered-container-position", "recently-added", "recently-played",
	} {
		section.SortKey = sort
		if err := ValidateBundle(b); err != nil {
			t.Errorf("sort key %q: %v", sort, err)
		}
	}

	section.ProgressFilter = "played"
	wantBundleError(t, b, `unknown progress filter "played"`)
	section.ProgressFilter = ""
	for _, sort := range []string{"author", "series-order", "field:name"} {
		section.SortKey = sort
		wantBundleError(t, b, `unknown sort key "`+sort+`"`)
	}

	section.Kind = "shelf"
	section.SortKey = "title"
	wantBundleError(t, b, "only grid sections take a progress filter, sort key, or sort credit role")
	section.SortKey = ""
	section.ProgressFilter = "finished"
	wantBundleError(t, b, "only grid sections take a progress filter, sort key, or sort credit role")
}

func TestValidateBundleGridSortCreditRole(t *testing.T) {
	b := sourceSectionBundle(SourceSpec{Kind: "all-items"})
	section := &b.Layouts[0].Sections[0]
	section.Kind = "grid"
	section.SortKey = "person-relation"
	wantBundleError(t, b, "person-relation sort requires a credit role")

	section.SortCreditRole = "translator"
	wantBundleError(t, b, `sorts by undeclared credit role "translator"`)
	b.CreditRoles = []CreditRoleSpec{{ID: "translator", Label: L("Translator")}}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("sort with declared role: %v", err)
	}

	for _, sort := range []string{"", "title", "ordered-container-position"} {
		section.SortKey = sort
		wantBundleError(t, b, "only person-relation sorts take a credit role")
	}
	section.Kind = "shelf"
	section.SortKey = ""
	wantBundleError(t, b, "only grid sections take a progress filter, sort key, or sort credit role")
}

func TestBundleLayoutOptionsJSON(t *testing.T) {
	b := validBundle()
	b.EntityKinds = []EntityKind{{Name: "person", Archetype: "person"}}
	b.CreditRoles = []CreditRoleSpec{
		{ID: "editor", Label: L("Editor")},
		{ID: "translator", Label: LocaleString{"en": "Translator", "fr": "Traducteur"}},
	}
	b.Layouts[0].Sections = []SectionSpec{
		{ID: "editors", Kind: "shelf", Source: SourceSpec{Kind: "entity-items", EntityKind: "person", CreditRole: "editor"}},
		{ID: "translators", Kind: "shelf", Source: SourceSpec{Kind: "entity-items", EntityKind: "person", CreditRole: "translator"}},
		{ID: "by-person", Kind: "grid", Source: SourceSpec{Kind: "all-items"}, ProgressFilter: "in-progress", SortKey: "person-relation", SortCreditRole: "translator"},
		{ID: "by-position", Kind: "grid", Source: SourceSpec{Kind: "all-items"}, SortKey: "ordered-container-position"},
	}
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{
		`"CreditRoles":[`, `"CreditRole":"editor"`, `"CreditRole":"translator"`, `"ProgressFilter":"in-progress"`,
		`"SortKey":"person-relation"`, `"SortCreditRole":"translator"`, `"SortKey":"ordered-container-position"`,
	} {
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
	if !reflect.DeepEqual(decoded.CreditRoles, b.CreditRoles) {
		t.Errorf("decoded credit roles = %+v, want %+v", decoded.CreditRoles, b.CreditRoles)
	}
	if !reflect.DeepEqual(decoded.Layouts[0].Sections, b.Layouts[0].Sections) {
		t.Errorf("decoded sections = %+v, want %+v", decoded.Layouts[0].Sections, b.Layouts[0].Sections)
	}

	raw, err = json.Marshal(sourceSectionBundle(SourceSpec{Kind: "all-items"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"CreditRoles"`, `"CreditRole"`, `"ProgressFilter"`, `"SortKey"`, `"SortCreditRole"`} {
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
	if len(legacy.CreditRoles) != 0 || section.Source.CreditRole != "" || section.ProgressFilter != "" || section.SortKey != "" || section.SortCreditRole != "" {
		t.Errorf("absent layout fields decoded as nonempty: %+v", section)
	}
}
