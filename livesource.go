package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// The live source seam (ADR-0244).
//
// A Live Source is one tunable linear feed, a lineup is a Library's ordered
// set of Live Sources, and a Schedule Slot is one timed entry on a Live
// Source. A plugin that lists FeatureLiveSource in Bundle.FeatureEligibility
// supplies a LiveSourceProvider, a first-party compiled hook like
// FilenameParser and MatchScorer. Core stores the lineup and a rolling window
// of Schedule Slots, projects each Live Source as a file-less live Media, and
// asks the provider to resolve a Live Source's locator to an origin only when
// a viewer tunes in. Core never stores an origin URL or a credential.
//
// How core obtains the provider instance for a Library stays in core, as the
// importer SourceResolver does. The data types here match core's
// internal/livesource model field for field so core can alias them.
//
// LiveSourceProvider stays fixed. A later optional provider capability is a
// separate interface that core discovers with a type assertion, as
// ContextFilenameParser extends FilenameParser, so existing providers keep
// compiling.

// Host bounds for live source data. Core refuses a whole lineup that breaks
// the key, locator or size bounds, and repairs schedule data that breaks the
// slot bounds by dropping or clipping slots (ADR-0244 D3).
const (
	// MaxLiveSourceKeyBytes caps a LiveSource.Key.
	MaxLiveSourceKeyBytes = 128
	// MaxLocatorBytes caps a LiveSource.Locator.
	MaxLocatorBytes = 1024
	// MaxLineupSources caps the Live Sources in one lineup.
	MaxLineupSources = 5000
	// MaxSlotsPerLiveSource caps the Schedule Slots core keeps per Live
	// Source in one window.
	MaxSlotsPerLiveSource = 2000
	// MaxScheduleWindow is the longest ScheduleWindow core keeps or asks
	// for: 6 hours back plus 14 days ahead.
	MaxScheduleWindow = 14*24*time.Hour + 6*time.Hour
	// MaxOriginHeaders caps LiveOrigin.Headers.
	MaxOriginHeaders = 16
	// MinPeerBindingIDBytes is the shortest opaque host-issued peer-binding
	// identifier. Twenty-two base64url characters can carry 128 random bits.
	MinPeerBindingIDBytes = 22
	// MaxPeerBindingIDBytes caps a LiveOrigin.PeerBindingID.
	MaxPeerBindingIDBytes = 128
	// MaxLiveRequestTargetBytes caps a LiveOrigin.RequestTarget.
	MaxLiveRequestTargetBytes = 2048
)

var (
	// ErrInvalidLiveSource reports a LiveSource whose key or locator breaks
	// the host bounds.
	ErrInvalidLiveSource = errors.New("sdk: invalid live source")
	// ErrInvalidScheduleWindow reports a window that is empty, reversed or
	// longer than MaxScheduleWindow.
	ErrInvalidScheduleWindow = errors.New("sdk: invalid schedule window")
	// ErrInvalidLiveOrigin reports a LiveOrigin that core cannot open. Errors
	// wrapping it never contain the origin URL or a header value.
	ErrInvalidLiveOrigin = errors.New("sdk: invalid live origin")
	// ErrUnknownLocator is what Resolve returns, possibly wrapped, when the
	// locator no longer names a Live Source the provider can open. Core then
	// refuses the tune and refreshes the lineup rather than retrying.
	ErrUnknownLocator = errors.New("sdk: unknown live source locator")
)

// LiveSourceProvider supplies one Library's live data. Each method must honour
// ctx and return its cancellation error promptly. Core treats every value as
// untrusted and normalizes it before storing (see the host bounds above).
type LiveSourceProvider interface {
	// Lineup returns every Live Source the Library offers. Order does not
	// matter: core orders the lineup by display number, then title, then
	// key. Every entry must pass LiveSource.Validate and keys must be
	// unique; core refuses the whole lineup otherwise, so an ingest never
	// stores part of one.
	Lineup(ctx context.Context) ([]LiveSource, error)
	// Schedule returns the Schedule Slots that overlap window for the Live
	// Sources in the current lineup. Core drops slots with no duration or
	// an unknown SourceKey, clips slots to the window and lets a later start
	// truncate an overlapping earlier slot, so one bad entry never blanks
	// the schedule.
	Schedule(ctx context.Context, window ScheduleWindow) ([]ScheduleSlot, error)
	// Resolve turns a LiveSource.Locator into the origin core opens at tune
	// time. It returns ErrUnknownLocator, possibly wrapped, for a locator
	// it no longer recognizes. Its error text must never contain the
	// origin URL, a header value or a credential: core logs errors, and a
	// LiveOrigin is redacted only while it stays a LiveOrigin. Core
	// validates the result with LiveOrigin.Validate, opens it through its
	// egress gate, and keeps it only for the life of the tune.
	Resolve(ctx context.Context, locator string) (LiveOrigin, error)
}

// LiveSource is one Live Source in a lineup.
type LiveSource struct {
	// Key is the provider's stable identity for the Live Source within the
	// Library. It must stay the same across refreshes so Schedule Slots
	// and viewer state stay attached; see ValidLiveSourceKey.
	Key string
	// Number is the display number shown beside the title ("7", "2.1").
	// Core orders lineups by it naturally, so "2" < "2.1" < "10"; empty
	// numbers sort last.
	Number string
	// Title is the display name of the Live Source.
	Title string
	// ArtworkRef is the address of the Live Source's artwork image, fetched
	// by the host through its own egress limits. Empty means none.
	ArtworkRef string
	// Locator is the provider's opaque handle for the feed, passed back to
	// Resolve at tune time. It must be non-empty printable UTF-8 of at most
	// MaxLocatorBytes with no spaces, and must not be an origin URL or carry a
	// credential: a value containing "://" or "@" is refused. Core stores it,
	// so anything secret stays in the plugin's secure store and is added only
	// by Resolve.
	Locator string
	// MaxTunes is the number of viewers the origin allows at once across
	// the Library; 0 means no limit. Core refuses a tune over the limit
	// with a typed refusal.
	MaxTunes int
}

// Validate returns ErrInvalidLiveSource, wrapped with a reason, when Key fails
// ValidLiveSourceKey or Locator fails ValidLiveSourceLocator, checking the key
// first as core does. The error names the key but never the locator.
func (s LiveSource) Validate() error {
	if !ValidLiveSourceKey(s.Key) {
		return fmt.Errorf("%w: invalid key %q", ErrInvalidLiveSource, s.Key)
	}
	if !ValidLiveSourceLocator(s.Locator) {
		return fmt.Errorf("%w: invalid locator (key %q)", ErrInvalidLiveSource, s.Key)
	}
	return nil
}

// ScheduleSlot is one Schedule Slot on a Live Source: what airs on it from
// Start until End. Slots are schedule rows, not Media.
type ScheduleSlot struct {
	// SourceKey is the LiveSource.Key the slot belongs to.
	SourceKey string
	// Start is when the slot begins.
	Start time.Time
	// End is when the slot ends, exclusive. A slot whose End is not after
	// Start is dropped.
	End time.Time
	// Title, Subtitle and Summary are display text.
	Title    string
	Subtitle string
	Summary  string
	// Tags are free-form plugin labels for the slot; core trims them,
	// removes duplicates and keeps the first 16.
	Tags []string
	// ArtworkRef is the address of the slot's artwork image, fetched by the
	// host through its own egress limits. Empty means none.
	ArtworkRef string
	// Rating is the slot's content rating. When the bundle declares a
	// CertificationScale, use one of its values so a managed profile's
	// ceiling applies: core then returns a slot above the ceiling withheld,
	// with its time span but no text or artwork.
	Rating string
}

// ScheduleWindow is the half-open span [From, To) that core keeps Schedule
// Slots for and asks a provider to fill.
type ScheduleWindow struct {
	From time.Time
	To   time.Time
}

// Validate returns ErrInvalidScheduleWindow unless To is after From and the
// window is at most MaxScheduleWindow long.
func (w ScheduleWindow) Validate() error {
	if !w.To.After(w.From) || w.To.Sub(w.From) > MaxScheduleWindow {
		return ErrInvalidScheduleWindow
	}
	return nil
}

// redacted replaces every secret in a formatted LiveOrigin or OriginHeader.
const redacted = "[redacted]"

// LiveOrigin is what Resolve returns: the origin core opens for one tune.
// The URL and every header value are secret. Core never stores, logs or
// returns them to a client. A LiveOrigin redacts them itself under every fmt
// verb, encoding/json and log/slog, including as an exported field of another
// struct. Go cannot call methods through an unexported struct field, so a
// LiveOrigin held in one is printed raw by fmt: keep origins in local
// variables or exported fields.
type LiveOrigin struct {
	// URL is the absolute http or https address of the feed. It must not
	// carry user information; send credentials in a header. URL is mutually
	// exclusive with PeerBindingID and RequestTarget.
	URL string
	// PeerBindingID is an opaque identifier Core issued while enrolling a
	// LAN peer. It is a reference, never an authorization credential. The SDK
	// validates only its shape; Core must require an unguessable, resolvable ID
	// issued in the calling server, plugin, Library and device scope. A bound
	// origin sets PeerBindingID and RequestTarget and leaves URL empty.
	PeerBindingID string
	// RequestTarget is the origin-form HTTP target Core sends only after the
	// actual stream connection satisfies PeerBindingID and the target matches
	// that binding's host-owned method/path/query policy. It cannot select a
	// scheme, authority, address, port, interface, redirect or proxy.
	RequestTarget string
	// Headers are request headers core sends to the origin, in order, such
	// as Authorization, User-Agent or Referer. At most MaxOriginHeaders.
	Headers []OriginHeader
}

// OriginHeader is one request header core sends to a live origin. Its Value
// is secret and is redacted the same way a LiveOrigin is.
type OriginHeader struct {
	// Name is an HTTP header-name token. Hop-by-hop and framing headers
	// (Host, Content-Length, Transfer-Encoding, Connection, Upgrade, TE,
	// Trailer, Keep-Alive and any Proxy-*) are refused.
	Name string
	// Value may be empty and may not hold a control character other than
	// horizontal tab.
	Value string
}

// deniedOriginHeaders are the lower-case header names core sets itself or
// that would change request framing or routing.
var deniedOriginHeaders = []string{
	"host", "content-length", "transfer-encoding", "connection",
	"upgrade", "te", "trailer", "keep-alive",
}

// Validate reports whether core can open o. An origin selects exactly one
// route: an absolute HTTP(S) URL, or a valid PeerBindingID plus RequestTarget.
// There may be at most MaxOriginHeaders headers; each Name must be a
// header-name token that is not refused (see OriginHeader.Name), and each
// Value must be free of control characters other than tab. Errors wrap
// ErrInvalidLiveOrigin, identify a header by its position, and never contain
// the URL, peer-binding identifier, request target or a header value.
func (o LiveOrigin) Validate() error {
	bound := o.PeerBindingID != "" || o.RequestTarget != ""
	if o.URL != "" && bound {
		return invalidLiveOrigin("origin route is ambiguous")
	}
	if bound {
		if !ValidPeerBindingID(o.PeerBindingID) || !ValidLiveRequestTarget(o.RequestTarget) {
			return invalidLiveOrigin("bound origin is invalid")
		}
	} else {
		u, err := url.Parse(o.URL)
		switch {
		case err != nil:
			return invalidLiveOrigin("unparsable URL")
		case u.Scheme != "http" && u.Scheme != "https":
			return invalidLiveOrigin("URL scheme is not http or https")
		case u.Hostname() == "":
			return invalidLiveOrigin("URL has no host")
		case u.User != nil:
			return invalidLiveOrigin("URL carries user information")
		}
	}
	if len(o.Headers) > MaxOriginHeaders {
		return invalidLiveOrigin(fmt.Sprintf("more than %d headers", MaxOriginHeaders))
	}
	for i, h := range o.Headers {
		lower := strings.ToLower(h.Name)
		switch {
		case !isHeaderToken(h.Name):
			return invalidLiveOrigin(fmt.Sprintf("header %d name is not a header-name token", i))
		case strings.HasPrefix(lower, "proxy-") || slices.Contains(deniedOriginHeaders, lower):
			return invalidLiveOrigin(fmt.Sprintf("header %d name is reserved for core", i))
		case strings.ContainsFunc(h.Value, isHeaderValueControl):
			return invalidLiveOrigin(fmt.Sprintf("header %d value has a control character", i))
		}
	}
	return nil
}

// String describes o with the URL and header values redacted. Header names
// are kept for debugging.
func (o LiveOrigin) String() string {
	var b strings.Builder
	b.WriteString("sdk.LiveOrigin{")
	wrote := false
	if o.URL != "" {
		b.WriteString("URL: " + redacted)
		wrote = true
	}
	if o.PeerBindingID != "" {
		if wrote {
			b.WriteString(", ")
		}
		b.WriteString("PeerBindingID: " + redacted)
		wrote = true
	}
	if o.RequestTarget != "" {
		if wrote {
			b.WriteString(", ")
		}
		b.WriteString("RequestTarget: " + redacted)
		wrote = true
	}
	if len(o.Headers) > 0 {
		if wrote {
			b.WriteString(", ")
		}
		b.WriteString("Headers: [")
		for i, h := range o.Headers {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(h.String())
		}
		b.WriteString("]")
	}
	b.WriteString("}")
	return b.String()
}

// Format writes String for every fmt verb and flag, so no verb (%v, %+v,
// %#v, %s, %q, %x, %d, ...) can print the URL or a header value.
func (o LiveOrigin) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(o.String())) }

// MarshalJSON encodes o with the URL and header values redacted.
func (o LiveOrigin) MarshalJSON() ([]byte, error) {
	headers := o.Headers
	if headers == nil {
		headers = []OriginHeader{}
	}
	return json.Marshal(struct {
		URL           string `json:",omitempty"`
		PeerBindingID string `json:",omitempty"`
		RequestTarget string `json:",omitempty"`
		Headers       []OriginHeader
	}{redactedIfSet(o.URL), redactedIfSet(o.PeerBindingID), redactedIfSet(o.RequestTarget), headers})
}

// LogValue logs o as a group with the URL and header values redacted.
func (o LiveOrigin) LogValue() slog.Value {
	names := make([]string, len(o.Headers))
	for i, h := range o.Headers {
		names[i] = h.Name
	}
	attrs := make([]slog.Attr, 0, 4)
	if o.URL != "" {
		attrs = append(attrs, slog.String("URL", redacted))
	}
	if o.PeerBindingID != "" {
		attrs = append(attrs, slog.String("PeerBindingID", redacted))
	}
	if o.RequestTarget != "" {
		attrs = append(attrs, slog.String("RequestTarget", redacted))
	}
	attrs = append(attrs, slog.Any("Headers", names))
	return slog.GroupValue(attrs...)
}

func redactedIfSet(value string) string {
	if value == "" {
		return ""
	}
	return redacted
}

// String describes h with its value redacted.
func (h OriginHeader) String() string { return fmt.Sprintf("%q: %s", h.Name, redacted) }

// Format writes String for every fmt verb and flag.
func (h OriginHeader) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(h.String())) }

// MarshalJSON encodes h with its value redacted.
func (h OriginHeader) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct{ Name, Value string }{h.Name, redacted})
}

// LogValue logs h as a group with its value redacted.
func (h OriginHeader) LogValue() slog.Value {
	return slog.GroupValue(slog.String("Name", h.Name), slog.String("Value", redacted))
}

// ValidLiveSourceKey reports whether key is a non-empty, valid UTF-8 token of
// at most MaxLiveSourceKeyBytes bytes with no space or non-printable rune.
func ValidLiveSourceKey(key string) bool {
	if key == "" || len(key) > MaxLiveSourceKeyBytes || !utf8.ValidString(key) {
		return false
	}
	for _, r := range key {
		if unicode.IsSpace(r) || !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// ValidLiveSourceLocator reports whether locator is a usable opaque handle,
// matching core: non-empty, at most MaxLocatorBytes of printable UTF-8 with no
// spaces, and not an origin URL. A value containing "://" or "@" is refused so
// an origin address or credential never reaches core storage.
func ValidLiveSourceLocator(locator string) bool {
	if locator == "" || len(locator) > MaxLocatorBytes || !utf8.ValidString(locator) {
		return false
	}
	if strings.Contains(locator, "://") || strings.Contains(locator, "@") {
		return false
	}
	for _, r := range locator {
		if !unicode.IsPrint(r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// ValidPeerBindingID reports whether id is a bounded opaque ASCII reference
// a host can issue for an enrolled peer. Possession of an ID never authorizes
// an open; Core binds it to the server, plugin, Library and enrolled device.
func ValidPeerBindingID(id string) bool {
	if len(id) < MinPeerBindingIDBytes || len(id) > MaxPeerBindingIDBytes {
		return false
	}
	for i := range len(id) {
		c := id[i]
		if ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') || c == '-' || c == '_' {
			continue
		}
		return false
	}
	return true
}

// ValidLiveRequestTarget reports whether target is a bounded origin-form HTTP
// request target that cannot choose network authority and does not use a
// recognized credential-carrier name. The target must be in wire form:
// printable ASCII, with anything else percent-encoded, exactly as the host
// will send it, so MaxLiveRequestTargetBytes bounds the bytes on the wire.
// Syntax cannot prove that an arbitrary
// value is not secret; Core must also enforce the binding's target policy.
func ValidLiveRequestTarget(target string) bool {
	if target == "" || len(target) > MaxLiveRequestTargetBytes || !utf8.ValidString(target) ||
		target[0] != '/' || strings.HasPrefix(target, "//") || strings.ContainsAny(target, "\\#") {
		return false
	}
	// The target must already be in wire form: printable ASCII only, so the
	// byte limit is the limit on what the host sends.
	for i := range len(target) {
		if target[i] <= ' ' || target[i] >= 0x7f {
			return false
		}
	}
	u, err := url.ParseRequestURI(target)
	if err != nil || u.IsAbs() || u.Host != "" || u.Fragment != "" || u.RequestURI() != target {
		return false
	}
	path, err := url.PathUnescape(u.EscapedPath())
	if err != nil || !validDecodedTargetComponent(path) || strings.ContainsAny(path, "\\") {
		return false
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." || sensitiveTargetName(segment) {
			return false
		}
	}
	if containsEncodedTargetEscape(target) {
		return false
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return false
	}
	for key, values := range query {
		if !validDecodedTargetComponent(key) {
			return false
		}
		for _, value := range values {
			if !validDecodedTargetComponent(value) {
				return false
			}
		}
		if sensitiveTargetName(key) {
			return false
		}
	}
	return true
}

// validDecodedTargetComponent reports whether a percent-decoded path, query
// key or query value is valid UTF-8 with no control character, so an encoded
// control such as %C2%85 is refused exactly like a literal one.
func validDecodedTargetComponent(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func containsEncodedTargetEscape(target string) bool {
	for i := 0; i+2 < len(target); i++ {
		if target[i] != '%' {
			continue
		}
		high, low := fromHex(target[i+1]), fromHex(target[i+2])
		if high < 0 || low < 0 {
			return true
		}
		decoded := byte(high<<4 | low)
		if decoded <= ' ' || decoded == 0x7f || decoded == '%' || decoded == '/' || decoded == '\\' {
			return true
		}
		i += 2
	}
	return false
}

func fromHex(c byte) int {
	switch {
	case '0' <= c && c <= '9':
		return int(c - '0')
	case 'a' <= c && c <= 'f':
		return int(c-'a') + 10
	case 'A' <= c && c <= 'F':
		return int(c-'A') + 10
	default:
		return -1
	}
}

func sensitiveTargetName(name string) bool {
	name = norm.NFKC.String(name)
	var normalized strings.Builder
	var previous rune
	for i, r := range name {
		if i > 0 && (unicode.IsLower(previous) || unicode.IsDigit(previous)) && unicode.IsUpper(r) {
			normalized.WriteByte(' ')
		}
		normalized.WriteRune(unicode.ToLower(r))
		previous = r
	}
	parts := strings.FieldsFunc(normalized.String(), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	for _, part := range parts {
		switch part {
		case "auth", "authorization", "credential", "credentials", "jwt", "key", "pass", "password", "pwd", "secret", "session", "sig", "signature", "ticket", "token":
			return true
		}
	}
	// Compound names are matched on their compact form too, so the result
	// does not depend on capitalization or separators: accessToken,
	// access_token, accesstoken and ACCESSTOKEN all match. Only credential
	// suffixes count, so benign names such as tokenizer still pass.
	compact := strings.Join(parts, "")
	switch compact {
	case "apikey", "accesskey", "authkey", "xapikey", "secretkey", "privatekey", "sessionkey", "sessionid":
		return true
	}
	for _, suffix := range []string{"token", "tokens", "secret", "password", "passwd", "signature", "ticket", "credential", "credentials", "jwt"} {
		if strings.HasSuffix(compact, suffix) {
			return true
		}
	}
	return false
}

func invalidLiveOrigin(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalidLiveOrigin, reason)
}

// isHeaderToken reports whether s is a non-empty RFC 9110 field-name token.
func isHeaderToken(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') ||
			strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0 {
			continue
		}
		return false
	}
	return true
}

// isHeaderValueControl reports a rune a header value may not carry: any
// control character except horizontal tab.
func isHeaderValueControl(r rune) bool {
	return r != '\t' && unicode.IsControl(r)
}
