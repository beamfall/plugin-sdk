package sdk

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/beamfall/plugin-sdk/filetemplate"
)

// alternativeSpec has a preset whose alternative has an alternative of its own,
// shared with the outer preset.
func alternativeSpec() *FileManagementSpec {
	return &FileManagementSpec{Presets: []NamingPresetSpec{
		{ID: "mixed", Template: "{title}.{ext}", Alternatives: []string{"code", "plain"},
			AppliesWhen: map[string]string{"class": "single"}},
		{ID: "code", Template: "{media.code}/{title}.{ext}", Alternatives: []string{"plain"},
			AppliesWhen: map[string]string{"class": "part"}},
		{ID: "plain", Template: "{media.number}.{ext}",
			AppliesWhen: map[string]string{"class": "part", "code": ""}},
		{ID: "alone", Template: "{title}.{ext}"},
	}}
}

func TestPresetRendererSelects(t *testing.T) {
	spec := alternativeSpec()
	r, err := spec.PresetRenderer("mixed")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Selects() {
		t.Fatal("Selects() = false for a preset with alternatives")
	}
	var names []string
	for _, tok := range r.Tokens() {
		names = append(names, tok.Name)
	}
	if got := strings.Join(names, ","); got != "number,ext,code,title,ext,title,ext" {
		t.Errorf("candidate token order = %q", got)
	}
	cases := []struct {
		name   string
		fields map[string]string
		want   string
	}{
		{"own alternative first", map[string]string{"class": "part", "number": "7"}, "7.mkv"},
		{"an absent condition passes over a present field", map[string]string{"class": "part", "number": "7", "code": "A"}, "A/T.mkv"},
		{"the preset itself last", map[string]string{"class": "single"}, "T.mkv"},
		{"nothing renders completely", map[string]string{"class": "part"}, ""},
		{"nothing applies", nil, ""},
	}
	for _, c := range cases {
		got, ok := r.Render(filetemplate.Context{Title: "T", Ext: "mkv", MediaFields: c.fields})
		if ok != (c.want != "") || got.Path != c.want {
			t.Errorf("%s: Render = %q, %v; want %q", c.name, got.Path, ok, c.want)
		}
	}
	alone, err := spec.PresetRenderer("alone")
	if err != nil || alone.Selects() {
		t.Fatalf("plain preset: Selects() = %v, err %v", alone.Selects(), err)
	}
}

func TestPresetRendererRefuses(t *testing.T) {
	var none *FileManagementSpec
	if _, err := none.PresetRenderer("x"); err == nil {
		t.Error("nil spec: no error")
	}
	if _, err := alternativeSpec().PresetRenderer("missing"); err == nil {
		t.Error("unknown preset: no error")
	}
	bad := alternativeSpec()
	bad.Presets[3].Template = "{"
	if _, err := bad.PresetRenderer("alone"); err == nil {
		t.Error("bad template: no error")
	}
}

// The new fields are omitted when unset, so a bundle that does not use them
// serializes as before.
func TestNamingPresetSelectionWireForm(t *testing.T) {
	plain, err := json.Marshal(NamingPresetSpec{ID: "p", Template: "{title}"})
	if err != nil {
		t.Fatal(err)
	}
	if s := string(plain); strings.Contains(s, "alternatives") || strings.Contains(s, "appliesWhen") {
		t.Errorf("unset fields serialized: %s", s)
	}
	want := alternativeSpec().Presets[1]
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got NamingPresetSpec
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
}

// A condition can read a field no template names, so hosts need it listed.
func TestPresetRendererConditionFields(t *testing.T) {
	spec := &FileManagementSpec{Presets: []NamingPresetSpec{
		{ID: "main", Template: "{title}.{ext}", Alternatives: []string{"single", "plain"}},
		{ID: "single", Template: "One/{title}.{ext}", AppliesWhen: map[string]string{"kind": "single", "class": "film"}},
		{ID: "plain", Template: "Any/{title}.{ext}", AppliesWhen: map[string]string{"kind": ""}},
	}}
	r, err := spec.PresetRenderer("main")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.ConditionFields(), []string{"class", "kind"}; !slices.Equal(got, want) {
		t.Errorf("ConditionFields = %v, want %v", got, want)
	}
	if r, err = spec.PresetRenderer("plain"); err != nil {
		t.Fatal(err)
	}
	if got, want := r.ConditionFields(), []string{"kind"}; !slices.Equal(got, want) {
		t.Errorf("one preset: ConditionFields = %v, want %v", got, want)
	}
}
