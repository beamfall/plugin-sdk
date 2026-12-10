package sdk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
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
		origin: map[string]LiveOrigin{"loc-1": {URL: "https://origin.example/feed.ts", Headers: []OriginHeader{{"User-Agent", "test"}}}},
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
		{"six hours back plus fourteen days", ScheduleWindow{From: from, To: from.Add(14*24*time.Hour + 6*time.Hour)}, true},
		{"over max", ScheduleWindow{From: from, To: from.Add(MaxScheduleWindow + time.Nanosecond)}, false},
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

func TestLiveSourceValidate(t *testing.T) {
	const locator = "opaque-handle"
	cases := []struct {
		name string
		src  LiveSource
		ok   bool
	}{
		{"minimal", LiveSource{Key: "k", Locator: "l"}, true},
		{"missing locator", LiveSource{Key: "k"}, false},
		{"origin URL locator", LiveSource{Key: "k", Locator: "http://tuner.lan/stream/4"}, false},
		{"credential locator", LiveSource{Key: "k", Locator: "user:pass@tuner"}, false},
		{"spaced locator", LiveSource{Key: "k", Locator: "a b"}, false},
		{"locator at max", LiveSource{Key: "k", Locator: strings.Repeat("l", MaxLocatorBytes)}, true},
		{"locator over max", LiveSource{Key: "k", Locator: locator + strings.Repeat("l", MaxLocatorBytes)}, false},
		{"bad key", LiveSource{Key: "a b", Locator: locator}, false},
		{"empty key", LiveSource{Locator: locator}, false},
	}
	for _, tc := range cases {
		err := tc.src.Validate()
		if tc.ok {
			if err != nil {
				t.Errorf("%s: Validate() = %v, want nil", tc.name, err)
			}
			continue
		}
		if !errors.Is(err, ErrInvalidLiveSource) {
			t.Errorf("%s: Validate() = %v, want ErrInvalidLiveSource", tc.name, err)
		} else if strings.Contains(err.Error(), locator) {
			t.Errorf("%s: error %q leaks the locator", tc.name, err)
		}
	}
}

func TestLiveOriginValidate(t *testing.T) {
	const secret = "s3cr3t-token"
	const binding = "0123456789abcdefABCDEF"
	const u = "https://origin.example/f"
	hdr := func(name, value string) []OriginHeader { return []OriginHeader{{Name: name, Value: value}} }
	tooMany := make([]OriginHeader, MaxOriginHeaders+1)
	for i := range tooMany {
		tooMany[i] = OriginHeader{Name: fmt.Sprintf("X-H%d", i), Value: secret}
	}
	cases := []struct {
		name   string
		origin LiveOrigin
		ok     bool
	}{
		{"https", LiveOrigin{URL: "https://origin.example/live/feed.m3u8"}, true},
		{"http with port and query", LiveOrigin{URL: "http://10.0.0.5:5004/auto/v7?t=" + secret}, true},
		{"uppercase scheme", LiveOrigin{URL: "HTTPS://origin.example/feed"}, true},
		{"ipv6 host", LiveOrigin{URL: "http://[::1]:8080/feed"}, true},
		{"bearer header", LiveOrigin{URL: u, Headers: hdr("Authorization", "Bearer "+secret)}, true},
		{"client headers", LiveOrigin{URL: u, Headers: []OriginHeader{{"User-Agent", "VLC/3.0"}, {"Referer", "https://portal.example/"}}}, true},
		{"value with tab", LiveOrigin{URL: u, Headers: hdr("X-Api-Key", "a\tb"+secret)}, true},
		{"empty value", LiveOrigin{URL: u, Headers: hdr("X-Empty", "")}, true},
		{"headers at max", LiveOrigin{URL: u, Headers: tooMany[:MaxOriginHeaders]}, true},
		{"bound peer", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1"}, true},
		{"bound peer query", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?profile=heavy", Headers: hdr("User-Agent", "Beamfall")}, true},
		{"empty", LiveOrigin{}, false},
		{"ambiguous route", LiveOrigin{URL: u, PeerBindingID: binding, RequestTarget: "/auto/v7.1"}, false},
		{"bound missing ID", LiveOrigin{RequestTarget: "/auto/v7.1"}, false},
		{"bound missing target", LiveOrigin{PeerBindingID: binding}, false},
		{"short binding ID", LiveOrigin{PeerBindingID: "too-short", RequestTarget: "/auto/v7.1"}, false},
		{"binding punctuation", LiveOrigin{PeerBindingID: "0123456789abcdefABC!EF", RequestTarget: "/auto/v7.1"}, false},
		{"network path", LiveOrigin{PeerBindingID: binding, RequestTarget: "//attacker.example/stream"}, false},
		{"absolute target", LiveOrigin{PeerBindingID: binding, RequestTarget: "http://attacker.example/stream"}, false},
		{"target fragment", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1#other"}, false},
		{"target backslash", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto\\peer"}, false},
		{"encoded slash", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto%2fv7.1"}, false},
		{"encoded backslash", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto%5cv7.1"}, false},
		{"encoded dot segment", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/%2e%2e/admin"}, false},
		{"nested encoded traversal", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/%252e%252e/admin"}, false},
		{"nested encoded slash", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto%252fv7.1"}, false},
		{"encoded control", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?x=%0d"}, false},
		{"malformed percent", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/%zz"}, false},
		{"encoded invalid UTF-8 path", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/%ff"}, false},
		{"encoded invalid UTF-8 query", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?name=%ff"}, false},
		{"query access token", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?access_token=" + secret}, false},
		{"query client secret", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?clientSecret=" + secret}, false},
		{"query API key", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?x-api-key=" + secret}, false},
		{"TVHeadend query ticket", LiveOrigin{PeerBindingID: binding, RequestTarget: "/stream/channel/42?ticket=" + secret}, false},
		{"query session ID", LiveOrigin{PeerBindingID: binding, RequestTarget: "/stream/channel/42?sessionId=" + secret}, false},
		{"query JWT", LiveOrigin{PeerBindingID: binding, RequestTarget: "/stream/channel/42?jwt=" + secret}, false},
		{"query short signature", LiveOrigin{PeerBindingID: binding, RequestTarget: "/stream/channel/42?sig=" + secret}, false},
		{"query short password", LiveOrigin{PeerBindingID: binding, RequestTarget: "/stream/channel/42?pwd=" + secret}, false},
		{"path ticket carrier", LiveOrigin{PeerBindingID: binding, RequestTarget: "/stream/ticket/" + secret}, false},
		{"path session carrier", LiveOrigin{PeerBindingID: binding, RequestTarget: "/stream/session/" + secret}, false},
		{"benign query fragment", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?monkey=one&tokenizer=two"}, true},
		{"query compact access token", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?accesstoken=" + secret}, false},
		{"query upper access token", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?ACCESSTOKEN=" + secret}, false},
		{"query client secret", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?clientsecret=" + secret}, false},
		{"encoded C1 control in path", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/%C2%85v7.1"}, false},
		{"encoded C1 control in query value", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/v7.1?q=%C2%85"}, false},
		{"literal non-ASCII path", LiveOrigin{PeerBindingID: binding, RequestTarget: "/" + strings.Repeat("\u00e9", 700)}, false},
		{"literal character Go would re-escape", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/{v7.1}"}, false},
		{"percent-encoded non-ASCII path", LiveOrigin{PeerBindingID: binding, RequestTarget: "/auto/%C3%A9"}, true},
		{"benign expanded fragments", LiveOrigin{PeerBindingID: binding, RequestTarget: "/tickets/sessionize?jwidth=one&signal=two&pwdless=three"}, true},
		{"relative", LiveOrigin{URL: "/feed/" + secret}, false},
		{"rtsp", LiveOrigin{URL: "rtsp://origin.example/" + secret}, false},
		{"file", LiveOrigin{URL: "file:///etc/" + secret}, false},
		{"no host", LiveOrigin{URL: "https:///" + secret}, false},
		{"port only", LiveOrigin{URL: "https://:443/" + secret}, false},
		{"userinfo", LiveOrigin{URL: "https://user:" + secret + "@origin.example/f"}, false},
		{"unparsable", LiveOrigin{URL: "https://origin.example/%zz" + secret}, false},
		{"too many headers", LiveOrigin{URL: u, Headers: tooMany}, false},
		{"empty name", LiveOrigin{URL: u, Headers: hdr("", secret)}, false},
		{"name with space", LiveOrigin{URL: u, Headers: hdr("Auth Header", secret)}, false},
		{"name with colon", LiveOrigin{URL: u, Headers: hdr("Authorization:", secret)}, false},
		{"value with CRLF", LiveOrigin{URL: u, Headers: hdr("Authorization", secret+"\r\nX-Evil: 1")}, false},
		{"value with LF", LiveOrigin{URL: u, Headers: hdr("Authorization", secret+"\n")}, false},
		{"value with NUL", LiveOrigin{URL: u, Headers: hdr("Authorization", secret+"\x00")}, false},
		{"value with DEL", LiveOrigin{URL: u, Headers: hdr("Authorization", secret+"\x7f")}, false},
	}
	for _, name := range []string{"Host", "content-length", "Transfer-Encoding", "CONNECTION", "Upgrade", "TE", "Trailer", "Keep-Alive", "Proxy-Authorization", "proxy-connection"} {
		cases = append(cases, struct {
			name   string
			origin LiveOrigin
			ok     bool
		}{"denied " + name, LiveOrigin{URL: u, Headers: hdr(name, secret)}, false})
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
		if strings.Contains(msg, secret) ||
			(tc.origin.URL != "" && strings.Contains(msg, tc.origin.URL)) ||
			(tc.origin.PeerBindingID != "" && strings.Contains(msg, tc.origin.PeerBindingID)) ||
			(tc.origin.RequestTarget != "" && strings.Contains(msg, tc.origin.RequestTarget)) {
			t.Errorf("%s: error %q leaks the origin", tc.name, msg)
		}
	}
}

func TestLiveOriginFormatRedacts(t *testing.T) {
	const url = "https://origin.example/live/user/pass/7.ts"
	leaks := func(s string) bool {
		return strings.Contains(s, url) || strings.Contains(s, "s3cr3t") || strings.Contains(s, "pass") || strings.Contains(s, "VLC")
	}
	origins := []LiveOrigin{
		{URL: url},
		{URL: url, Headers: []OriginHeader{{"Authorization", "Bearer s3cr3t"}, {"User-Agent", "VLC/3.0"}}},
		{PeerBindingID: "0123456789abcdefABCDEF", RequestTarget: "/private/pass/7.ts", Headers: []OriginHeader{{"Authorization", "Bearer s3cr3t"}}},
	}
	type holder struct {
		Origin LiveOrigin
		Ptr    *LiveOrigin
	}
	for _, o := range origins {
		var outputs []string
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d", "%T %v", "%10.3s", "%-v"} {
			outputs = append(outputs, fmt.Sprintf(verb, o), fmt.Sprintf(verb, &o))
		}
		h := holder{Origin: o, Ptr: &o}
		outputs = append(outputs,
			fmt.Sprintf("%+v", h), fmt.Sprintf("%#v", h), fmt.Sprintf("%v", []LiveOrigin{o}),
			fmt.Sprintf("%v", o.Headers), fmt.Sprintf("%+v", o.Headers), fmt.Sprint(o), fmt.Sprintln(o))
		for _, v := range []any{o, &o, h, o.Headers} {
			data, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("json.Marshal: %v", err)
			}
			outputs = append(outputs, string(data))
		}
		var buf bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&buf, nil))
		logger.Info("tune", "origin", o, "ptr", &o, "holder", h)
		logger.Info("tune", slog.Any("origin", o))
		slog.New(slog.NewTextHandler(&buf, nil)).Info("tune", "origin", o, "holder", h)
		outputs = append(outputs, buf.String())
		for _, out := range outputs {
			if leaks(out) {
				t.Errorf("formatted origin leaks: %s", out)
			}
		}
	}
	if got := origins[1].String(); !strings.Contains(got, `"Authorization"`) || !strings.Contains(got, `"User-Agent"`) {
		t.Errorf("String() = %q, want header names kept for debugging", got)
	}
	data, _ := json.Marshal(origins[1])
	if want := `{"URL":"[redacted]","Headers":[{"Name":"Authorization","Value":"[redacted]"},{"Name":"User-Agent","Value":"[redacted]"}]}`; string(data) != want {
		t.Errorf("json = %s, want %s", data, want)
	}
	data, _ = json.Marshal(origins[2])
	if want := `{"PeerBindingID":"[redacted]","RequestTarget":"[redacted]","Headers":[{"Name":"Authorization","Value":"[redacted]"}]}`; string(data) != want {
		t.Errorf("bound json = %s, want %s", data, want)
	}
}

func TestValidPeerBindingID(t *testing.T) {
	cases := map[string]bool{
		"0123456789abcdefABCDEF":                     true,
		strings.Repeat("x", MaxPeerBindingIDBytes):   true,
		strings.Repeat("x", MinPeerBindingIDBytes-1): false,
		strings.Repeat("x", MaxPeerBindingIDBytes+1): false,
		"0123456789abcdefABC EF":                     false,
		"0123456789abcdefABC/EF":                     false,
		"０１２３４５６７８９abcdefABCDEF":                     false,
	}
	for id, want := range cases {
		if got := ValidPeerBindingID(id); got != want {
			t.Errorf("ValidPeerBindingID(%q) = %v, want %v", id, got, want)
		}
	}
}

func FuzzValidLiveRequestTarget(f *testing.F) {
	for _, seed := range []string{
		"/auto/v7.1",
		"//attacker.example/stream",
		"/auto/%2e%2e/admin",
		"/auto/v7.1?access_token=secret",
		"/auto/v7.1?monkey=one",
		"/bad/%zz",
		"/bad/\x00",
		"/bad/\xff",
		"/auto/%C2%85",
		"/\u00e9",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, target string) {
		if !ValidLiveRequestTarget(target) {
			return
		}
		// Independent invariants every accepted target must hold.
		if len(target) > MaxLiveRequestTargetBytes {
			t.Fatalf("accepted %d-byte target over the limit", len(target))
		}
		for i := range len(target) {
			if target[i] <= ' ' || target[i] >= 0x7f {
				t.Fatalf("accepted target %q carries a non-wire byte", target)
			}
		}
		u, err := url.ParseRequestURI(target)
		if err != nil || u.RequestURI() != target {
			t.Fatalf("accepted target %q is not sent as written", target)
		}
		path, err := url.PathUnescape(u.EscapedPath())
		if err != nil {
			t.Fatalf("accepted target %q has an undecodable path", target)
		}
		for _, segment := range strings.Split(path, "/") {
			if segment == "." || segment == ".." {
				t.Fatalf("accepted target %q carries a dot segment", target)
			}
		}
		for _, r := range path {
			if unicode.IsControl(r) {
				t.Fatalf("accepted target %q decodes to a control character", target)
			}
		}
	})
}

// TestExportedIdentifiersCarryNoDomainWords keeps the SDK on the ADR-0244
// vocabulary firewall: no exported type, function, method, constant,
// variable, field or interface method names a domain concept.
func TestExportedIdentifiersCarryNoDomainWords(t *testing.T) {
	banned := []string{"channel", "programme", "program", "show", "episode", "epg", "iptv", "guide", "xmltv", "m3u", "xtream"}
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

func TestValidLiveSourceLocator(t *testing.T) {
	cases := []struct {
		name    string
		locator string
		ok      bool
	}{
		{"opaque", "loc-1", true},
		{"unicode printable", "chaîne-7", true},
		{"at max", strings.Repeat("x", MaxLocatorBytes), true},
		{"empty", "", false},
		{"over max", strings.Repeat("x", MaxLocatorBytes+1), false},
		{"origin URL", "http://tuner.lan/stream/4", false},
		{"scheme separator", "a://b", false},
		{"credential", "user:pass@tuner", false},
		{"bare at", "@", false},
		{"space", "a b", false},
		{"tab", "a\tb", false},
		{"control char", "a\x00", false},
		{"invalid UTF-8", "a\xffb", false},
		{"non-printable rune", "a\u200bb", false},
	}
	for _, tc := range cases {
		if got := ValidLiveSourceLocator(tc.locator); got != tc.ok {
			t.Errorf("%s: ValidLiveSourceLocator = %v, want %v", tc.name, got, tc.ok)
		}
	}
}
