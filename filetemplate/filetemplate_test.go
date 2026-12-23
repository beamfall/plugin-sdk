package filetemplate_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/beamfall/plugin-sdk/filetemplate"
)

func TestParseAndRenderBuiltinsAndRelations(t *testing.T) {
	tmpl, err := filetemplate.Parse(
		"[{rel.parent.title}/][{rel.parent.collection.title}/]{rel.creator.title ?? \"Unknown\"} - {title} ({year})[ - {versionLabel}][ - P{partOrdinal|pad:2}].{ext}",
	)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	ctx := filetemplate.Context{
		Title:        "Sample: Part One",
		SortTitle:    "sample part one",
		Year:         "2024",
		VersionLabel: "Director Cut",
		PartOrdinal:  "3",
		OrigStem:     "raw_file",
		MediaClass:   "video",
		Ext:          "mkv",
		Relations: map[string]filetemplate.RelationValue{
			"parent": {
				Title: "Group A",
				Relations: map[string]filetemplate.RelationValue{
					"collection": {Title: "Archive Set"},
				},
			},
		},
	}

	res := tmpl.Render(ctx)
	if res.MissingRequired {
		t.Fatalf("unexpected MissingRequired: %v", res.MissingTokens)
	}
	want := "Group A/Archive Set/Unknown - Sample - Part One (2024) - Director Cut - P03.mkv"
	if res.Path != want {
		t.Fatalf("Path = %q, want %q", res.Path, want)
	}

	// Optional blocks collapse when inner tokens are absent.
	ctxMinimal := filetemplate.Context{
		Title: "Solo Work",
		Year:  "2025",
		Ext:   "flac",
	}
	resMin := tmpl.Render(ctxMinimal)
	if resMin.MissingRequired {
		t.Fatalf("unexpected MissingRequired: %v", resMin.MissingTokens)
	}
	wantMin := "Unknown - Solo Work (2025).flac"
	if resMin.Path != wantMin {
		t.Fatalf("Path = %q, want %q", resMin.Path, wantMin)
	}
}

func TestRenderAllTokensAndPipes(t *testing.T) {
	cases := []struct {
		name     string
		template string
		ctx      filetemplate.Context
		want     string
		missing  bool
	}{
		{
			name:     "builtins sortTitle origStem mediaClass",
			template: "{mediaClass}/{sortTitle}/{origStem}.{ext}",
			ctx: filetemplate.Context{
				SortTitle:  "alpha",
				OrigStem:   "orig_01",
				MediaClass: "audio",
				Ext:        "mp3",
			},
			want: "audio/alpha/orig_01.mp3",
		},
		{
			name:     "media field and relation field and attr",
			template: "{media.edition}/{rel.publisher.code}/{rel.contributor@attr.role}/{title}.{ext}",
			ctx: filetemplate.Context{
				Title:       "Item",
				Ext:         "bin",
				MediaFields: map[string]string{"edition": "deluxe"},
				Relations: map[string]filetemplate.RelationValue{
					"publisher":   {Fields: map[string]string{"code": "PUB-1"}},
					"contributor": {Attrs: map[string]string{"role": "lead"}},
				},
			},
			want: "deluxe/PUB-1/lead/Item.bin",
		},
		{
			name:     "tags sort and tag.first",
			template: "{tag.first}/{tags|sort}/{title}.{ext}",
			ctx: filetemplate.Context{
				Title: "Work",
				Ext:   "m4a",
				Tags:  []string{"zeta", "alpha", "mid"},
			},
			want: "zeta/alpha, mid, zeta/Work.m4a",
		},
		{
			name:     "pad widths 2 3 4 and decimal",
			template: "{partOrdinal|pad:2}-{partOrdinal|pad:3}-{partOrdinal|pad:4}",
			ctx:      filetemplate.Context{PartOrdinal: "7"},
			want:     "07-007-0007",
		},
		{
			name:     "date pipes year month day iso",
			template: "{media.released|year}/{media.released|month}/{media.released|day}/{media.released|iso}",
			ctx: filetemplate.Context{
				MediaFields: map[string]string{"released": "2024-03-09T12:00:00Z"},
			},
			want: "2024/03/09/2024-03-09",
		},
		{
			name:     "case ascii trim trunc",
			template: "{title|trim|ascii|lower|trunc:8}/{title|trim|upper|trunc:3}",
			ctx:      filetemplate.Context{Title: "  Café Øresund  "},
			want:     "cafe ore/CAF",
		},
		{
			name:     "missing required sets MissingRequired",
			template: "{rel.creator.title}/{title}.{ext}",
			ctx:      filetemplate.Context{Title: "Only Title", Ext: "mkv"},
			want:     "Only Title.mkv",
			missing:  true,
		},
		{
			name:     "escaped quote in fallback",
			template: `{rel.creator.title ?? "Un\"known"}.{ext}`,
			ctx:      filetemplate.Context{Ext: "mkv"},
			want:     "Unknown.mkv",
		},
		{
			name:     "empty fallback satisfies required token",
			template: `{versionLabel ?? ""}{title}.{ext}`,
			ctx:      filetemplate.Context{Title: "Item", Ext: "mkv"},
			want:     "Item.mkv",
			missing:  false,
		},
		{
			name:     "empty fallback inside optional block does not collapse",
			template: `[{versionLabel ?? ""}-]{title}.{ext}`,
			ctx:      filetemplate.Context{Title: "Item", Ext: "mkv"},
			want:     "-Item.mkv",
			missing:  false,
		},
		{
			name:     "slash in token value does not create directory",
			template: `{title}.{ext}`,
			ctx:      filetemplate.Context{Title: "AC/DC", Ext: "flac"},
			want:     "AC_DC.flac",
		},
		{
			name:     "slash in fallback value does not create directory",
			template: `{rel.creator.title ?? "A/B"}.{ext}`,
			ctx:      filetemplate.Context{Ext: "flac"},
			want:     "A_B.flac",
		},
		{
			name:     "sanitized to empty sets MissingRequired",
			template: `{title}`,
			ctx:      filetemplate.Context{Title: "???"},
			want:     "",
			missing:  true,
		},
		{
			name:     "tags lower then sort applies pipes in order",
			template: `{tags|lower|sort}`,
			ctx:      filetemplate.Context{Tags: []string{"Z", "a"}},
			want:     "a, z",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpl, err := filetemplate.Parse(tc.template)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tc.template, err)
			}
			res := tmpl.Render(tc.ctx)
			if res.MissingRequired != tc.missing {
				t.Fatalf("MissingRequired = %v, want %v (tokens: %v)", res.MissingRequired, tc.missing, res.MissingTokens)
			}
			if res.Path != tc.want {
				t.Fatalf("Path = %q, want %q", res.Path, tc.want)
			}
		})
	}
}

func TestSanitizeComponentAndPath(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "colon space", in: "Title: Subtitle", want: "Title - Subtitle"},
		{name: "illegal chars and control", in: "a<b>c:d\"e/f\\g|h?i*j\x00\x1f\x7f", want: "abcdefghij"},
		{name: "trailing dots and spaces", in: "hello. . ", want: "hello"},
		{name: "dot neutralized", in: ".", want: "_"},
		{name: "dotdot neutralized", in: "..", want: "_"},
		{name: "windows reserved CON", in: "CON", want: "_CON"},
		{name: "windows reserved lowercase with ext", in: "nul.txt", want: "_nul.txt"},
		{name: "windows reserved COM9", in: "COM9", want: "_COM9"},
		{name: "windows reserved LPT1", in: "lpt1.mkv", want: "_lpt1.mkv"},
		{name: "windows reserved COM1 superscript", in: "COM¹.mkv", want: "_COM¹.mkv"},
		{name: "windows reserved LPT2 superscript", in: "lpt².txt", want: "_lpt².txt"},
		{name: "windows reserved CON with trailing space before ext", in: "CON .txt", want: "_CON .txt"},
		{name: "NFC normalization", in: "Cafe\u0301", want: "Caf\u00e9"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := filetemplate.SanitizeComponent(tc.in)
			if got != tc.want {
				t.Fatalf("SanitizeComponent(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}

	// Test 255-byte truncation without splitting multi-byte UTF-8 runes.
	long := strings.Repeat("é", 200) // 400 bytes in NFC
	got := filetemplate.SanitizeComponent(long)
	if len(got) > 255 {
		t.Fatalf("truncated length = %d, want <= 255", len(got))
	}
	if !utf8.ValidString(got) {
		t.Fatal("truncated string is not valid UTF-8")
	}
	if len(got) != 254 {
		t.Fatalf("expected 254 bytes (127 two-byte runes), got %d", len(got))
	}

	if gotPath := filetemplate.SanitizePath("/a//b/ /c/"); gotPath != "a/b/c" {
		t.Fatalf("SanitizePath redundant slashes = %q, want %q", gotPath, "a/b/c")
	}

	// Long title preserves .mkv extension within 255 bytes.
	longTmpl, err := filetemplate.Parse("{title}.{ext}")
	if err != nil {
		t.Fatalf("Parse longTmpl: %v", err)
	}
	longRes := longTmpl.Render(filetemplate.Context{
		Title: strings.Repeat("a", 300),
		Ext:   "mkv",
	})
	if len(longRes.Path) != 255 {
		t.Fatalf("longRes.Path len = %d, want 255", len(longRes.Path))
	}
	if !strings.HasSuffix(longRes.Path, ".mkv") {
		t.Fatalf("longRes.Path = %q, expected .mkv suffix preserved", longRes.Path)
	}
}

func TestParseRejectsInvalidTemplates(t *testing.T) {
	invalid := []string{
		"",
		"   ",
		`a\b\{title}`,
		"../{title}",
		"[{year}/..]",
		"[../{year}]",
		"{title}/./{ext}",
		"..",
		".",
		"{}",
		"[]",
		"[ - ]",
		"[[{title}]]",
		"[{title}",
		"{title}]",
		"{title",
		"title}",
		"{unknown}",
		"{media.}",
		"{media.BadSlug}",
		"{rel.a}",
		"{rel.a.b.c.title}",
		"{rel.a.b.other}",
		"{rel.a@attr.}",
		"{partOrdinal|pad:1}",
		"{partOrdinal|pad:5}",
		"{partOrdinal|pad}",
		"{title|trunc:0}",
		"{title|trunc}",
		"{title|lower:1}",
		"{title|bogus}",
		"{title ?? unquoted}",
		`{title ?? "unclosed}`,
		`{title ?? "ok" trailing}`,
	}

	for _, raw := range invalid {
		if _, err := filetemplate.Parse(raw); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", raw)
		}
	}
}
