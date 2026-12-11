package sdk

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

type setupCredentialVector struct {
	Name   string              `json:"name"`
	Fields []LibrarySetupField `json:"fields"`
	Expect struct {
		Code string `json:"code"`
	} `json:"expect"`
}

func loadSetupCredentialVectors(t *testing.T) []setupCredentialVector {
	t.Helper()
	data, err := os.ReadFile("contracts/library-setup-credential/v1/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		SchemaVersion int                     `json:"schemaVersion"`
		Vectors       []setupCredentialVector `json:"vectors"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.SchemaVersion != 1 || len(doc.Vectors) == 0 {
		t.Fatalf("vectors: schemaVersion %d with %d vectors", doc.SchemaVersion, len(doc.Vectors))
	}
	return doc.Vectors
}

// TestSetupCredentialVectors runs the shared Credential declaration vectors
// through ValidateBundle: a valid vector validates, a refusal wraps a
// *SetupCredentialError carrying exactly the expected code.
func TestSetupCredentialVectors(t *testing.T) {
	codes := map[string]bool{}
	for _, v := range loadSetupCredentialVectors(t) {
		codes[v.Expect.Code] = true
		t.Run(v.Name, func(t *testing.T) {
			b := validBundle()
			spec := feedType()
			spec.Setup.Fields = append(spec.Setup.Fields, v.Fields...)
			b.LibraryTypes = []LibraryTypeSpec{spec}
			err := ValidateBundle(b)
			if v.Expect.Code == "" {
				if err != nil {
					t.Fatalf("ValidateBundle: %v", err)
				}
				return
			}
			var refusal *SetupCredentialError
			if !errors.As(err, &refusal) {
				t.Fatalf("ValidateBundle = %v, want a *SetupCredentialError", err)
			}
			if refusal.Code != v.Expect.Code {
				t.Fatalf("code = %q, want %q (%v)", refusal.Code, v.Expect.Code, err)
			}
		})
	}
	for _, code := range []string{"", SetupCredentialRefusalScope, SetupCredentialRefusalRef, SetupCredentialRefusalSignup, SetupCredentialRefusalDegraded} {
		if !codes[code] {
			t.Errorf("no vector expects code %q", code)
		}
	}
}

// TestSetupCredentialRefMaySharePluginRefs: a setup credential Ref may name
// the plugin's own scraper AuthRef, ClientAuth.AuthRef, login secret ref or
// importer credentialRef, so one stored value serves setup and the scraper.
func TestSetupCredentialRefMaySharePluginRefs(t *testing.T) {
	b := pinHelpBundle()
	b.Scrapers[0].ClientAuth = &ClientAuthSpec{AuthRef: "example-client", AuthStyle: "query:client_key"}
	field := func(name, ref string) LibrarySetupField {
		return LibrarySetupField{
			Name: name, Type: SetupFieldSecret, Label: L("Key"), Secret: true,
			Credential: &SetupCredential{
				Ref: ref, Scope: CredentialScopeServer,
				SignupURL: "https://example.test/signup", SignupLabel: L("Sign up"),
				Degraded: L("Lookups stay off."),
			},
		}
	}
	spec := feedType()
	spec.Setup.Fields = append(spec.Setup.Fields,
		field("pin", "example-pin"), field("key", "example-key"), field("client", "example-client"))
	b.LibraryTypes = []LibraryTypeSpec{spec}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	// The same Ref in two Library types of one plugin is one shared value.
	other := spec
	other.ID = "podcasts-2"
	b.LibraryTypes = append(b.LibraryTypes, other)
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle with a Ref shared across types: %v", err)
	}
}

func TestSetupCredentialEffectiveScope(t *testing.T) {
	for scope, want := range map[CredentialScope]CredentialScope{
		"":                     CredentialScopeLibrary,
		CredentialScopeLibrary: CredentialScopeLibrary,
		CredentialScopeServer:  CredentialScopeServer,
	} {
		if got := (SetupCredential{Scope: scope}).EffectiveScope(); got != want {
			t.Errorf("EffectiveScope(%q) = %q, want %q", scope, got, want)
		}
	}
}

// TestSetupCredentialAdditiveJSON: a field without Credential and credential
// help without SignupURL serialize exactly as before.
func TestSetupCredentialAdditiveJSON(t *testing.T) {
	for name, v := range map[string]any{
		"field": providerType().Setup.Fields[0],
		"help":  CredentialHelp{Label: L("PIN"), HelpURL: "https://example.test/x", HelpLabel: L("Subscribe")},
	} {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if s := string(data); strings.Contains(s, "Credential") || strings.Contains(s, "Signup") {
			t.Errorf("%s: %s carries a new key", name, s)
		}
	}
}

// TestValidateBundleCredentialHelpSignupURL: a scraper's credential help may
// carry a sign-up link, an absolute https URL like HelpURL.
func TestValidateBundleCredentialHelpSignupURL(t *testing.T) {
	ok := pinHelpBundle()
	ok.Scrapers[0].CredentialHelp.SignupURL = "https://example.test/signup"
	if err := ValidateBundle(ok); err != nil {
		t.Fatalf("ValidateBundle rejected a signup URL: %v", err)
	}
	for name, raw := range map[string]string{
		"http":     "http://example.test/signup",
		"relative": "/signup",
		"no host":  "https:///signup",
	} {
		bad := pinHelpBundle()
		bad.Scrapers[0].CredentialHelp.SignupURL = raw
		if err := ValidateBundle(bad); err == nil || !strings.Contains(err.Error(), "credential help signup URL") {
			t.Errorf("%s: got %v, want a credential help signup URL error", name, err)
		}
	}
	client := pinHelpBundle()
	client.Scrapers[0].ClientAuth = &ClientAuthSpec{
		AuthRef: "example-client", AuthStyle: "query:client_key",
		CredentialHelp: &CredentialHelp{Label: L("Personal key"), SignupURL: "http://example.test/signup"},
	}
	if err := ValidateBundle(client); err == nil || !strings.Contains(err.Error(), "signup URL") {
		t.Errorf("client auth http signup: got %v, want a signup URL error", err)
	}
}
