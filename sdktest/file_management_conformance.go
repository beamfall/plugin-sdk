package sdktest

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	sdk "github.com/beamfall/plugin-sdk"
	"github.com/beamfall/plugin-sdk/filetemplate"
)

// FileManagementFixture is one golden file-naming conformance case for
// RunFileManagementConformance: a declared preset ID, a render Context, and
// the expected sanitized relative path or MissingRequired outcome.
type FileManagementFixture struct {
	Name                string
	PresetID            string
	Context             filetemplate.Context
	WantPath            string
	WantMissingRequired bool
}

// RunFileManagementConformance verifies that bundle's FileManagementSpec is
// valid and that each fixture's preset renders deterministically to the expected
// cross-platform sanitized path.
func RunFileManagementConformance(t *testing.T, bundle sdk.Bundle, fixtures []FileManagementFixture) {
	t.Helper()
	RequireAllowedImports(t)
	if err := sdk.ValidateBundle(bundle); err != nil {
		t.Fatalf("sdktest.RunFileManagementConformance: ValidateBundle: %v", err)
	}
	if bundle.FileManagement == nil {
		t.Fatal("sdktest.RunFileManagementConformance: bundle.FileManagement is nil")
	}
	if len(fixtures) == 0 {
		t.Fatal("sdktest.RunFileManagementConformance: no fixtures supplied")
	}

	presets := make(map[string]sdk.NamingPresetSpec, len(bundle.FileManagement.Presets))
	for _, p := range bundle.FileManagement.Presets {
		presets[p.ID] = p
	}

	for _, f := range fixtures {
		f := f
		t.Run(f.Name, func(t *testing.T) {
			preset, ok := presets[f.PresetID]
			if !ok {
				t.Fatalf("preset %q not declared in bundle.FileManagement.Presets", f.PresetID)
			}
			render, err := presetRender(bundle.FileManagement, preset)
			if err != nil {
				t.Fatal(err)
			}

			got := render(f.Context)
			if got.MissingRequired != f.WantMissingRequired {
				t.Fatalf("Render MissingRequired = %v, want %v (missing: %v)",
					got.MissingRequired, f.WantMissingRequired, got.MissingTokens)
			}
			if got.Path != f.WantPath {
				t.Errorf("Render Path = %q, want %q", got.Path, f.WantPath)
			}

			got2 := render(f.Context)
			if !reflect.DeepEqual(got2, got) {
				t.Errorf("Render not deterministic: %+v then %+v", got, got2)
			}

			assertSafeRelativePath(t, got.Path)
		})
	}
}

// presetRender renders as a host does. A preset with alternatives or conditions
// that leaves an item without a name reports MissingRequired and no path.
func presetRender(spec *sdk.FileManagementSpec, preset sdk.NamingPresetSpec) (func(filetemplate.Context) filetemplate.RenderResult, error) {
	renderer, err := spec.PresetRenderer(preset.ID)
	if err != nil {
		return nil, err
	}
	if !renderer.Selects() {
		tmpl, err := filetemplate.Parse(preset.Template)
		if err != nil {
			return nil, err
		}
		return tmpl.Render, nil
	}
	return func(ctx filetemplate.Context) filetemplate.RenderResult {
		res, ok := renderer.Render(ctx)
		if !ok {
			return filetemplate.RenderResult{MissingRequired: true}
		}
		return res
	}, nil
}

func assertSafeRelativePath(t *testing.T, p string) {
	t.Helper()
	if strings.HasPrefix(p, "/") {
		t.Errorf("rendered path %q must be relative (no leading '/')", p)
	}
	if strings.ContainsRune(p, '\\') {
		t.Errorf("rendered path %q must not contain '\\'", p)
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			t.Errorf("rendered path %q contains control character %U", p, r)
		}
	}
	if p == "" {
		return
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			t.Errorf("rendered path %q contains unsafe segment %q", p, seg)
		}
		if !utf8.ValidString(seg) {
			t.Errorf("rendered path %q segment %q is not valid UTF-8", p, seg)
		}
		if !norm.NFC.IsNormalString(seg) {
			t.Errorf("rendered path %q segment %q is not NFC normalized", p, seg)
		}
		if len(seg) > 255 {
			t.Errorf("rendered path %q segment %q exceeds 255 bytes (%d)", p, seg, len(seg))
		}
	}
}
