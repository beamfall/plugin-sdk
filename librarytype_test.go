package sdk

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func feedType() LibraryTypeSpec {
	return LibraryTypeSpec{
		ID:          "podcasts",
		DisplayName: L("Podcasts"),
		Description: L("Shows you follow by feed. New episodes download on their own."),
		Icon:        "mic",
		Group:       LibraryGroupRemote,
		Setup: LibrarySetupSpec{
			Kind:        LibrarySetupFeed,
			Folders:     LibraryFolderRange{Min: 1, Max: 1},
			FolderLabel: L("Save episodes in"),
			Fields: []LibrarySetupField{
				{Name: "feeds", Type: SetupFieldURLList, Label: L("Feed addresses"), MaxItems: 50},
			},
		},
	}
}

func providerType() LibraryTypeSpec {
	return LibraryTypeSpec{
		ID:          "live",
		DisplayName: L("Live TV"),
		Description: L("Channels and a guide from your provider."),
		Icon:        "broadcast",
		Group:       LibraryGroupRemote,
		Setup: LibrarySetupSpec{
			Kind: LibrarySetupProvider,
			Fields: []LibrarySetupField{
				{Name: "playlist", Type: SetupFieldURL, Label: L("Playlist address"), Required: true, Secret: true},
				{Name: "guide", Type: SetupFieldURL, Label: L("Guide address"), Secret: true},
				{Name: "auth", Type: SetupFieldToggle, Label: L("Send headers"), Default: "false"},
				{Name: "headers", Type: SetupFieldHeaderList, Label: L("Request headers"), Advanced: true, VisibleWhen: &ConfigCondition{Field: "auth", Equals: "true"}},
				{Name: "groups", Type: SetupFieldTextList, Label: L("Channel groups"), MaxItems: 20},
			},
		},
	}
}

func TestValidateBundleAcceptsLibraryTypes(t *testing.T) {
	b := validBundle()
	b.LibraryTypes = []LibraryTypeSpec{feedType(), providerType()}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
}

func TestValidateBundleRefusesBadLibraryTypes(t *testing.T) {
	cases := map[string]func(*Bundle){
		"bad id":       func(b *Bundle) { b.LibraryTypes[0].ID = "Pods" },
		"duplicate id": func(b *Bundle) { b.LibraryTypes = append(b.LibraryTypes, b.LibraryTypes[0]) },
		"no name":      func(b *Bundle) { b.LibraryTypes[0].DisplayName = nil },
		"no description": func(b *Bundle) {
			b.LibraryTypes[0].Description = nil
		},
		"long description": func(b *Bundle) {
			b.LibraryTypes[0].Description = L(strings.Repeat("a", MaxLibraryTypeDescriptionRunes+1))
		},
		"display name missing locale": func(b *Bundle) {
			b.LibraryTypes[0].Description = LocaleString{"en": "Shows.", "fr": "Émissions."}
		},
		"reserved unknown name": func(b *Bundle) { b.LibraryTypes[0].Setup.Fields[0].Name = SetupFieldUnknown },
		"oversized option": func(b *Bundle) {
			b.LibraryTypes[1].Setup.Fields = append(b.LibraryTypes[1].Setup.Fields, LibrarySetupField{
				Name: "region", Type: SetupFieldSelect, Label: L("Region"), Required: true,
				Options: []ConfigOption{{Value: strings.Repeat("a", MaxLibrarySetupValueBytes+1), Label: L("A")}},
			})
		},
		"description missing locale": func(b *Bundle) {
			b.LibraryTypes[0].DisplayName = LocaleString{"en": "Podcasts", "fr": "Podcasts"}
		},
		"unknown icon":    func(b *Bundle) { b.LibraryTypes[0].Icon = "rocket" },
		"unknown group":   func(b *Bundle) { b.LibraryTypes[0].Group = "cloud" },
		"unknown scope":   func(b *Bundle) { b.LibraryTypes[0].FamilyScope = "films" },
		"unknown kind":    func(b *Bundle) { b.LibraryTypes[0].Setup.Kind = "stream" },
		"negative folder": func(b *Bundle) { b.LibraryTypes[0].Setup.Folders.Min = -1 },
		"max below min":   func(b *Bundle) { b.LibraryTypes[0].Setup.Folders = LibraryFolderRange{Min: 2, Max: 1} },
		"folder kind without folders": func(b *Bundle) {
			b.LibraryTypes[0].Setup.Kind = LibrarySetupFolder
			b.LibraryTypes[0].Setup.Folders = LibraryFolderRange{}
			b.LibraryTypes[0].Setup.FolderLabel = nil
		},
		"folder label without folders": func(b *Bundle) { b.LibraryTypes[1].Setup.FolderLabel = L("Folder") },
		"too many types": func(b *Bundle) {
			for i := range MaxLibraryTypes {
				spec := feedType()
				spec.ID = fmt.Sprintf("t%d", i)
				b.LibraryTypes = append(b.LibraryTypes, spec)
			}
		},
		"reserved field": func(b *Bundle) { b.LibraryTypes[0].Setup.Fields[0].Name = SetupFieldFolders },
		"duplicate field": func(b *Bundle) {
			f := &b.LibraryTypes[1].Setup
			f.Fields = append(f.Fields, f.Fields[0])
		},
		"unknown field type": func(b *Bundle) { b.LibraryTypes[0].Setup.Fields[0].Type = "number" },
		"no label":           func(b *Bundle) { b.LibraryTypes[0].Setup.Fields[0].Label = nil },
		"select without options": func(b *Bundle) {
			b.LibraryTypes[1].Setup.Fields[0] = LibrarySetupField{Name: "mode", Type: SetupFieldSelect, Label: L("Mode")}
		},
		"options on text": func(b *Bundle) {
			b.LibraryTypes[1].Setup.Fields[0].Options = []ConfigOption{{Value: "a", Label: L("A")}}
		},
		"secret toggle":     func(b *Bundle) { b.LibraryTypes[1].Setup.Fields[2].Secret = true },
		"pattern on url":    func(b *Bundle) { b.LibraryTypes[1].Setup.Fields[0].Pattern = "^x" },
		"bad pattern":       func(b *Bundle) { b.LibraryTypes[1].Setup.Fields[4].Pattern = "(" },
		"maxItems on url":   func(b *Bundle) { b.LibraryTypes[1].Setup.Fields[0].MaxItems = 3 },
		"maxLength toggle":  func(b *Bundle) { b.LibraryTypes[1].Setup.Fields[2].MaxLength = 3 },
		"search on text":    func(b *Bundle) { b.LibraryTypes[1].Setup.Fields[4].Search = "x" },
		"undeclared search": func(b *Bundle) { b.LibraryTypes[0].Setup.Fields[0].Search = "nope" },
		"secret default":    func(b *Bundle) { b.LibraryTypes[1].Setup.Fields[0].Default = "https://a.example/x" },
		"bad toggle default": func(b *Bundle) {
			b.LibraryTypes[1].Setup.Fields[2].Default = "yes"
		},
		"visibleWhen later field": func(b *Bundle) {
			b.LibraryTypes[1].Setup.Fields[0].VisibleWhen = &ConfigCondition{Field: "auth", Equals: "true"}
		},
		"visibleWhen on url": func(b *Bundle) {
			b.LibraryTypes[1].Setup.Fields[3].VisibleWhen = &ConfigCondition{Field: "playlist", Equals: "x"}
		},
		"visibleWhen bad value": func(b *Bundle) {
			b.LibraryTypes[1].Setup.Fields[3].VisibleWhen = &ConfigCondition{Field: "auth", Equals: "on"}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			b := validBundle()
			b.LibraryTypes = []LibraryTypeSpec{feedType(), providerType()}
			mutate(&b)
			if err := ValidateBundle(b); err == nil {
				t.Fatal("ValidateBundle accepted an invalid library type")
			}
		})
	}
}

// TestValidateLibraryTypeListings covers the bundle-independent checks the
// signed catalog index shares with ValidateBundle: setup fields are ignored,
// a family scope needs only to be a slug, and everything else is refused as a
// bundle would refuse it.
func TestValidateLibraryTypeListings(t *testing.T) {
	listing := func() LibraryTypeSpec {
		spec := feedType()
		spec.FamilyScope = "episodes"
		spec.Setup = LibrarySetupSpec{Kind: spec.Setup.Kind}
		return spec
	}
	if err := ValidateLibraryTypeListings([]LibraryTypeSpec{listing(), providerType()}); err != nil {
		t.Fatalf("valid listings refused: %v", err)
	}
	if err := ValidateLibraryTypeListings(nil); err != nil {
		t.Fatalf("no listings refused: %v", err)
	}
	cases := map[string]struct {
		mutate func(*LibraryTypeSpec)
		want   string
	}{
		"bad id":        {func(s *LibraryTypeSpec) { s.ID = "Pods" }, "id must be a lowercase slug"},
		"no name":       {func(s *LibraryTypeSpec) { s.DisplayName = nil }, "display name is required"},
		"unknown icon":  {func(s *LibraryTypeSpec) { s.Icon = "rocket" }, `icon "rocket"`},
		"unknown group": {func(s *LibraryTypeSpec) { s.Group = "cloud" }, `group "cloud"`},
		"scope slug":    {func(s *LibraryTypeSpec) { s.FamilyScope = "Films" }, `family scope "Films" must be a lowercase slug`},
		"unknown kind":  {func(s *LibraryTypeSpec) { s.Setup.Kind = "stream" }, `setup: kind "stream"`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			spec := listing()
			tc.mutate(&spec)
			err := ValidateLibraryTypeListings([]LibraryTypeSpec{spec})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
	dup := ValidateLibraryTypeListings([]LibraryTypeSpec{listing(), listing()})
	if dup == nil || !strings.Contains(dup.Error(), `duplicate library type "podcasts"`) {
		t.Fatalf("duplicate error = %v", dup)
	}
	many := make([]LibraryTypeSpec, MaxLibraryTypes+1)
	if err := ValidateLibraryTypeListings(many); err == nil || !strings.Contains(err.Error(), "at most") {
		t.Fatalf("too many error = %v", err)
	}
}

func TestValidateBundleLibrarySetupSearch(t *testing.T) {
	cases := []struct {
		name    string
		search  string
		wantErr string
	}{
		{name: "scraper with SearchTemplate", search: "directory"},
		{name: "importer", search: "opml"},
		{name: "scraper with only LookupTemplate", search: "lookup-only", wantErr: `search names undeclared importer or search scraper "lookup-only"`},
		{name: "unknown id", search: "nope", wantErr: `search names undeclared importer or search scraper "nope"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := validBundle()
			b.Importers = []ImporterSpec{{
				ID:          "opml",
				DisplayName: L("OPML"),
				Categories:  []string{"subscriptions"},
				Input:       "export-file",
				Conflict:    "additive",
			}}
			b.Scrapers = []ScraperSpec{
				{
					ID:             "directory",
					Kind:           "http-json",
					Endpoint:       "https://example.test",
					SearchTemplate: "/search?q={query}",
					CandidatesPath: "results",
					FieldMap:       map[string]string{"title": "name"},
				},
				{
					ID:             "lookup-only",
					Kind:           "http-json",
					Endpoint:       "https://example.test",
					LookupTemplate: "/lookup/{id}",
					FieldMap:       map[string]string{"title": "name"},
				},
			}
			lt := feedType()
			lt.Setup.Fields[0].Search = tc.search
			b.LibraryTypes = []LibraryTypeSpec{lt}

			err := ValidateBundle(b)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateBundle: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("ValidateBundle err = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestEffectiveLibraryTypesSynthesisesFolderType(t *testing.T) {
	b := validBundle()
	b.LibraryTypes = nil
	b.LibraryDefaults.Icon = "note"
	got := EffectiveLibraryTypes(b)
	if len(got) != 1 {
		t.Fatalf("got %d types, want 1", len(got))
	}
	spec := got[0]
	if spec.ID != DefaultLibraryTypeID || spec.Icon != "note" || spec.Group != LibraryGroupLocal ||
		spec.Setup.Kind != LibrarySetupFolder || spec.Setup.Folders != (LibraryFolderRange{Min: 1}) ||
		spec.DisplayName.Resolve("") != b.DisplayName.Resolve("") {
		t.Fatalf("synthesised type = %+v", spec)
	}
	b.LibraryDefaults.Icon = ""
	if icon := EffectiveLibraryTypes(b)[0].Icon; icon != "folder" {
		t.Fatalf("fallback icon = %q, want folder", icon)
	}
	b.LibraryTypes = []LibraryTypeSpec{feedType()}
	if got, ok := LibraryTypeByID(b, "podcasts"); !ok || got.Setup.Kind != LibrarySetupFeed {
		t.Fatalf("LibraryTypeByID = %+v, %v", got, ok)
	}
	if _, ok := LibraryTypeByID(b, DefaultLibraryTypeID); ok {
		t.Fatal("a declaring plugin must not keep the synthesised type")
	}
}

func refusalCodes(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}
	var setupErr *LibrarySetupError
	if !errors.As(err, &setupErr) {
		t.Fatalf("error %T is not a *LibrarySetupError", err)
	}
	codes := make([]string, 0, len(setupErr.Refusals))
	for _, r := range setupErr.Refusals {
		codes = append(codes, fmt.Sprintf("%s[%d]=%s", r.Field, r.Index, r.Code))
	}
	return codes
}

func TestValidateLibrarySetupInput(t *testing.T) {
	feed := feedType().Setup
	live := providerType().Setup
	cases := []struct {
		name  string
		spec  LibrarySetupSpec
		input LibrarySetupInput
		want  string
	}{
		{"feed ok", feed, LibrarySetupInput{Folders: []string{"/media/pods"}, Values: []LibrarySetupValue{{Name: "feeds", Values: []string{"https://a.example/rss"}}}}, ""},
		{"feed without list ok", feed, LibrarySetupInput{Folders: []string{"/media/pods"}}, ""},
		{"no folder", feed, LibrarySetupInput{}, "folders[-1]=folders-min"},
		{"two folders", feed, LibrarySetupInput{Folders: []string{"/a", "/b"}}, "folders[-1]=folders-max"},
		{"blank folder", feed, LibrarySetupInput{Folders: []string{" "}}, "folders[0]=shape folders[-1]=folders-min"},
		{"duplicate folder", LibrarySetupSpec{Kind: LibrarySetupFolder, Folders: LibraryFolderRange{Min: 1}}, LibrarySetupInput{Folders: []string{"/a", "/a"}}, "folders[1]=duplicate"},
		{"folder on provider", live, LibrarySetupInput{Folders: []string{"/a"}, Values: []LibrarySetupValue{{Name: "playlist", Value: "https://p.example/a.m3u"}}}, "folders[-1]=folders-max"},
		{"bad feed item", feed, LibrarySetupInput{Folders: []string{"/m"}, Values: []LibrarySetupValue{{Name: "feeds", Values: []string{"ftp://a.example/rss", "https://b.example", "https://b.example"}}}}, "feeds[0]=invalid-url feeds[2]=duplicate"},
		{"too many feeds", feed, LibrarySetupInput{Folders: []string{"/m"}, Values: []LibrarySetupValue{{Name: "feeds", Values: make([]string, 51)}}}, "feeds[-1]=too-many"},
		{"scalar to list", feed, LibrarySetupInput{Folders: []string{"/m"}, Values: []LibrarySetupValue{{Name: "feeds", Value: "https://a.example"}}}, "feeds[-1]=shape"},
		{"unknown field", feed, LibrarySetupInput{Folders: []string{"/m"}, Values: []LibrarySetupValue{{Name: "s3cret", Value: "1"}}}, "unknown[0]=unknown-field"},
		{"hidden empty submission refused", live, LibrarySetupInput{Values: []LibrarySetupValue{
			{Name: "playlist", Value: "https://p.example/a.m3u"},
			{Name: "headers"},
		}}, "headers[-1]=unknown-field"},
		{"port-only host", live, LibrarySetupInput{Values: []LibrarySetupValue{{Name: "playlist", Value: "https://:443/a.m3u"}}}, "playlist[-1]=invalid-url"},
		{"duplicate field", feed, LibrarySetupInput{Folders: []string{"/m"}, Values: []LibrarySetupValue{{Name: "feeds"}, {Name: "feeds"}}}, "feeds[-1]=duplicate"},
		{"live ok", live, LibrarySetupInput{Values: []LibrarySetupValue{
			{Name: "playlist", Value: "https://p.example/a.m3u?token=s3cret"},
			{Name: "auth", Value: "true"},
			{Name: "headers", Headers: []LibrarySetupHeader{{Name: "Authorization", Value: "Bearer s3cret"}}},
			{Name: "groups", Values: []string{"News"}},
		}}, ""},
		{"live missing playlist", live, LibrarySetupInput{}, "playlist[-1]=required"},
		{"live bad url", live, LibrarySetupInput{Values: []LibrarySetupValue{{Name: "playlist", Value: "file:///etc/passwd"}}}, "playlist[-1]=invalid-url"},
		{"hidden headers refused", live, LibrarySetupInput{Values: []LibrarySetupValue{
			{Name: "playlist", Value: "https://p.example/a.m3u"},
			{Name: "headers", Headers: []LibrarySetupHeader{{Name: "X-Key", Value: "s3cret"}}},
		}}, "headers[-1]=unknown-field"},
		{"bad headers", live, LibrarySetupInput{Values: []LibrarySetupValue{
			{Name: "playlist", Value: "https://p.example/a.m3u"},
			{Name: "auth", Value: "true"},
			{Name: "headers", Headers: []LibrarySetupHeader{{Name: "Bad Name", Value: "v"}, {Name: "X-A", Value: "a\r\nb"}, {Name: "x-b", Value: "1"}, {Name: "X-B", Value: "2"}, {Name: "X-C", Value: "a\vb"}}},
		}}, "headers[0]=shape headers[1]=shape headers[3]=duplicate headers[4]=shape"},
		{"bad toggle", live, LibrarySetupInput{Values: []LibrarySetupValue{{Name: "playlist", Value: "https://p.example"}, {Name: "auth", Value: "yes"}}}, "auth[-1]=shape"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Join(refusalCodes(t, ValidateLibrarySetupInput(tc.spec, tc.input)), " ")
			if got != tc.want {
				t.Fatalf("refusals = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestValidateLibrarySetupInputSelectPatternAndLength(t *testing.T) {
	spec := LibrarySetupSpec{Kind: LibrarySetupProvider, Fields: []LibrarySetupField{
		{Name: "region", Type: SetupFieldSelect, Label: L("Region"), Options: []ConfigOption{{Value: "eu", Label: L("EU")}}},
		{Name: "code", Type: SetupFieldText, Label: L("Code"), Pattern: "^[0-9]+$", MaxLength: 4},
	}}
	got := strings.Join(refusalCodes(t, ValidateLibrarySetupInput(spec, LibrarySetupInput{Values: []LibrarySetupValue{
		{Name: "region", Value: "us"}, {Name: "code", Value: "12345"},
	}})), " ")
	if want := "region[-1]=option code[-1]=too-long"; got != want {
		t.Fatalf("refusals = %q, want %q", got, want)
	}
	got = strings.Join(refusalCodes(t, ValidateLibrarySetupInput(spec, LibrarySetupInput{Values: []LibrarySetupValue{{Name: "code", Value: "12a"}}})), " ")
	if want := "code[-1]=pattern"; got != want {
		t.Fatalf("refusals = %q, want %q", got, want)
	}
}

func TestLibrarySetupSecretsNeverPrinted(t *testing.T) {
	const secret = "s3cret-token"
	input := LibrarySetupInput{Folders: []string{"/m"}, Values: []LibrarySetupValue{
		{Name: "playlist", Value: "https://p.example/a.m3u?token=" + secret},
		{Name: "headers", Headers: []LibrarySetupHeader{{Name: "Authorization", Value: secret}, {Name: secret, Value: "v"}}},
	}}
	var logged strings.Builder
	slog.New(slog.NewTextHandler(&logged, nil)).Info("setup", "input", input)
	var jsonLogged strings.Builder
	slog.New(slog.NewJSONHandler(&jsonLogged, nil)).Info("setup", "request", struct{ Input LibrarySetupInput }{input})
	value, _ := input.Value("playlist")
	header := input.Values[1].Headers[0]
	encoded, err := json.Marshal(struct {
		Input  LibrarySetupInput
		Value  LibrarySetupValue
		Header LibrarySetupHeader
	}{input, value, header})
	if err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{
		input.String(), fmt.Sprintf("%v %+v %#v %s", input, input, input, input),
		fmt.Sprintf("%v %+v %#v", value, value, value), fmt.Sprintf("%v %+v %#v", header, header, header),
		logged.String(), jsonLogged.String(), string(encoded),
	} {
		if strings.Contains(out, secret) {
			t.Fatalf("secret printed: %s", out)
		}
	}
	err = ValidateLibrarySetupInput(providerType().Setup, LibrarySetupInput{Values: []LibrarySetupValue{{Name: "playlist", Value: "ftp://" + secret}, {Name: secret, Value: "x"}}})
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("refusal error leaks or is nil: %v", err)
	}
}

func TestLibrarySetupInputNonSecret(t *testing.T) {
	spec := providerType().Setup
	input := LibrarySetupInput{Values: []LibrarySetupValue{
		{Name: "playlist", Value: "https://p.example/a.m3u"},
		{Name: "auth", Value: "true"},
		{Name: "headers", Headers: []LibrarySetupHeader{{Name: "X", Value: "y"}}},
		{Name: "groups", Values: []string{"News"}},
	}}
	got := input.NonSecret(spec)
	if len(got.Values) != 2 || got.Values[0].Name != "auth" || got.Values[1].Name != "groups" {
		t.Fatalf("NonSecret = %+v", got.Values)
	}
	if v, ok := input.Value("groups"); !ok || v.Values[0] != "News" {
		t.Fatalf("Value(groups) = %+v, %v", v, ok)
	}
	if _, ok := input.Value("nope"); ok {
		t.Fatal("Value found an absent field")
	}
}

func TestLibrarySetupVocabularies(t *testing.T) {
	if got := strings.Join(LibraryGroups(), ","); got != "local,remote" {
		t.Fatalf("LibraryGroups = %s", got)
	}
	if got := strings.Join(LibrarySetupKinds(), ","); got != "folder,feed,provider" {
		t.Fatalf("LibrarySetupKinds = %s", got)
	}
	if got := len(LibrarySetupFieldTypes()); got != 8 {
		t.Fatalf("LibrarySetupFieldTypes has %d entries", got)
	}
	err := &LibrarySetupError{Refusals: []LibrarySetupRefusal{{Field: "a", Index: -1, Code: "required"}, {Field: "b", Index: 2, Code: "shape"}}}
	if got := err.Error(); got != "sdk: library setup refused: a: required, b[2]: shape" {
		t.Fatalf("Error() = %s", got)
	}
}

func TestValidateLibrarySetupInputNestedVisibility(t *testing.T) {
	spec := LibrarySetupSpec{Kind: LibrarySetupProvider, Fields: []LibrarySetupField{
		{Name: "a", Type: SetupFieldToggle, Label: L("A"), Default: "false"},
		{Name: "b", Type: SetupFieldToggle, Label: L("B"), Default: "true", VisibleWhen: &ConfigCondition{Field: "a", Equals: "true"}},
		{Name: "c", Type: SetupFieldText, Label: L("C"), Required: true, VisibleWhen: &ConfigCondition{Field: "b", Equals: "true"}},
	}}
	if err := ValidateLibrarySetupInput(spec, LibrarySetupInput{}); err != nil {
		t.Fatalf("hidden chain refused: %v", err)
	}
	got := strings.Join(refusalCodes(t, ValidateLibrarySetupInput(spec, LibrarySetupInput{Values: []LibrarySetupValue{{Name: "a", Value: "true"}}})), " ")
	if want := "c[-1]=required"; got != want {
		t.Fatalf("refusals = %q, want %q", got, want)
	}
}

func TestValidateLibrarySetupInputBadPatternFailsClosed(t *testing.T) {
	spec := LibrarySetupSpec{Kind: LibrarySetupProvider, Fields: []LibrarySetupField{{Name: "code", Type: SetupFieldText, Label: L("Code"), Pattern: "("}}}
	got := strings.Join(refusalCodes(t, ValidateLibrarySetupInput(spec, LibrarySetupInput{Values: []LibrarySetupValue{{Name: "code", Value: "1"}}})), " ")
	if want := "code[-1]=pattern"; got != want {
		t.Fatalf("refusals = %q, want %q", got, want)
	}
}

func TestSanitizeLibrarySetupRefusals(t *testing.T) {
	spec := providerType().Setup
	got := SanitizeLibrarySetupRefusals(spec, []LibrarySetupRefusal{
		{Field: "playlist", Index: -1, Code: SetupRefusalRejected},
		{Field: "https://u:s3cret@p.example", Index: 0, Code: SetupRefusalShape},
		{Field: "guide", Index: -7, Code: "fetch https://s3cret failed"},
		{Field: SetupFieldFolders, Index: 2, Code: SetupRefusalDuplicate},
	})
	want := []LibrarySetupRefusal{
		{Field: "playlist", Index: -1, Code: SetupRefusalRejected},
		{Field: SetupFieldUnknown, Index: 0, Code: SetupRefusalShape},
		{Field: "guide", Index: -1, Code: SetupRefusalRejected},
		{Field: SetupFieldFolders, Index: 2, Code: SetupRefusalDuplicate},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("Sanitize = %v, want %v", got, want)
	}
	if SanitizeLibrarySetupRefusals(spec, nil) != nil {
		t.Fatal("Sanitize(nil) != nil")
	}
}
