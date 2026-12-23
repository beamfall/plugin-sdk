package sdk

import (
	"math"
	"strings"
	"testing"
)

func floatPtr(v float64) *float64 { return &v }

func TestConfigScopesAndHelpers(t *testing.T) {
	scopes := ConfigScopes()
	if strings.Join(scopes, ",") != "server,library,profile" {
		t.Fatalf("ConfigScopes() = %v", scopes)
	}
	scopes[0] = "mutated"
	if ConfigScopes()[0] != "server" {
		t.Fatal("ConfigScopes must return a copy")
	}

	def := ConfigFieldSpec{Name: "endpoint", Type: "url", Label: L("Endpoint")}
	if eff := EffectiveConfigScopes(def); strings.Join(eff, ",") != "server" {
		t.Fatalf("default EffectiveConfigScopes = %v, want [server]", eff)
	}
	if !ConfigFieldAllowsScope(def, "server") || ConfigFieldAllowsScope(def, "library") {
		t.Fatal("default field should only allow server scope")
	}

	multi := ConfigFieldSpec{Name: "lang", Type: "text", Label: L("Lang"), Scopes: []string{"server", "library"}}
	if !ConfigFieldAllowsScope(multi, "library") || ConfigFieldAllowsScope(multi, "profile") {
		t.Fatal("scoped allowance mismatch")
	}
}

func TestValidateConfigFieldValue(t *testing.T) {
	reqField := ConfigFieldSpec{Name: "mode", Type: "text", Label: L("Mode"), Required: true}
	if err := ValidateConfigFieldValue(reqField, ""); err == nil {
		t.Fatal("expected error for empty required value")
	}
	optField := ConfigFieldSpec{Name: "opt", Type: "text", Label: L("Opt")}
	if err := ValidateConfigFieldValue(optField, ""); err != nil {
		t.Fatalf("empty optional value failed: %v", err)
	}

	numField := ConfigFieldSpec{
		Name:    "limit",
		Type:    "number",
		Label:   L("Limit"),
		Min:     floatPtr(1),
		Max:     floatPtr(10),
		Options: []ConfigOption{{Value: "5", Label: L("5")}, {Value: "10", Label: L("10")}},
	}
	if err := ValidateConfigFieldValue(numField, "5"); err != nil {
		t.Fatalf("valid option number failed: %v", err)
	}
	if err := ValidateConfigFieldValue(numField, "7"); err == nil {
		t.Fatal("expected non-option error")
	}

	bounded := ConfigFieldSpec{Name: "limit", Type: "number", Label: L("Limit"), Min: floatPtr(1), Max: floatPtr(10)}
	if err := ValidateConfigFieldValue(bounded, "0"); err == nil {
		t.Fatal("expected min error")
	}
	if err := ValidateConfigFieldValue(bounded, "11"); err == nil {
		t.Fatal("expected max error")
	}
	if err := ValidateConfigFieldValue(bounded, "NaN"); err == nil {
		t.Fatal("expected NaN error")
	}

	textField := ConfigFieldSpec{
		Name:      "code",
		Type:      "text",
		Label:     L("Code"),
		MaxLength: 4,
		Pattern:   `^[a-z]+$`,
	}
	if err := ValidateConfigFieldValue(textField, "abc"); err != nil {
		t.Fatalf("valid text failed: %v", err)
	}
	if err := ValidateConfigFieldValue(textField, "abcdef"); err == nil {
		t.Fatal("expected maxLength error")
	}
	if err := ValidateConfigFieldValue(textField, "AB1"); err == nil {
		t.Fatal("expected pattern error")
	}

	urlField := ConfigFieldSpec{Name: "site", Type: "url", Label: L("Site")}
	if err := ValidateConfigFieldValue(urlField, "ftp://bad.example"); err == nil {
		t.Fatal("expected url scheme error")
	}
	flagField := ConfigFieldSpec{Name: "enabled", Type: "flag", Label: L("Enabled")}
	if err := ValidateConfigFieldValue(flagField, "maybe"); err == nil {
		t.Fatal("expected flag error")
	}
	dateField := ConfigFieldSpec{Name: "since", Type: "date", Label: L("Since")}
	if err := ValidateConfigFieldValue(dateField, "2026-01-02"); err != nil {
		t.Fatalf("valid date failed: %v", err)
	}
	if err := ValidateConfigFieldValue(dateField, "not-a-date"); err == nil {
		t.Fatal("expected date error")
	}

	durationField := ConfigFieldSpec{Name: "runtime", Type: "duration", Label: L("Runtime")}
	if err := ValidateConfigFieldValue(durationField, "60000"); err != nil {
		t.Fatalf("valid duration failed: %v", err)
	}
	if err := ValidateConfigFieldValue(durationField, "not-a-duration"); err == nil {
		t.Fatal("expected duration error")
	}
	if err := ValidateConfigFieldValue(durationField, "NaN"); err == nil {
		t.Fatal("expected NaN duration error")
	}

	geoField := ConfigFieldSpec{Name: "location", Type: "geo", Label: L("Location")}
	if err := ValidateConfigFieldValue(geoField, "37.7749,-122.4194"); err != nil {
		t.Fatalf("valid geo failed: %v", err)
	}
}

func TestValidateBundleRichConfigFields(t *testing.T) {
	b := validBundle()
	b.ConfigFields = []ConfigFieldSpec{
		{
			Name:        "mode",
			Type:        "text",
			Label:       L("Mode"),
			Description: L("Operating mode"),
			Group:       "general",
			Scopes:      []string{"server", "library"},
			Default:     "auto",
			Options: []ConfigOption{
				{Value: "auto", Label: L("Auto")},
				{Value: "custom", Label: L("Custom")},
			},
		},
		{
			Name:        "retries",
			Type:        "number",
			Label:       L("Retries"),
			Group:       "general",
			Advanced:    true,
			Min:         floatPtr(1),
			Max:         floatPtr(5),
			Default:     "3",
			VisibleWhen: &ConfigCondition{Field: "mode", Equals: "custom"},
		},
		{
			Name:      "tag",
			Type:      "text",
			Label:     L("Tag"),
			MaxLength: 16,
			Pattern:   `^[a-z0-9-]+$`,
			Default:   "main",
		},
		{
			Name:    "timeout-ms",
			Type:    "duration",
			Label:   L("Timeout"),
			Default: "30000",
			Options: []ConfigOption{
				{Value: "15000", Label: L("15s")},
				{Value: "30000", Label: L("30s")},
			},
		},
		{
			Name:    "origin",
			Type:    "geo",
			Label:   L("Origin"),
			Default: "37.7749,-122.4194",
		},
	}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("valid rich config bundle rejected: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*Bundle)
		want   string
	}{
		{
			name: "invalid scope",
			mutate: func(b *Bundle) {
				b.ConfigFields[0].Scopes = []string{"device"}
			},
			want: `scope "device"`,
		},
		{
			name: "duplicate scope",
			mutate: func(b *Bundle) {
				b.ConfigFields[0].Scopes = []string{"server", "server"}
			},
			want: `duplicates scope "server"`,
		},
		{
			name: "invalid group",
			mutate: func(b *Bundle) {
				b.ConfigFields[0].Group = "Bad Group"
			},
			want: `must be a lowercase slug`,
		},
		{
			name: "min greater than max",
			mutate: func(b *Bundle) {
				b.ConfigFields[1].Min = floatPtr(10)
			},
			want: `exceeds max`,
		},
		{
			name: "min on text field",
			mutate: func(b *Bundle) {
				b.ConfigFields[2].Min = floatPtr(1)
			},
			want: `only valid on number fields`,
		},
		{
			name: "nan max",
			mutate: func(b *Bundle) {
				nan := math.NaN()
				b.ConfigFields[1].Max = &nan
			},
			want: `finite number`,
		},
		{
			name: "pattern on non-text",
			mutate: func(b *Bundle) {
				b.ConfigFields[1].Pattern = "^[0-9]+$"
			},
			want: `only valid on text fields`,
		},
		{
			name: "bad regex pattern",
			mutate: func(b *Bundle) {
				b.ConfigFields[2].Pattern = "["
			},
			want: `pattern is invalid`,
		},
		{
			name: "maxLength out of range",
			mutate: func(b *Bundle) {
				b.ConfigFields[2].MaxLength = 5000
			},
			want: `maxLength 5000`,
		},
		{
			name: "maxLength on flag",
			mutate: func(b *Bundle) {
				b.ConfigFields = append(b.ConfigFields, ConfigFieldSpec{Name: "flag", Type: "flag", Label: L("Flag"), MaxLength: 5})
			},
			want: `only valid on text or url fields`,
		},
		{
			name: "default outside min/max",
			mutate: func(b *Bundle) {
				b.ConfigFields[1].Default = "9"
			},
			want: `default "9" invalid`,
		},
		{
			name: "self visibleWhen",
			mutate: func(b *Bundle) {
				b.ConfigFields[1].VisibleWhen = &ConfigCondition{Field: "retries", Equals: "3"}
			},
			want: `cannot reference itself`,
		},
		{
			name: "undeclared visibleWhen target",
			mutate: func(b *Bundle) {
				b.ConfigFields[1].VisibleWhen = &ConfigCondition{Field: "missing", Equals: "1"}
			},
			want: `undeclared field "missing"`,
		},
		{
			name: "visibleWhen type mismatch",
			mutate: func(b *Bundle) {
				b.ConfigFields[0].VisibleWhen = &ConfigCondition{Field: "retries", Equals: "not-a-number"}
			},
			want: `visibleWhen equals`,
		},
		{
			name: "visibleWhen cycle",
			mutate: func(b *Bundle) {
				b.ConfigFields[0].VisibleWhen = &ConfigCondition{Field: "retries", Equals: "3"}
			},
			want: `visibility cycle`,
		},
		{
			name: "action input visibleWhen cycle",
			mutate: func(b *Bundle) {
				b.Actions = []ActionSpec{{
					ID:    "run",
					Label: L("Run"),
					InputFields: []ConfigFieldSpec{
						{Name: "a", Type: "text", Label: L("A"), VisibleWhen: &ConfigCondition{Field: "b", Equals: "1"}},
						{Name: "b", Type: "text", Label: L("B"), VisibleWhen: &ConfigCondition{Field: "a", Equals: "1"}},
					},
				}}
			},
			want: `visibility cycle`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cand := validBundle()
			cand.ConfigFields = append([]ConfigFieldSpec(nil), b.ConfigFields...)
			tc.mutate(&cand)
			wantBundleError(t, cand, tc.want)
		})
	}
}
