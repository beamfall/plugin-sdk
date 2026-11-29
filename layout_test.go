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
	for _, progress := range []string{"", "any", "not-started", "in-progress", "finished"} {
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

func TestValidateBundleGridChoices(t *testing.T) {
	title := SortKeySpec{SortKey: "title"}
	editor := SortKeySpec{SortKey: "person-relation", SortCreditRole: "editor"}
	translator := SortKeySpec{SortKey: "person-relation", SortCreditRole: "translator"}
	tests := []struct {
		name    string
		section SectionSpec
		want    string
	}{
		{
			name: "both axes with distinct roles for one sort key",
			section: SectionSpec{
				ProgressFilterOptions: []string{"any", "not-started", "in-progress", "finished"},
				DefaultProgressFilter: "any",
				SortKeyOptions:        []SortKeySpec{title, editor, translator},
				DefaultSortKey:        &translator,
			},
		},
		{
			name:    "fixed sort and selectable progress",
			section: SectionSpec{SortKey: "title", ProgressFilterOptions: []string{"any"}, DefaultProgressFilter: "any"},
		},
		{
			name:    "fixed progress and selectable sort",
			section: SectionSpec{ProgressFilter: "in-progress", SortKeyOptions: []SortKeySpec{title}, DefaultSortKey: &title},
		},
		{
			name:    "unknown progress option",
			section: SectionSpec{ProgressFilterOptions: []string{"any", "played"}, DefaultProgressFilter: "any"},
			want:    `unknown progress filter option "played"`,
		},
		{
			name:    "empty progress option",
			section: SectionSpec{ProgressFilterOptions: []string{"any", ""}, DefaultProgressFilter: "any"},
			want:    `unknown progress filter option ""`,
		},
		{
			name:    "duplicate progress option",
			section: SectionSpec{ProgressFilterOptions: []string{"any", "any"}, DefaultProgressFilter: "any"},
			want:    `duplicate progress filter option "any"`,
		},
		{
			name:    "progress default outside list",
			section: SectionSpec{ProgressFilterOptions: []string{"any"}, DefaultProgressFilter: "finished"},
			want:    "default progress filter must be one of ProgressFilterOptions",
		},
		{
			name:    "missing progress default",
			section: SectionSpec{ProgressFilterOptions: []string{"any"}},
			want:    "default progress filter must be one of ProgressFilterOptions",
		},
		{
			name:    "progress default without choices",
			section: SectionSpec{DefaultProgressFilter: "any"},
			want:    "default progress filter must be one of ProgressFilterOptions",
		},
		{
			name:    "non-grid with progress choices",
			section: SectionSpec{Kind: "shelf", ProgressFilterOptions: []string{"any"}, DefaultProgressFilter: "any"},
			want:    "only grid sections take progress filter or sort key choices and defaults",
		},
		{
			name:    "fixed progress with choices",
			section: SectionSpec{ProgressFilter: "any", ProgressFilterOptions: []string{"any"}, DefaultProgressFilter: "any"},
			want:    "fixed progress filter and progress filter choices cannot be combined",
		},
		{
			name:    "unknown sort option",
			section: SectionSpec{SortKeyOptions: []SortKeySpec{title, {SortKey: "field:name"}}, DefaultSortKey: &title},
			want:    `unknown sort key "field:name"`,
		},
		{
			name:    "empty sort option",
			section: SectionSpec{SortKeyOptions: []SortKeySpec{title, {}}, DefaultSortKey: &title},
			want:    "sort key option requires a sort key",
		},
		{
			name:    "duplicate sort option",
			section: SectionSpec{SortKeyOptions: []SortKeySpec{editor, editor}, DefaultSortKey: &editor},
			want:    `duplicate sort key option "person-relation" with credit role "editor"`,
		},
		{
			name:    "sort option missing its role",
			section: SectionSpec{SortKeyOptions: []SortKeySpec{title, {SortKey: "person-relation"}}, DefaultSortKey: &title},
			want:    "person-relation sort requires a credit role",
		},
		{
			name:    "sort option with undeclared role",
			section: SectionSpec{SortKeyOptions: []SortKeySpec{title, {SortKey: "person-relation", SortCreditRole: "guest"}}, DefaultSortKey: &title},
			want:    `sorts by undeclared credit role "guest"`,
		},
		{
			name:    "role on a non-relation sort option",
			section: SectionSpec{SortKeyOptions: []SortKeySpec{title, {SortKey: "title", SortCreditRole: "editor"}}, DefaultSortKey: &title},
			want:    "only person-relation sorts take a credit role",
		},
		{
			name:    "sort default matches key but not role",
			section: SectionSpec{SortKeyOptions: []SortKeySpec{editor}, DefaultSortKey: &translator},
			want:    "default sort key and credit role must match one of SortKeyOptions",
		},
		{
			name:    "missing sort default",
			section: SectionSpec{SortKeyOptions: []SortKeySpec{title}},
			want:    "default sort key and credit role must match one of SortKeyOptions",
		},
		{
			name:    "sort default without choices",
			section: SectionSpec{DefaultSortKey: &title},
			want:    "default sort key and credit role must match one of SortKeyOptions",
		},
		{
			name:    "non-grid with sort choices",
			section: SectionSpec{Kind: "shelf", SortKeyOptions: []SortKeySpec{title}, DefaultSortKey: &title},
			want:    "only grid sections take progress filter or sort key choices and defaults",
		},
		{
			name:    "fixed sort with choices",
			section: SectionSpec{SortKey: "title", SortKeyOptions: []SortKeySpec{title}, DefaultSortKey: &title},
			want:    "fixed sort key or credit role and sort key choices cannot be combined",
		},
		{
			name:    "fixed sort role with choices",
			section: SectionSpec{SortCreditRole: "editor", SortKeyOptions: []SortKeySpec{editor}, DefaultSortKey: &editor},
			want:    "fixed sort key or credit role and sort key choices cannot be combined",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := sourceSectionBundle(SourceSpec{Kind: "all-items"})
			b.CreditRoles = []CreditRoleSpec{
				{ID: "editor", Label: L("Editor")},
				{ID: "translator", Label: L("Translator")},
			}
			section := tt.section
			section.ID = b.Layouts[0].Sections[0].ID
			section.Source = b.Layouts[0].Sections[0].Source
			if section.Kind == "" {
				section.Kind = "grid"
			}
			b.Layouts[0].Sections[0] = section
			if tt.want != "" {
				wantBundleError(t, b, tt.want)
			} else if err := ValidateBundle(b); err != nil {
				t.Fatal(err)
			}
		})
	}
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
		{
			ID:                    "all-items",
			Kind:                  "grid",
			Source:                SourceSpec{Kind: "all-items"},
			ProgressFilterOptions: []string{"any", "in-progress"},
			DefaultProgressFilter: "any",
			SortKeyOptions:        []SortKeySpec{{SortKey: "title"}, {SortKey: "person-relation", SortCreditRole: "translator"}},
			DefaultSortKey:        &SortKeySpec{SortKey: "person-relation", SortCreditRole: "translator"},
		},
	}
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{
		`"CreditRoles":[`, `"CreditRole":"editor"`, `"CreditRole":"translator"`, `"ProgressFilter":"in-progress"`,
		`"SortKey":"person-relation"`, `"SortCreditRole":"translator"`, `"SortKey":"ordered-container-position"`,
		`"ProgressFilterOptions":["any","in-progress"]`, `"DefaultProgressFilter":"any"`,
		`"SortKeyOptions":[{"SortKey":"title"},{"SortKey":"person-relation","SortCreditRole":"translator"}]`,
		`"DefaultSortKey":{"SortKey":"person-relation","SortCreditRole":"translator"}`,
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
	for _, field := range []string{
		`"CreditRoles"`, `"CreditRole"`, `"ProgressFilter"`, `"SortKey"`, `"SortCreditRole"`,
		`"ProgressFilterOptions"`, `"DefaultProgressFilter"`, `"SortKeyOptions"`, `"DefaultSortKey"`,
	} {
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
	if section.ProgressFilterOptions != nil || section.DefaultProgressFilter != "" || section.SortKeyOptions != nil || section.DefaultSortKey != nil {
		t.Errorf("absent choice fields decoded as nonempty: %+v", section)
	}
}
