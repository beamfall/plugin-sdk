package sdk

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeLiveProvider proves a plugin type can satisfy the seam.
type fakeLiveProvider struct {
	lineup []LiveSource
	slots  []ScheduleSlot
	origin map[string]LiveOrigin
}

var _ LiveSourceProvider = fakeLiveProvider{}

func (p fakeLiveProvider) Lineup(ctx context.Context) ([]LiveSource, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return p.lineup, nil
}

func (p fakeLiveProvider) Schedule(ctx context.Context, window ScheduleWindow) ([]ScheduleSlot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := window.Validate(); err != nil {
		return nil, err
	}
	var out []ScheduleSlot
	for _, slot := range p.slots {
		if slot.End.After(window.From) && slot.Start.Before(window.To) {
			out = append(out, slot)
		}
	}
	return out, nil
}

func (p fakeLiveProvider) Resolve(ctx context.Context, locator string) (LiveOrigin, error) {
	if err := ctx.Err(); err != nil {
		return LiveOrigin{}, err
	}
	origin, ok := p.origin[locator]
	if !ok {
		return LiveOrigin{}, fmt.Errorf("resolve: %w", ErrUnknownLocator)
	}
	return origin, nil
}

func TestFeatureLiveSourceInVocabulary(t *testing.T) {
	if !slices.Contains(FeatureEligibilityCapabilities(), FeatureLiveSource) {
		t.Fatalf("FeatureEligibilityCapabilities() = %v, want it to include %q", FeatureEligibilityCapabilities(), FeatureLiveSource)
	}
	b := partyBundle()
	b.FeatureEligibility = []string{FeatureLiveSource}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle rejected live-source eligibility: %v", err)
	}
}

func TestLiveSourceProviderRoundTrip(t *testing.T) {
	from := time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC)
	p := fakeLiveProvider{
		lineup: []LiveSource{{Key: "src-1", Number: "2.1", Title: "One", Locator: "loc-1", MaxTunes: 2}},
		slots: []ScheduleSlot{
			{SourceKey: "src-1", Start: from, End: from.Add(time.Hour), Title: "In"},
			{SourceKey: "src-1", Start: from.Add(-2 * time.Hour), End: from.Add(-time.Hour), Title: "Out"},
		},
		origin: map[string]LiveOrigin{"loc-1": {URL: "https://origin.example/feed.ts"}},
	}
	ctx := context.Background()
	lineup, err := p.Lineup(ctx)
	if err != nil || len(lineup) != 1 || !ValidLiveSourceKey(lineup[0].Key) {
		t.Fatalf("Lineup = %v, %v", lineup, err)
	}
	slots, err := p.Schedule(ctx, ScheduleWindow{From: from, To: from.Add(6 * time.Hour)})
	if err != nil || len(slots) != 1 || slots[0].Title != "In" {
		t.Fatalf("Schedule = %v, %v", slots, err)
	}
	origin, err := p.Resolve(ctx, lineup[0].Locator)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if err := origin.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if _, err := p.Resolve(ctx, "gone"); !errors.Is(err, ErrUnknownLocator) {
		t.Fatalf("Resolve(gone) error = %v, want ErrUnknownLocator", err)
	}
}

func TestValidLiveSourceKey(t *testing.T) {
	cases := map[string]bool{
		"src-1":                  true,
		"urn:x:42":               true,
		"ключ":                   true,
		strings.Repeat("k", 128): true,
		"":                       false,
		strings.Repeat("k", 129): false,
		"has space":              false,
		"tab\there":              false,
		"nul\x00":                false,
		"bad\xffutf8":            false,
		"zero\u200bwidth":        false,
		"nbsp\u00a0x":            false,
	}
	for key, want := range cases {
		if got := ValidLiveSourceKey(key); got != want {
			t.Errorf("ValidLiveSourceKey(%q) = %v, want %v", key, got, want)
		}
	}
}

func TestScheduleWindowValidate(t *testing.T) {
	from := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		w    ScheduleWindow
		ok   bool
	}{
		{"six hours", ScheduleWindow{From: from, To: from.Add(6 * time.Hour)}, true},
		{"exactly max", ScheduleWindow{From: from, To: from.Add(MaxScheduleWindow)}, true},
		{"empty", ScheduleWindow{From: from, To: from}, false},
		{"reversed", ScheduleWindow{From: from, To: from.Add(-time.Hour)}, false},
		{"zero", ScheduleWindow{}, false},
		{"fifteen days", ScheduleWindow{From: from, To: from.Add(15 * 24 * time.Hour)}, false},
	}
	for _, tc := range cases {
		err := tc.w.Validate()
		if tc.ok && err != nil {
			t.Errorf("%s: Validate() = %v, want nil", tc.name, err)
		}
		if !tc.ok && !errors.Is(err, ErrInvalidScheduleWindow) {
			t.Errorf("%s: Validate() = %v, want ErrInvalidScheduleWindow", tc.name, err)
		}
	}
}

func TestLiveOriginValidate(t *testing.T) {
	const secret = "s3cr3t-token"
	cases := []struct {
		name   string
		origin LiveOrigin
		ok     bool
	}{
		{"https", LiveOrigin{URL: "https://origin.example/live/feed.m3u8"}, true},
		{"http with port and query", LiveOrigin{URL: "http://10.0.0.5:5004/auto/v7?t=" + secret}, true},
		{"uppercase scheme", LiveOrigin{URL: "HTTPS://origin.example/feed"}, true},
		{"bearer header", LiveOrigin{URL: "https://origin.example/f", AuthHeader: "Authorization", AuthValue: "Bearer " + secret}, true},
		{"custom header with tab", LiveOrigin{URL: "https://origin.example/f", AuthHeader: "X-Api-Key", AuthValue: "a\tb" + secret}, true},
		{"empty", LiveOrigin{}, false},
		{"relative", LiveOrigin{URL: "/feed/" + secret}, false},
		{"rtsp", LiveOrigin{URL: "rtsp://origin.example/" + secret}, false},
		{"file", LiveOrigin{URL: "file:///etc/" + secret}, false},
		{"no host", LiveOrigin{URL: "https:///" + secret}, false},
		{"port only", LiveOrigin{URL: "https://:443/" + secret}, false},
		{"userinfo", LiveOrigin{URL: "https://user:" + secret + "@origin.example/f"}, false},
		{"unparsable", LiveOrigin{URL: "https://origin.example/%zz" + secret}, false},
		{"header without value", LiveOrigin{URL: "https://origin.example/f", AuthHeader: "Authorization"}, false},
		{"value without header", LiveOrigin{URL: "https://origin.example/f", AuthValue: secret}, false},
		{"header with space", LiveOrigin{URL: "https://origin.example/f", AuthHeader: "Auth Header", AuthValue: secret}, false},
		{"header with colon", LiveOrigin{URL: "https://origin.example/f", AuthHeader: "Authorization:", AuthValue: secret}, false},
		{"value with CRLF", LiveOrigin{URL: "https://origin.example/f", AuthHeader: "Authorization", AuthValue: secret + "\r\nX-Evil: 1"}, false},
		{"value with NUL", LiveOrigin{URL: "https://origin.example/f", AuthHeader: "Authorization", AuthValue: secret + "\x00"}, false},
	}
	for _, tc := range cases {
		err := tc.origin.Validate()
		if tc.ok {
			if err != nil {
				t.Errorf("%s: Validate() = %v, want nil", tc.name, err)
			}
			continue
		}
		if !errors.Is(err, ErrInvalidLiveOrigin) {
			t.Errorf("%s: Validate() = %v, want ErrInvalidLiveOrigin", tc.name, err)
			continue
		}
		msg := err.Error()
		if strings.Contains(msg, secret) || (tc.origin.URL != "" && strings.Contains(msg, tc.origin.URL)) {
			t.Errorf("%s: error %q leaks the origin", tc.name, msg)
		}
	}
}

func TestLiveOriginFormatRedacts(t *testing.T) {
	const url, secret = "https://origin.example/live/user/pass/7.ts", "Bearer s3cr3t"
	origins := []LiveOrigin{
		{URL: url},
		{URL: url, AuthHeader: "Authorization", AuthValue: secret},
	}
	for _, o := range origins {
		for _, verb := range []string{"%v", "%+v", "%s", "%#v", "%q"} {
			got := fmt.Sprintf(verb, o)
			if strings.Contains(got, url) || strings.Contains(got, "s3cr3t") || strings.Contains(got, "pass") {
				t.Errorf("Sprintf(%s) = %q leaks the origin", verb, got)
			}
		}
		if wrapped := fmt.Sprintf("%+v", struct{ O LiveOrigin }{o}); strings.Contains(wrapped, url) {
			t.Errorf("nested format %q leaks the origin", wrapped)
		}
	}
	if got := origins[1].String(); !strings.Contains(got, `"Authorization"`) {
		t.Errorf("String() = %q, want the header name kept for debugging", got)
	}
}

// TestExportedIdentifiersCarryNoDomainWords keeps the SDK on the ADR-0244
// vocabulary firewall: no exported type, function, method, constant,
// variable, field or interface method names a domain concept.
func TestExportedIdentifiersCarryNoDomainWords(t *testing.T) {
	banned := []string{"channel", "programme", "program", "show", "episode", "epg", "iptv", "guide"}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var names []string
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		names = append(names, exportedDeclNames(file)...)
	}
	if !slices.Contains(names, "LiveSourceProvider") || !slices.Contains(names, "SourceKey") {
		t.Fatalf("identifier scan missed the live source seam: %d names", len(names))
	}
	for _, name := range names {
		lower := strings.ToLower(name)
		for _, word := range banned {
			if strings.Contains(lower, word) {
				t.Errorf("exported identifier %s contains domain word %q", name, word)
			}
		}
	}
}

// exportedDeclNames lists the exported names a file declares, including
// struct fields and interface methods.
func exportedDeclNames(file *ast.File) []string {
	var names []string
	add := func(ids []*ast.Ident) {
		for _, id := range ids {
			if id.IsExported() {
				names = append(names, id.Name)
			}
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			add([]*ast.Ident{n.Name})
		case *ast.TypeSpec:
			add([]*ast.Ident{n.Name})
		case *ast.ValueSpec:
			add(n.Names)
		case *ast.Field:
			add(n.Names)
		}
		return true
	})
	return names
}
