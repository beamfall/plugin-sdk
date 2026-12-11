package catalogindex

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
)

const v3FixturePath = "testdata/catalog-index.v3.json"

// fixtureLibraryTypes are TEST FIXTURE listings: filmtv offers two scoped
// folder types, music one folder type.
func fixtureLibraryTypes() map[string][]LibraryTypeEntry {
	return map[string][]LibraryTypeEntry{
		"filmtv": {
			{ID: "films", DisplayName: sdk.LocaleString{"en": "Films", "fr": "Films"}, Description: sdk.LocaleString{"en": "Feature films from server folders.", "fr": "Longs métrages des dossiers du serveur."}, Icon: "film", Group: sdk.LibraryGroupLocal, FamilyScope: "films", SetupKind: sdk.LibrarySetupFolder},
			{ID: "shows", DisplayName: sdk.L("TV shows"), Description: sdk.L("Series and seasons from server folders."), Icon: "tv", Group: sdk.LibraryGroupLocal, FamilyScope: "shows", SetupKind: sdk.LibrarySetupFolder},
		},
		"music": {
			{ID: "music", DisplayName: sdk.L("Music"), Description: sdk.L("Albums and tracks from server folders."), Icon: "note", Group: sdk.LibraryGroupLocal, SetupKind: sdk.LibrarySetupFolder},
		},
	}
}

func withLibraryTypes(i *Index) {
	types := fixtureLibraryTypes()
	for n := range i.Entries {
		i.Entries[n].LibraryTypes = types[i.Entries[n].PluginID]
	}
}

func v3Doc(t testing.TB, mutate func(*Index)) []byte {
	return buildDoc(t, fixtureOpts{index: func(i *Index) {
		withLibraryTypes(i)
		if mutate != nil {
			mutate(i)
		}
	}})
}

func TestV3FixtureIsReproducible(t *testing.T) {
	want := append(v3Doc(t, nil), '\n')
	if *updateFixture {
		if err := os.WriteFile(v3FixturePath, want, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(v3FixturePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s drifted from buildSigned; regenerate with -update-fixture", v3FixturePath)
	}
}

func TestV3FixtureCarriesSignedLibraryTypes(t *testing.T) {
	raw, err := os.ReadFile(v3FixturePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"schema_version":3`)) {
		t.Fatal("v3 fixture is not schema version 3")
	}
	index, err := ParseAndVerify(raw, fixtureRoots(), 7)
	if err != nil {
		t.Fatal(err)
	}
	want := fixtureLibraryTypes()
	for _, entry := range index.Entries {
		got, _ := json.Marshal(entry.LibraryTypes)
		exp, _ := json.Marshal(want[entry.PluginID])
		if !bytes.Equal(got, exp) {
			t.Errorf("%s library types = %s, want %s", entry.PluginID, got, exp)
		}
	}
	// The listing is display data only: no setup fields, defaults or secrets.
	for _, banned := range []string{`"fields"`, `"default"`, `"secret"`, `"folders"`, `"credential"`} {
		if bytes.Contains(bytes.ToLower(raw), []byte(banned)) {
			t.Errorf("v3 fixture carries %s", banned)
		}
	}
}

// TestV2DocumentsStillVerify is the explicit v2 compatibility vector: the
// committed v2 fixture, signed before LibraryTypes existed, verifies unchanged.
func TestV2DocumentsStillVerify(t *testing.T) {
	raw, err := os.ReadFile(v2FixturePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"schema_version":2`)) || bytes.Contains(raw, []byte("library_types")) {
		t.Fatal("v2 fixture is not a plain schema version 2 document")
	}
	if _, err := ParseAndVerify(raw, fixtureRoots(), 7); err != nil {
		t.Fatal(err)
	}
}

func TestV2EntryWithLibraryTypesIsRejected(t *testing.T) {
	raw := v3Doc(t, func(i *Index) { i.SchemaVersion = SchemaVersionV2 })
	if _, err := ParseAndVerify(raw, fixtureRoots(), 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("v2 document with library types error = %v, want %v", err, ErrInvalid)
	}
}

func TestRegistrySignatureCoversLibraryTypes(t *testing.T) {
	raw := v3Doc(t, nil)
	for name, swap := range map[string][2]string{
		"setup kind":   {`"setup_kind":"folder"`, `"setup_kind":"feed"`},
		"group":        {`"group":"local"`, `"group":"remote"`},
		"icon":         {`"icon":"note"`, `"icon":"film"`},
		"family scope": {`"family_scope":"shows"`, `"family_scope":"films"`},
	} {
		t.Run(name, func(t *testing.T) {
			mutated := bytes.Replace(raw, []byte(swap[0]), []byte(swap[1]), 1)
			if bytes.Equal(mutated, raw) {
				t.Fatalf("fixture has no %s", swap[0])
			}
			if _, err := ParseAndVerify(mutated, fixtureRoots(), 0); !errors.Is(err, ErrSignature) {
				t.Fatalf("error = %v, want %v", err, ErrSignature)
			}
		})
	}
	unknown := bytes.Replace(raw, []byte(`"setup_kind":"folder"`), []byte(`"setup_kind":"folder","fields":[]`), 1)
	if _, err := ParseAndVerify(unknown, fixtureRoots(), 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("setup fields in a listing error = %v, want %v", err, ErrInvalid)
	}
}

func TestLibraryTypeListingsFailClosed(t *testing.T) {
	first := func(f func(*LibraryTypeEntry)) func(*Index) {
		return func(i *Index) { f(&i.Entries[0].LibraryTypes[0]) }
	}
	cases := map[string]func(*Index){
		"unknown group":       first(func(l *LibraryTypeEntry) { l.Group = "cloud" }),
		"unknown setup kind":  first(func(l *LibraryTypeEntry) { l.SetupKind = "wizard" }),
		"missing setup kind":  first(func(l *LibraryTypeEntry) { l.SetupKind = "" }),
		"unknown icon":        first(func(l *LibraryTypeEntry) { l.Icon = "rocket" }),
		"id not a slug":       first(func(l *LibraryTypeEntry) { l.ID = "Films" }),
		"family scope slug":   first(func(l *LibraryTypeEntry) { l.FamilyScope = "Films!" }),
		"no display name":     first(func(l *LibraryTypeEntry) { l.DisplayName = nil }),
		"no description":      first(func(l *LibraryTypeEntry) { l.Description = nil }),
		"long description":    first(func(l *LibraryTypeEntry) { l.Description = sdk.LocaleString{"en": strings.Repeat("x", 121), "fr": "x"} }),
		"locale mismatch":     first(func(l *LibraryTypeEntry) { l.Description = sdk.L("Films only in English.") }),
		"duplicate type":      func(i *Index) { i.Entries[0].LibraryTypes[1].ID = i.Entries[0].LibraryTypes[0].ID },
		"too many types":      func(i *Index) { i.Entries[1].LibraryTypes = make([]LibraryTypeEntry, sdk.MaxLibraryTypes+1) },
		"empty listing entry": func(i *Index) { i.Entries[1].LibraryTypes = []LibraryTypeEntry{{}} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseAndVerify(v3Doc(t, mutate), fixtureRoots(), 0); !errors.Is(err, ErrInvalid) {
				t.Fatalf("error = %v, want %v", err, ErrInvalid)
			}
		})
	}
}

func TestVerifyEntryChecksLibraryTypes(t *testing.T) {
	signed := buildSigned(t, fixtureOpts{index: withLibraryTypes})
	entry := signed.Index.Entries[0]
	if err := VerifyEntry(entry, signed.Policy, fixtureRoots(), fixtureIssuedAt); err != nil {
		t.Fatal(err)
	}
	entry.LibraryTypes = append([]LibraryTypeEntry(nil), entry.LibraryTypes...)
	entry.LibraryTypes[0].Group = "cloud"
	if err := VerifyEntry(entry, signed.Policy, fixtureRoots(), fixtureIssuedAt); !errors.Is(err, ErrInvalid) {
		t.Fatalf("error = %v, want %v", err, ErrInvalid)
	}
}

func TestLibraryTypesFromBundle(t *testing.T) {
	bundle := sdk.Bundle{LibraryTypes: []sdk.LibraryTypeSpec{{
		ID:          "podcasts",
		DisplayName: sdk.L("Podcasts"),
		Description: sdk.L("Follow feeds and keep episodes."),
		Icon:        "broadcast",
		Group:       sdk.LibraryGroupRemote,
		FamilyScope: "episodes",
		Setup: sdk.LibrarySetupSpec{Kind: sdk.LibrarySetupFeed, Fields: []sdk.LibrarySetupField{
			{Name: "token", Type: sdk.SetupFieldSecret, Default: "not-in-the-catalog"},
		}},
	}}}
	got := LibraryTypesFromBundle(bundle)
	want := []LibraryTypeEntry{{ID: "podcasts", DisplayName: sdk.L("Podcasts"), Description: sdk.L("Follow feeds and keep episodes."), Icon: "broadcast", Group: sdk.LibraryGroupRemote, FamilyScope: "episodes", SetupKind: sdk.LibrarySetupFeed}}
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(want)
	if !bytes.Equal(gotJSON, wantJSON) {
		t.Fatalf("LibraryTypesFromBundle = %s, want %s", gotJSON, wantJSON)
	}
	if bytes.Contains(gotJSON, []byte("not-in-the-catalog")) || bytes.Contains(gotJSON, []byte("token")) {
		t.Fatalf("listing leaks setup fields: %s", gotJSON)
	}
	// The listing owns its locale maps.
	bundle.LibraryTypes[0].DisplayName["en"] = "Changed"
	if got[0].DisplayName["en"] != "Podcasts" {
		t.Fatal("listing aliases the bundle's display name")
	}
	if got := LibraryTypesFromBundle(sdk.Bundle{}); got != nil {
		t.Fatalf("bundle without library types = %#v, want nil", got)
	}
}
