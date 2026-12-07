package sdk

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func extensionBundleBase(id ID) Bundle {
	return Bundle{
		ID:           id,
		Version:      "0.1.0",
		SDKFloor:     Version,
		SDKCeiling:   Version,
		DisplayName:  L("Plugin " + string(id)),
		MediaLabel:   L("Item"),
		MediaClasses: []string{"audio"},
		Layouts:      []LayoutSpec{{ID: "browse", Role: "browse"}},
	}
}

func testPermissionSpec(t *testing.T, kind string) PermissionSpec {
	t.Helper()
	policy, ok := PermissionPolicyFor(kind)
	if !ok {
		t.Fatalf("missing permission policy for %q", kind)
	}
	return PermissionSpec{
		Kind:        kind,
		Label:       policy.Label,
		Description: policy.Description,
		HighRisk:    policy.HighRisk,
	}
}

func validParentExtensionBundle(t *testing.T) Bundle {
	t.Helper()
	b := extensionBundleBase("parent-plugin")
	b.Permissions = []PermissionSpec{
		testPermissionSpec(t, "plugin-job"),
		testPermissionSpec(t, "status-write"),
	}
	b.ExtensionPoints = []ExtensionPointSpec{{
		ID:                 "speech-provider",
		Interface:          "beamfall.speech.tts-v1",
		APIFloor:           "1.0.0",
		APICeiling:         "1.2.0",
		DisplayName:        LocaleString{"en": "Speech Provider", "fr": "Fournisseur vocal"},
		Description:        L("Synthesizes spoken narration."),
		InputFields:        []ConfigFieldSpec{{Name: "voice-id", Type: "text", Label: L("Voice ID"), Required: true}},
		OutputFields:       []ConfigFieldSpec{{Name: "sample-rate", Type: "number", Label: L("Sample rate")}},
		PermissionCeiling:  []string{"plugin-job", "status-write"},
		MaxChildren:        2,
		MaxPayloadBytes:    64 << 10,
		CallTimeoutSeconds: 30,
		MaxConcurrentCalls: 4,
		ResourceCeiling: &ResourceSpec{
			CPUUnits:        4,
			MemoryBytes:     4 << 30,
			ScratchBytes:    8 << 30,
			WallTimeSeconds: 3600,
			GPU:             "optional",
		},
	}}
	return b
}

func validChildExtensionBundle(t *testing.T, id ID) Bundle {
	t.Helper()
	b := extensionBundleBase(id)
	b.Permissions = []PermissionSpec{
		testPermissionSpec(t, "plugin-job"),
	}
	b.Extends = &ExtensionBindingSpec{
		ParentPluginID:       "parent-plugin",
		ExtensionPointID:     "speech-provider",
		Interface:            "beamfall.speech.tts-v1",
		InterfaceVersion:     "1.1.0",
		RequestedPermissions: []string{"plugin-job"},
		RequiredResources: &ResourceSpec{
			CPUUnits:        2,
			MemoryBytes:     2 << 30,
			ScratchBytes:    4 << 30,
			WallTimeSeconds: 1800,
			GPU:             "none",
		},
	}
	return b
}

func TestExtensionBoundsConstantsAndSchemaNames(t *testing.T) {
	if MaxExtensionPoints != 16 {
		t.Fatalf("MaxExtensionPoints = %d, want 16", MaxExtensionPoints)
	}
	if MaxExtensionChildren != 16 {
		t.Fatalf("MaxExtensionChildren = %d, want 16", MaxExtensionChildren)
	}
	if MaxExtensionPayloadBytes != 256<<10 {
		t.Fatalf("MaxExtensionPayloadBytes = %d, want %d", MaxExtensionPayloadBytes, 256<<10)
	}
	if MaxExtensionTimeoutSeconds != 60 {
		t.Fatalf("MaxExtensionTimeoutSeconds = %d, want 60", MaxExtensionTimeoutSeconds)
	}
	if MaxExtensionConcurrentCalls != 8 {
		t.Fatalf("MaxExtensionConcurrentCalls = %d, want 8", MaxExtensionConcurrentCalls)
	}
	if MaxExtensionInterfaceLength != 128 {
		t.Fatalf("MaxExtensionInterfaceLength = %d, want 128", MaxExtensionInterfaceLength)
	}

	restricted := []string{"author", "publisher", "vendor", "provenance", "authority", "signature", "trust"}
	for _, typ := range []reflect.Type{
		reflect.TypeOf(Bundle{}),
		reflect.TypeOf(ExtensionPointSpec{}),
		reflect.TypeOf(ExtensionBindingSpec{}),
	} {
		for i := 0; i < typ.NumField(); i++ {
			lower := strings.ToLower(typ.Field(i).Name)
			for _, bad := range restricted {
				if strings.Contains(lower, bad) {
					t.Fatalf("%s.%s contains restricted substring %q", typ.Name(), typ.Field(i).Name, bad)
				}
			}
		}
	}
}

func TestValidateBundleExtensionsHappyPathAndJSON(t *testing.T) {
	parent := validParentExtensionBundle(t)
	child := validChildExtensionBundle(t, "child-voice")
	if err := ValidateBundle(parent); err != nil {
		t.Fatalf("ValidateBundle rejected valid parent: %v", err)
	}
	if err := ValidateBundle(child); err != nil {
		t.Fatalf("ValidateBundle rejected valid child: %v", err)
	}
	if err := ValidateBundles([]Bundle{parent, child}); err != nil {
		t.Fatalf("ValidateBundles rejected valid parent+child: %v", err)
	}

	// Child alone (parent absent from bundle set) validates cleanly.
	if err := ValidateBundles([]Bundle{child}); err != nil {
		t.Fatalf("ValidateBundles rejected child when parent absent: %v", err)
	}

	// Minimal parent without optional DisplayName/Description/Fields/Permissions/ResourceCeiling.
	minimalParent := extensionBundleBase("min-parent")
	minimalParent.ExtensionPoints = []ExtensionPointSpec{{
		ID:                 "slot",
		Interface:          strings.Repeat("a", MaxExtensionInterfaceLength),
		APIFloor:           "0.1.0",
		APICeiling:         "0.1.0",
		InputFields:        []ConfigFieldSpec{{Name: "mode", Type: "text", Label: L("Mode")}},
		OutputFields:       []ConfigFieldSpec{{Name: "mode", Type: "text", Label: L("Mode")}},
		MaxChildren:        MaxExtensionChildren,
		MaxPayloadBytes:    MaxExtensionPayloadBytes,
		CallTimeoutSeconds: MaxExtensionTimeoutSeconds,
		MaxConcurrentCalls: MaxExtensionConcurrentCalls,
	}}
	minimalChild := extensionBundleBase("min-child")
	minimalChild.Extends = &ExtensionBindingSpec{
		ParentPluginID:   "min-parent",
		ExtensionPointID: "slot",
		Interface:        strings.Repeat("a", MaxExtensionInterfaceLength),
		InterfaceVersion: "0.1.0",
	}
	if err := ValidateBundles([]Bundle{minimalParent, minimalChild}); err != nil {
		t.Fatalf("ValidateBundles rejected minimal parent+child: %v", err)
	}

	// Parent with multiple slots and ResourceCeiling set while child RequiredResources is nil.
	multiSlotParent := validParentExtensionBundle(t)
	secondSlot := multiSlotParent.ExtensionPoints[0]
	secondSlot.ID = "second-slot"
	secondSlot.Interface = "beamfall.second.v1"
	multiSlotParent.ExtensionPoints = append(multiSlotParent.ExtensionPoints, secondSlot)
	nilResourceChild := validChildExtensionBundle(t, "nil-res-child")
	nilResourceChild.Extends.ExtensionPointID = "second-slot"
	nilResourceChild.Extends.Interface = "beamfall.second.v1"
	nilResourceChild.Extends.RequiredResources = nil
	if err := ValidateBundles([]Bundle{multiSlotParent, nilResourceChild}); err != nil {
		t.Fatalf("ValidateBundles rejected multi-slot nil-resource child: %v", err)
	}

	if gpuPostureRank("unexpected") <= gpuPostureRank("required") {
		t.Fatal("gpuPostureRank must fail closed above required for unknown values")
	}

	// JSON omitempty: empty Bundle omits ExtensionPoints and Extends.
	plainRaw, err := json.Marshal(extensionBundleBase("plain"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plainRaw), "ExtensionPoints") || strings.Contains(string(plainRaw), "Extends") {
		t.Fatalf("unused extension fields appeared in JSON: %s", plainRaw)
	}

	// JSON round-trip preserves full parent and child extension fields and omits nil resource specs.
	minRaw, err := json.Marshal(minimalParent)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(minRaw), "ResourceCeiling") {
		t.Fatalf("nil ResourceCeiling appeared in JSON: %s", minRaw)
	}
	minChildRaw, err := json.Marshal(minimalChild)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(minChildRaw), "RequiredResources") {
		t.Fatalf("nil RequiredResources appeared in JSON: %s", minChildRaw)
	}

	fullRaw, err := json.Marshal(parent)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Bundle
	if err := json.Unmarshal(fullRaw, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded.ExtensionPoints, parent.ExtensionPoints) {
		t.Fatalf("parent ExtensionPoints round-trip mismatch:\ngot  %+v\nwant %+v", decoded.ExtensionPoints, parent.ExtensionPoints)
	}
}

func TestValidateBundleExtensionPointErrors(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Bundle)
		want   string
	}{
		{
			name: "depth-1 violation",
			mutate: func(b *Bundle) {
				b.Extends = &ExtensionBindingSpec{
					ParentPluginID:   "other",
					ExtensionPointID: "slot",
					Interface:        "beamfall.ext",
					InterfaceVersion: "1.0.0",
				}
			},
			want: "must not declare extension points",
		},
		{
			name: "too many extension points",
			mutate: func(b *Bundle) {
				slot := b.ExtensionPoints[0]
				b.ExtensionPoints = nil
				for i := 0; i <= MaxExtensionPoints; i++ {
					copySlot := slot
					copySlot.ID = "slot-" + string(rune('a'+i))
					b.ExtensionPoints = append(b.ExtensionPoints, copySlot)
				}
			},
			want: "at most 16 extension points",
		},
		{
			name:   "bad slot ID",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].ID = "Bad_ID" },
			want:   "must be a lowercase slug",
		},
		{
			name: "duplicate slot ID",
			mutate: func(b *Bundle) {
				b.ExtensionPoints = append(b.ExtensionPoints, b.ExtensionPoints[0])
			},
			want: "duplicate extension point ID",
		},
		{
			name:   "empty interface",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].Interface = "" },
			want:   "interface:",
		},
		{
			name:   "bad interface chars",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].Interface = "beamfall.Speech_V1" },
			want:   "interface:",
		},
		{
			name:   "interface consecutive dots",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].Interface = "beamfall..speech" },
			want:   "interface:",
		},
		{
			name:   "interface leading dash",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].Interface = "-beamfall.speech" },
			want:   "interface:",
		},
		{
			name:   "interface too long",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].Interface = strings.Repeat("a", MaxExtensionInterfaceLength+1) },
			want:   "interface:",
		},
		{
			name:   "invalid APIFloor",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].APIFloor = "v1.0.0" },
			want:   "API floor",
		},
		{
			name:   "leading zero APIFloor",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].APIFloor = "01.0.0" },
			want:   "API floor",
		},
		{
			name:   "invalid APICeiling",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].APICeiling = "1.2" },
			want:   "API ceiling",
		},
		{
			name: "cross major API range",
			mutate: func(b *Bundle) {
				b.ExtensionPoints[0].APIFloor = "1.0.0"
				b.ExtensionPoints[0].APICeiling = "2.0.0"
			},
			want: "must share one major version",
		},
		{
			name: "inverted API range",
			mutate: func(b *Bundle) {
				b.ExtensionPoints[0].APIFloor = "1.3.0"
				b.ExtensionPoints[0].APICeiling = "1.2.0"
			},
			want: "is newer than API ceiling",
		},
		{
			name:   "invalid display name locale",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].DisplayName = LocaleString{"fr": "Voix"} },
			want:   "display name:",
		},
		{
			name:   "invalid description locale",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].Description = LocaleString{"en": "Ok", "FR": "Bad"} },
			want:   "description:",
		},
		{
			name:   "invalid input field",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].InputFields[0].Type = "bogus" },
			want:   "input field",
		},
		{
			name: "duplicate input field",
			mutate: func(b *Bundle) {
				b.ExtensionPoints[0].InputFields = append(b.ExtensionPoints[0].InputFields, b.ExtensionPoints[0].InputFields[0])
			},
			want: "declares duplicate field",
		},
		{
			name:   "invalid output field",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].OutputFields[0].Label = nil },
			want:   "output field",
		},
		{
			name: "duplicate output field",
			mutate: func(b *Bundle) {
				b.ExtensionPoints[0].OutputFields = append(b.ExtensionPoints[0].OutputFields, b.ExtensionPoints[0].OutputFields[0])
			},
			want: "declares duplicate field",
		},
		{
			name:   "unknown permission in ceiling",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].PermissionCeiling = []string{"not-a-permission"} },
			want:   "is not in",
		},
		{
			name:   "duplicate permission in ceiling",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].PermissionCeiling = []string{"plugin-job", "plugin-job"} },
			want:   "duplicates permission",
		},
		{
			name: "undeclared permission in ceiling",
			mutate: func(b *Bundle) {
				b.ExtensionPoints[0].PermissionCeiling = []string{"read-catalog"}
			},
			want: "is not declared in bundle Permissions",
		},
		{
			name:   "zero max children",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].MaxChildren = 0 },
			want:   "max children",
		},
		{
			name:   "over max children",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].MaxChildren = MaxExtensionChildren + 1 },
			want:   "max children",
		},
		{
			name:   "zero max payload bytes",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].MaxPayloadBytes = 0 },
			want:   "max payload bytes",
		},
		{
			name:   "over max payload bytes",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].MaxPayloadBytes = MaxExtensionPayloadBytes + 1 },
			want:   "max payload bytes",
		},
		{
			name:   "zero timeout seconds",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].CallTimeoutSeconds = 0 },
			want:   "call timeout seconds",
		},
		{
			name:   "over max timeout seconds",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].CallTimeoutSeconds = MaxExtensionTimeoutSeconds + 1 },
			want:   "call timeout seconds",
		},
		{
			name:   "zero concurrent calls",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].MaxConcurrentCalls = 0 },
			want:   "max concurrent calls",
		},
		{
			name:   "over max concurrent calls",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].MaxConcurrentCalls = MaxExtensionConcurrentCalls + 1 },
			want:   "max concurrent calls",
		},
		{
			name:   "invalid resource ceiling CPU",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].ResourceCeiling.CPUUnits = 0 },
			want:   "resource ceiling:",
		},
		{
			name:   "invalid resource ceiling GPU",
			mutate: func(b *Bundle) { b.ExtensionPoints[0].ResourceCeiling.GPU = "always" },
			want:   "resource ceiling:",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := validParentExtensionBundle(t)
			tc.mutate(&b)
			wantBundleError(t, b, tc.want)
		})
	}
}

func TestValidateBundleExtensionBindingErrors(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Bundle)
		want   string
	}{
		{
			name:   "bad parent ID",
			mutate: func(b *Bundle) { b.Extends.ParentPluginID = "Parent_Plugin" },
			want:   "must be a lowercase slug",
		},
		{
			name:   "self extension",
			mutate: func(b *Bundle) { b.Extends.ParentPluginID = b.ID },
			want:   "cannot extend itself",
		},
		{
			name:   "bad extension point ID",
			mutate: func(b *Bundle) { b.Extends.ExtensionPointID = "" },
			want:   "extension point ID",
		},
		{
			name:   "bad interface",
			mutate: func(b *Bundle) { b.Extends.Interface = "Bad.Interface" },
			want:   "extension interface:",
		},
		{
			name:   "overlong interface",
			mutate: func(b *Bundle) { b.Extends.Interface = strings.Repeat("a", MaxExtensionInterfaceLength+1) },
			want:   "extension interface:",
		},
		{
			name:   "bad interface version",
			mutate: func(b *Bundle) { b.Extends.InterfaceVersion = "1.1" },
			want:   "must be semver",
		},
		{
			name:   "unknown requested permission",
			mutate: func(b *Bundle) { b.Extends.RequestedPermissions = []string{"bogus"} },
			want:   "is not in",
		},
		{
			name:   "duplicate requested permission",
			mutate: func(b *Bundle) { b.Extends.RequestedPermissions = []string{"plugin-job", "plugin-job"} },
			want:   "duplicates permission",
		},
		{
			name:   "undeclared requested permission",
			mutate: func(b *Bundle) { b.Extends.RequestedPermissions = []string{"status-write"} },
			want:   "is not declared in bundle Permissions",
		},
		{
			name:   "invalid required resources",
			mutate: func(b *Bundle) { b.Extends.RequiredResources.MemoryBytes = 0 },
			want:   "required resources:",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := validChildExtensionBundle(t, "child-voice")
			tc.mutate(&b)
			wantBundleError(t, b, tc.want)
		})
	}
}

func TestValidateBundlesExtensionsCrossBundle(t *testing.T) {
	t.Run("semver boundaries and GPU postures accepted", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			version  string
			slotGPU  string
			childGPU string
		}{
			{"at floor none<=none", "1.0.0", "none", "none"},
			{"at ceiling build metadata optional<=optional", "1.2.0+build.7", "optional", "optional"},
			{"none<=optional", "1.1.0", "optional", "none"},
			{"required<=required", "1.0.5", "required", "required"},
			{"optional<=required", "1.0.5", "required", "optional"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				parent := validParentExtensionBundle(t)
				parent.ExtensionPoints[0].ResourceCeiling.GPU = tc.slotGPU
				child := validChildExtensionBundle(t, "child-a")
				child.Extends.InterfaceVersion = tc.version
				child.Extends.RequiredResources.GPU = tc.childGPU
				if err := ValidateBundles([]Bundle{parent, child}); err != nil {
					t.Fatalf("ValidateBundles rejected valid pair: %v", err)
				}
			})
		}
	})

	t.Run("max children at exact limit passes, exceeding fails", func(t *testing.T) {
		parent := validParentExtensionBundle(t)
		parent.ExtensionPoints[0].MaxChildren = 2
		c1 := validChildExtensionBundle(t, "child-1")
		c2 := validChildExtensionBundle(t, "child-2")
		if err := ValidateBundles([]Bundle{parent, c1, c2}); err != nil {
			t.Fatalf("ValidateBundles rejected 2/2 children: %v", err)
		}
		c3 := validChildExtensionBundle(t, "child-3")
		err := ValidateBundles([]Bundle{parent, c1, c2, c3})
		if err == nil || !strings.Contains(err.Error(), "exceeds maximum 2 children") {
			t.Fatalf("ValidateBundles error = %v, want max children error", err)
		}
	})

	t.Run("absent parent exceeding global MaxExtensionChildren fails", func(t *testing.T) {
		var children []Bundle
		for i := 0; i <= MaxExtensionChildren; i++ {
			children = append(children, validChildExtensionBundle(t, ID("child-"+string(rune('a'+i)))))
		}
		err := ValidateBundles(children)
		if err == nil || !strings.Contains(err.Error(), "exceeds maximum") {
			t.Fatalf("ValidateBundles error = %v, want global max children error", err)
		}
	})

	t.Run("parent slot compatibility errors", func(t *testing.T) {
		cases := []struct {
			name   string
			mutate func(parent, child *Bundle)
			want   string
		}{
			{
				name:   "missing extension point on parent",
				mutate: func(_, child *Bundle) { child.Extends.ExtensionPointID = "missing-slot" },
				want:   "is not declared on parent plugin",
			},
			{
				name:   "interface mismatch",
				mutate: func(_, child *Bundle) { child.Extends.Interface = "beamfall.speech.other" },
				want:   "does not match parent",
			},
			{
				name:   "version below floor",
				mutate: func(_, child *Bundle) { child.Extends.InterfaceVersion = "0.9.0" },
				want:   "is outside parent",
			},
			{
				name:   "prerelease below release floor",
				mutate: func(_, child *Bundle) { child.Extends.InterfaceVersion = "1.0.0-rc.1" },
				want:   "is outside parent",
			},
			{
				name:   "version above ceiling",
				mutate: func(_, child *Bundle) { child.Extends.InterfaceVersion = "1.2.1" },
				want:   "is outside parent",
			},
			{
				name:   "version cross major",
				mutate: func(_, child *Bundle) { child.Extends.InterfaceVersion = "2.0.0" },
				want:   "is outside parent",
			},
			{
				name: "permission exceeds slot ceiling",
				mutate: func(parent, child *Bundle) {
					parent.ExtensionPoints[0].PermissionCeiling = []string{"status-write"}
					child.Permissions = []PermissionSpec{testPermissionSpec(t, "plugin-job")}
					child.Extends.RequestedPermissions = []string{"plugin-job"}
				},
				want: "exceeds parent",
			},
			{
				name: "resources requested when slot has no ceiling",
				mutate: func(parent, _ *Bundle) {
					parent.ExtensionPoints[0].ResourceCeiling = nil
				},
				want: "without a resource ceiling",
			},
			{
				name:   "CPU exceeds ceiling",
				mutate: func(_, child *Bundle) { child.Extends.RequiredResources.CPUUnits = 5 },
				want:   "required resources exceed",
			},
			{
				name:   "memory exceeds ceiling",
				mutate: func(_, child *Bundle) { child.Extends.RequiredResources.MemoryBytes = 5 << 30 },
				want:   "required resources exceed",
			},
			{
				name:   "scratch exceeds ceiling",
				mutate: func(_, child *Bundle) { child.Extends.RequiredResources.ScratchBytes = 9 << 30 },
				want:   "required resources exceed",
			},
			{
				name:   "wall time exceeds ceiling",
				mutate: func(_, child *Bundle) { child.Extends.RequiredResources.WallTimeSeconds = 3601 },
				want:   "required resources exceed",
			},
			{
				name: "GPU optional exceeds none",
				mutate: func(parent, child *Bundle) {
					parent.ExtensionPoints[0].ResourceCeiling.GPU = "none"
					child.Extends.RequiredResources.GPU = "optional"
				},
				want: "required resources exceed",
			},
			{
				name: "GPU required exceeds optional",
				mutate: func(parent, child *Bundle) {
					parent.ExtensionPoints[0].ResourceCeiling.GPU = "optional"
					child.Extends.RequiredResources.GPU = "required"
				},
				want: "required resources exceed",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				parent := validParentExtensionBundle(t)
				child := validChildExtensionBundle(t, "child-voice")
				tc.mutate(&parent, &child)
				err := ValidateBundles([]Bundle{parent, child})
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("ValidateBundles error = %v, want error containing %q", err, tc.want)
				}
			})
		}
	})

	t.Run("cycles fail closed", func(t *testing.T) {
		a := validChildExtensionBundle(t, "plugin-a")
		a.Extends.ParentPluginID = "plugin-b"
		b := validChildExtensionBundle(t, "plugin-b")
		b.Extends.ParentPluginID = "plugin-a"
		err := ValidateBundles([]Bundle{a, b})
		if err == nil || !strings.Contains(err.Error(), "extension cycle detected") {
			t.Fatalf("2-node cycle error = %v, want cycle error", err)
		}

		c := validChildExtensionBundle(t, "plugin-c")
		b.Extends.ParentPluginID = "plugin-c"
		c.Extends.ParentPluginID = "plugin-a"
		err = ValidateBundles([]Bundle{a, b, c})
		if err == nil || !strings.Contains(err.Error(), "extension cycle detected") {
			t.Fatalf("3-node cycle error = %v, want cycle error", err)
		}

		// Non-cycle parent-absent branch alongside a 2-node cycle still catches the cycle.
		d := validChildExtensionBundle(t, "plugin-d")
		d.Extends.ParentPluginID = "plugin-a"
		b.Extends.ParentPluginID = "plugin-a"
		err = ValidateBundles([]Bundle{d, a, b})
		if err == nil || !strings.Contains(err.Error(), "extension cycle detected") {
			t.Fatalf("cycle with tail error = %v, want cycle error", err)
		}
	})

	t.Run("depth-2 chain fails because middle child cannot declare slots", func(t *testing.T) {
		root := validParentExtensionBundle(t)
		mid := validChildExtensionBundle(t, "mid-plugin")
		leaf := validChildExtensionBundle(t, "leaf-plugin")
		leaf.Extends.ParentPluginID = mid.ID
		err := ValidateBundles([]Bundle{root, mid, leaf})
		if err == nil || !strings.Contains(err.Error(), "is not declared on parent plugin") {
			t.Fatalf("depth-2 chain error = %v, want undeclared extension point error", err)
		}
	})
}
