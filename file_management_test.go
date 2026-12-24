package sdk

import (
	"fmt"
	"strings"
	"testing"
)

func validFileManagementBundle() Bundle {
	return Bundle{
		ID:           "sample-plugin",
		Version:      "0.1.0",
		SDKFloor:     Version,
		SDKCeiling:   Version,
		DisplayName:  LocaleString{"en": "Sample"},
		MediaLabel:   LocaleString{"en": "Item"},
		MediaClasses: []string{"video", "audio"},
		MediaFields: []FieldSpec{
			{Name: "edition", Type: "text"},
		},
		FamilyScopes: []FamilyScopeSpec{
			{Value: "standard", DisplayName: LocaleString{"en": "Standard"}, Default: true},
		},
		EntityKinds: []EntityKind{
			{
				Name:      "collection",
				Archetype: "container",
			},
			{
				Name:      "group",
				Archetype: "container",
				Fields:    []FieldSpec{{Name: "code", Type: "text"}},
				Relations: []RelationSpec{
					{
						Name:       "items",
						ToKind:     MediaKindName,
						Attributes: []string{"role"},
					},
					{
						Name:   "collection",
						ToKind: "collection",
					},
				},
			},
		},
		Layouts: []LayoutSpec{{ID: "browse", Role: "browse"}},
		FileManagement: &FileManagementSpec{
			StorageBacked:  true,
			FolderUnitMode: "dedicated-media-dir",
			Presets: []NamingPresetSpec{
				{
					ID:          "default-layout",
					DisplayName: LocaleString{"en": "Default Layout"},
					FamilyScope: "standard",
					MediaClass:  "video",
					Template:    "[{rel.items.collection.title}/][{rel.items.title}/]{title} ({year})[ - {media.edition}][ - {rel.items@attr.role}].{ext}",
					Default:     true,
				},
				{
					ID:          "group-code",
					DisplayName: LocaleString{"en": "By Group Code"},
					Template:    "{rel.items.code}/{title}.{ext}",
				},
			},
			CompanionSidecars: []CompanionSidecarSpec{
				{
					Kind:            "caption",
					MatchMode:       "stem-dot",
					Suffixes:        []string{"en"},
					Extensions:      []string{"srt", "vtt"},
					RenameWithMedia: true,
				},
				{
					Kind:       "artwork",
					MatchMode:  "folder-fixed",
					FixedNames: []string{"cover.jpg"},
				},
			},
			TagWriteback: &TagWritebackSpec{
				Formats:          []string{"id3v2", "vorbis"},
				EmbedArtworkSlot: "square",
				SidecarWASMHook:  true,
				FieldMappings: []TagFieldMappingSpec{
					{
						Source:     "title",
						FormatKeys: map[string]string{"id3v2": "TIT2", "vorbis": "TITLE"},
						MultiValue: "first",
						Writable:   true,
					},
					{
						Source:     "rel.items.code",
						FormatKeys: map[string]string{"vorbis": "GROUPCODE"},
						MultiValue: "join-semicolon",
					},
				},
			},
			HygieneRules: &DiskHygieneSpec{
				JunkGlobs:             []string{"*.tmp", ".DS_Store"},
				FlagUnmatchedSidecars: true,
			},
		},
	}
}

func TestFileManagementVocabularyCopies(t *testing.T) {
	check := func(name string, fn func() []string) {
		t.Helper()
		a := fn()
		if len(a) == 0 {
			t.Fatalf("%s returned empty slice", name)
		}
		orig := a[0]
		a[0] = "mutated"
		b := fn()
		if b[0] != orig {
			t.Fatalf("%s did not return a copy", name)
		}
	}
	check("FolderUnitModes", FolderUnitModes)
	check("CompanionSidecarKinds", CompanionSidecarKinds)
	check("CompanionMatchModes", CompanionMatchModes)
	check("TagWritebackFormats", TagWritebackFormats)
	check("TagMultiValueModes", TagMultiValueModes)
}

func TestValidateFileManagementSpecValid(t *testing.T) {
	b := validFileManagementBundle()
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle failed on valid FileManagementSpec: %v", err)
	}
}

func TestValidateFileManagementSpecErrors(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Bundle)
		wantErr string
	}{
		{
			name:    "unknown folderUnitMode",
			mutate:  func(b *Bundle) { b.FileManagement.FolderUnitMode = "bogus" },
			wantErr: "folderUnitMode",
		},
		{
			name: "too many presets",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets = nil
				for i := 0; i <= MaxNamingPresets; i++ {
					b.FileManagement.Presets = append(b.FileManagement.Presets, NamingPresetSpec{
						ID:          fmt.Sprintf("p-%d", i),
						DisplayName: LocaleString{"en": "P"},
						Template:    "{title}.{ext}",
					})
				}
			},
			wantErr: "maximum is 16",
		},
		{
			name: "two default presets",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[1].Default = true
			},
			wantErr: "more than one default preset",
		},
		{
			name: "unknown alternative",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Alternatives = []string{"missing"}
			},
			wantErr: "not a declared preset",
		},
		{
			name: "repeated alternative",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Alternatives = []string{"group-code", "group-code"}
			},
			wantErr: "repeats alternative",
		},
		{
			name: "self alternative",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Alternatives = []string{"default-layout"}
			},
			wantErr: "form a cycle",
		},
		{
			name: "alternative cycle",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Alternatives = []string{"group-code"}
				b.FileManagement.Presets[1].Alternatives = []string{"default-layout"}
			},
			wantErr: "form a cycle",
		},
		{
			name: "undeclared appliesWhen field",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].AppliesWhen = map[string]string{"missing": "x"}
			},
			wantErr: "appliesWhen: undeclared media field",
		},
		{
			name: "duplicate preset ID",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[1].ID = b.FileManagement.Presets[0].ID
			},
			wantErr: "duplicate preset ID",
		},
		{
			name: "undeclared familyScope",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].FamilyScope = "unknown-scope"
			},
			wantErr: "familyScope",
		},
		{
			name: "undeclared mediaClass",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].MediaClass = "image"
			},
			wantErr: "mediaClass",
		},
		{
			name: "undeclared media field in template",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Template = "{media.missing}.{ext}"
			},
			wantErr: "undeclared media field",
		},
		{
			name: "undeclared relation in template",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Template = "{rel.missing.title}.{ext}"
			},
			wantErr: "undeclared media-targeted relation",
		},
		{
			name: "undeclared relation field in template",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Template = "{rel.items.nope}.{ext}"
			},
			wantErr: "does not declare field",
		},
		{
			name: "undeclared relation attribute in template",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Template = "{rel.items@attr.nope}.{ext}"
			},
			wantErr: "does not declare attribute",
		},
		{
			name: "undeclared 2-hop relation in template",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Template = "{rel.items.nope.title}.{ext}"
			},
			wantErr: "2nd-hop relation",
		},
		{
			name: "invalid template syntax",
			mutate: func(b *Bundle) {
				b.FileManagement.Presets[0].Template = "../{title}.{ext}"
			},
			wantErr: "traversal",
		},
		{
			name: "unknown companion sidecar kind",
			mutate: func(b *Bundle) {
				b.FileManagement.CompanionSidecars[0].Kind = "bogus"
			},
			wantErr: "kind",
		},
		{
			name: "unknown companion matchMode",
			mutate: func(b *Bundle) {
				b.FileManagement.CompanionSidecars[0].MatchMode = "bogus"
			},
			wantErr: "matchMode",
		},
		{
			name: "folder-fixed without fixedNames",
			mutate: func(b *Bundle) {
				b.FileManagement.CompanionSidecars[1].FixedNames = nil
			},
			wantErr: "requires fixedNames",
		},
		{
			name: "unknown tagWriteback format",
			mutate: func(b *Bundle) {
				b.FileManagement.TagWriteback.Formats = []string{"bogus"}
			},
			wantErr: "format",
		},
		{
			name: "unknown embedArtworkSlot",
			mutate: func(b *Bundle) {
				b.FileManagement.TagWriteback.EmbedArtworkSlot = "bogus"
			},
			wantErr: "embedArtworkSlot",
		},
		{
			name: "undeclared fieldMapping source",
			mutate: func(b *Bundle) {
				b.FileManagement.TagWriteback.FieldMappings[0].Source = "media.nope"
			},
			wantErr: "undeclared media field",
		},
		{
			name: "formatKey not in declared formats",
			mutate: func(b *Bundle) {
				b.FileManagement.TagWriteback.FieldMappings[0].FormatKeys["mp4"] = "©nam"
			},
			wantErr: "not in declared formats",
		},
		{
			name: "unknown multiValue",
			mutate: func(b *Bundle) {
				b.FileManagement.TagWriteback.FieldMappings[0].MultiValue = "bogus"
			},
			wantErr: "multiValue",
		},
		{
			name: "invalid junkGlob",
			mutate: func(b *Bundle) {
				b.FileManagement.HygieneRules.JunkGlobs = []string{"["}
			},
			wantErr: "junkGlob",
		},
		{
			name: "junkGlob with traversal",
			mutate: func(b *Bundle) {
				b.FileManagement.HygieneRules.JunkGlobs = []string{"../*.tmp"}
			},
			wantErr: "must not contain '..'",
		},
		{
			name: "stem-suffix without suffixes",
			mutate: func(b *Bundle) {
				b.FileManagement.CompanionSidecars[0].MatchMode = "stem-suffix"
				b.FileManagement.CompanionSidecars[0].Suffixes = nil
			},
			wantErr: "requires suffixes",
		},
		{
			name: "invalid extension with dot",
			mutate: func(b *Bundle) {
				b.FileManagement.CompanionSidecars[0].Extensions = []string{".srt"}
			},
			wantErr: "lowercase extension with no dot",
		},
		{
			name: "duplicate extension",
			mutate: func(b *Bundle) {
				b.FileManagement.CompanionSidecars[0].Extensions = []string{"srt", "srt"}
			},
			wantErr: "duplicate extension",
		},
		{
			name: "fixedName with separator",
			mutate: func(b *Bundle) {
				b.FileManagement.CompanionSidecars[1].FixedNames = []string{"sub/cover.jpg"}
			},
			wantErr: "plain path element without separators",
		},
		{
			name: "suffix with separator",
			mutate: func(b *Bundle) {
				b.FileManagement.CompanionSidecars[0].Suffixes = []string{"../en"}
			},
			wantErr: "plain path element without separators",
		},
		{
			name: "tagWriteback empty formats",
			mutate: func(b *Bundle) {
				b.FileManagement.TagWriteback.Formats = nil
			},
			wantErr: "requires at least one format",
		},
		{
			name: "blank formatKeys value",
			mutate: func(b *Bundle) {
				b.FileManagement.TagWriteback.FieldMappings[0].FormatKeys["id3v2"] = "   "
			},
			wantErr: "value must be non-blank",
		},
		{
			name: "fieldMapping source with template syntax",
			mutate: func(b *Bundle) {
				b.FileManagement.TagWriteback.FieldMappings[0].Source = "{title}"
			},
			wantErr: "bare token name",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := validFileManagementBundle()
			tc.mutate(&b)
			err := ValidateBundle(b)
			if err == nil {
				t.Fatalf("ValidateBundle succeeded, want error containing %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("ValidateBundle error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}
}
