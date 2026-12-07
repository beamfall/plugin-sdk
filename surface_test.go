package sdk

import (
	"strconv"
	"strings"
	"testing"
)

func validSurfaceBundle() Bundle {
	b := validBundle()
	b.ConfigFields = []ConfigFieldSpec{
		{Name: "endpoint", Type: "url", Label: L("Endpoint"), Group: "connection"},
	}
	b.Actions = []ActionSpec{
		{ID: "sync", Label: L("Sync")},
	}
	b.Surfaces = []SurfaceSpec{
		{
			ID:                 "library-catalog",
			Placement:          "library-home",
			TemplateID:         "catalog.browse",
			TemplateVersionMin: "1.0",
			TemplateVersionMax: "1.0",
			Order:              10,
			Title:              L("Browse Items"),
			Presentation: &SurfacePresentation{
				Density:     "comfortable",
				CardStyle:   "poster",
				Emphasis:    "default",
				ArtworkSlot: "poster",
				IconToken:   "library-grid",
			},
			Slots: []SurfaceSlotBinding{
				{
					Slot: "header",
					Kind: "copy",
					Copy: L("Curated items"),
				},
				{
					Slot:   "content",
					Kind:   "media-feed",
					Title:  L("All"),
					Source: &SourceSpec{Kind: "all-items"},
					Limit:  24,
				},
				{
					Slot:      "actions",
					Kind:      "action-list",
					ActionIDs: []string{"sync"},
				},
			},
		},
		{
			ID:                 "settings-panel",
			Placement:          "plugin-manage",
			TemplateID:         "plugin.form",
			TemplateVersionMin: "1.0",
			TemplateVersionMax: "1.2",
			Title:              L("Settings"),
			Slots: []SurfaceSlotBinding{
				{
					Slot:        "form",
					Kind:        "config-form",
					ConfigGroup: "connection",
				},
			},
		},
	}
	return b
}

func TestSurfaceVocabulariesReturnCopies(t *testing.T) {
	if len(CardStyles()) != 5 {
		t.Fatalf("CardStyles len = %d", len(CardStyles()))
	}
	cs := CardStyles()
	cs[0] = "tampered"
	if CardStyles()[0] == "tampered" {
		t.Fatal("CardStyles must copy")
	}

	if len(SurfacePlacements()) < 9 {
		t.Fatalf("SurfacePlacements len = %d", len(SurfacePlacements()))
	}
	if len(SurfaceBindingKinds()) < 7 {
		t.Fatalf("SurfaceBindingKinds len = %d", len(SurfaceBindingKinds()))
	}
	if len(SurfaceDensities()) != 3 || len(SurfaceEmphases()) != 3 {
		t.Fatal("unexpected presentation vocabulary lengths")
	}
	defs := SurfaceTemplateDefinitions()
	if len(defs) < 8 {
		t.Fatalf("SurfaceTemplateDefinitions len = %d", len(defs))
	}
	defs[0].Versions[0] = "9.9"
	if SurfaceTemplateDefinitions()[0].Versions[0] == "9.9" {
		t.Fatal("SurfaceTemplateDefinitions must deep copy slices")
	}
}

func TestValidateSectionPresentationHints(t *testing.T) {
	b := sourceSectionBundle(SourceSpec{Kind: "all-items"})
	b.Layouts[0].Sections[0].Subtitle = L("Recent arrivals")
	b.Layouts[0].Sections[0].CardStyle = "landscape"
	b.Layouts[0].Sections[0].Limit = 25
	b.Layouts[0].Sections[0].HideWhenEmpty = true
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("valid section hints failed: %v", err)
	}

	bBadStyle := sourceSectionBundle(SourceSpec{Kind: "all-items"})
	bBadStyle.Layouts[0].Sections[0].CardStyle = "neon"
	wantBundleError(t, bBadStyle, `unknown card style "neon"`)

	bBadLimit := sourceSectionBundle(SourceSpec{Kind: "all-items"})
	bBadLimit.Layouts[0].Sections[0].Limit = 101
	wantBundleError(t, bBadLimit, `limit 101 must be in [0, 100]`)

	bBadSub := sourceSectionBundle(SourceSpec{Kind: "all-items"})
	bBadSub.Layouts[0].Sections[0].Subtitle = LocaleString{"fr": "Sous-titre"}
	wantBundleError(t, bBadSub, `locale map must carry an "en"`)
}

func TestValidateBundleSurfaces(t *testing.T) {
	if err := ValidateBundle(validSurfaceBundle()); err != nil {
		t.Fatalf("validSurfaceBundle failed: %v", err)
	}

	// Test workflow max 16 accepted and 17 rejected.
	wf := validBundle()
	for i := range maxSurfaceWorkflows {
		wf.Surfaces = append(wf.Surfaces, SurfaceSpec{
			ID:                 "wf-" + strconv.Itoa(i),
			Placement:          "workflow",
			TemplateID:         "catalog.search",
			TemplateVersionMin: "1.0",
			TemplateVersionMax: "1.0",
			Slots: []SurfaceSlotBinding{
				{Slot: "results", Kind: "media-feed", Source: &SourceSpec{Kind: "all-items"}},
			},
		})
	}
	if err := ValidateBundle(wf); err != nil {
		t.Fatalf("16 workflows rejected: %v", err)
	}
	wf.Surfaces = append(wf.Surfaces, SurfaceSpec{
		ID:                 "wf-17",
		Placement:          "workflow",
		TemplateID:         "catalog.search",
		TemplateVersionMin: "1.0",
		TemplateVersionMax: "1.0",
		Slots: []SurfaceSlotBinding{
			{Slot: "results", Kind: "media-feed", Source: &SourceSpec{Kind: "all-items"}},
		},
	})
	wantBundleError(t, wf, "workflow placement exceeds maximum")

	cases := []struct {
		name   string
		mutate func(*Bundle)
		want   string
	}{
		{
			name:   "duplicate surface ID",
			mutate: func(b *Bundle) { b.Surfaces[1].ID = b.Surfaces[0].ID },
			want:   `duplicate surface ID`,
		},
		{
			name:   "unknown placement",
			mutate: func(b *Bundle) { b.Surfaces[0].Placement = "global-modal" },
			want:   `placement "global-modal"`,
		},
		{
			name:   "unknown template",
			mutate: func(b *Bundle) { b.Surfaces[0].TemplateID = "custom.html" },
			want:   `unknown template "custom.html"`,
		},
		{
			name: "mismatched major versions",
			mutate: func(b *Bundle) {
				b.Surfaces[0].TemplateVersionMin = "1.0"
				b.Surfaces[0].TemplateVersionMax = "2.0"
			},
			want: `must share one major version`,
		},
		{
			name: "unsupported version range",
			mutate: func(b *Bundle) {
				b.Surfaces[0].TemplateVersionMin = "1.5"
				b.Surfaces[0].TemplateVersionMax = "1.9"
			},
			want: `no supported template version`,
		},
		{
			name:   "placement disallowed by template",
			mutate: func(b *Bundle) { b.Surfaces[0].Placement = "search" },
			want:   `not allowed on placement "search"`,
		},
		{
			name: "duplicate singleton placement",
			mutate: func(b *Bundle) {
				extra := b.Surfaces[0]
				extra.ID = "library-catalog-two"
				b.Surfaces = append(b.Surfaces, extra)
			},
			want: `exceeds singleton cardinality`,
		},
		{
			name: "html script anti-markup firewall",
			mutate: func(b *Bundle) {
				b.Surfaces[0].Slots[0].Copy = L("<script>alert(1)</script>")
			},
			want: `disallowed markup or script payload`,
		},
		{
			name: "javascript uri firewall",
			mutate: func(b *Bundle) {
				b.Surfaces[0].Title = L("javascript:void(0)")
			},
			want: `disallowed markup or script payload`,
		},
		{
			name: "raw html tag firewall",
			mutate: func(b *Bundle) {
				b.Surfaces[0].Slots[0].Copy = L("<b>Bold</b>")
			},
			want: `disallowed markup or script payload`,
		},
		{
			name: "copy rune limit",
			mutate: func(b *Bundle) {
				b.Surfaces[0].Slots[0].Copy = L(strings.Repeat("a", maxSurfaceCopyRunes+1))
			},
			want: `exceeds 4096 runes`,
		},
		{
			name: "wrong slot kind",
			mutate: func(b *Bundle) {
				b.Surfaces[0].Slots[0] = SurfaceSlotBinding{Slot: "header", Kind: "media-feed", Source: &SourceSpec{Kind: "all-items"}}
			},
			want: `does not allow binding kind "media-feed"`,
		},
		{
			name: "too few content bindings",
			mutate: func(b *Bundle) {
				b.Surfaces[0].Slots = b.Surfaces[0].Slots[:1]
			},
			want: `requires at least 1 bindings`,
		},
		{
			name: "undeclared action ID",
			mutate: func(b *Bundle) {
				b.Surfaces[0].Slots[2].ActionIDs = []string{"nonexistent"}
			},
			want: `undeclared action "nonexistent"`,
		},
		{
			name: "undeclared configGroup",
			mutate: func(b *Bundle) {
				b.Surfaces[1].Slots[0].ConfigGroup = "other-group"
			},
			want: `undeclared config group "other-group"`,
		},
		{
			name: "bad presentation cardStyle",
			mutate: func(b *Bundle) {
				b.Surfaces[0].Presentation.CardStyle = "css-grid"
			},
			want: `cardStyle "css-grid"`,
		},
		{
			name: "entity-detail without entityKind",
			mutate: func(b *Bundle) {
				b.Surfaces = []SurfaceSpec{{
					ID:                 "detail-view",
					Placement:          "entity-detail",
					TemplateID:         "catalog.detail",
					TemplateVersionMin: "1.0",
					TemplateVersionMax: "1.0",
				}}
			},
			want: `must name an entityKind`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cand := validSurfaceBundle()
			tc.mutate(&cand)
			wantBundleError(t, cand, tc.want)
		})
	}
}
