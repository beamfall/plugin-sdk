package sdk

import "testing"

// TestCompatibleWithSDKSemverPrecedence: CompatibleWithSDK end-to-end over the
// compareSemver/preRelease seams — build metadata (hyphenated or not) never
// moves a version relative to its bounds, pre-release precedence orders
// numerically, and a malformed sdkVersion is incompatible, never a panic.
func TestCompatibleWithSDKSemverPrecedence(t *testing.T) {
	base := Bundle{
		ID:           "smoke",
		Version:      "0.1.0",
		SDKFloor:     "1.0.0",
		SDKCeiling:   "1.0.0",
		DisplayName:  L("Smoke"),
		MediaLabel:   L("Item"),
		MediaClasses: []string{"video"},
		Layouts:      []LayoutSpec{{ID: "browse", Role: "browse"}},
	}
	cases := []struct {
		name           string
		floor, ceiling string
		sdkVersion     string
		want           bool
	}{
		{"hyphenated build metadata satisfies an equal floor", "1.0.0", "1.0.1", "1.0.0+build-2", true},
		{"hyphenated build metadata satisfies an equal ceiling", "1.0.0-rc.1", "1.0.0", "1.0.0+build-2", true},
		{"plain build metadata satisfies an equal floor", "1.0.0", "1.0.1", "1.0.0+build", true},
		{"numeric pre-release fields compare numerically against a floor", "1.0.0-rc.10", "1.0.0", "1.0.0-rc.9", false},
		{"equal numeric pre-release meets its floor", "1.0.0-rc.10", "1.0.0", "1.0.0-rc.10", true},
		{"shorter pre-release prefix misses the longer floor", "1.0.0-rc.1", "1.0.0", "1.0.0-rc", false},
		{"malformed sdk version is incompatible", "1.0.0", "2.0.0", "not-semver", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := base
			b.SDKFloor = tc.floor
			b.SDKCeiling = tc.ceiling
			if got := CompatibleWithSDK(b, tc.sdkVersion); got != tc.want {
				t.Errorf("CompatibleWithSDK(floor=%q, ceiling=%q, sdkVersion=%q) = %v, want %v",
					tc.floor, tc.ceiling, tc.sdkVersion, got, tc.want)
			}
		})
	}
}

// TestValidateSDKCompatibilityHugeMajors: a floor and ceiling whose majors are
// distinct but beyond the int range are two supported majors, not one, and a
// floor newer than its ceiling is refused whatever the magnitude.
func TestValidateSDKCompatibilityHugeMajors(t *testing.T) {
	bundle := func(floor, ceiling string) Bundle {
		return Bundle{ID: "smoke", SDKFloor: floor, SDKCeiling: ceiling}
	}
	if err := validateSDKCompatibility(bundle("99999999999999999998.0.0", "99999999999999999999.0.0")); err == nil {
		t.Error("distinct huge majors were accepted as one supported major")
	}
	if err := validateSDKCompatibility(bundle("1.0.0-20260101123456789013", "1.0.0-20260101123456789012")); err == nil {
		t.Error("a floor newer than the ceiling was accepted")
	}
	if err := validateSDKCompatibility(bundle("1.0.0-20260101123456789012", "1.0.0-20260101123456789013")); err != nil {
		t.Errorf("floor older than ceiling refused: %v", err)
	}
}
