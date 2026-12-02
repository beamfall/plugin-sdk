package semver

import "testing"

func TestValid(t *testing.T) {
	for _, version := range []string{"0.0.0", "1.2.3-0", "1.2.3-01a", "1.2.3+007", "1.2.3-rc.1+build-5"} {
		if !Valid(version) {
			t.Errorf("Valid(%q) = false", version)
		}
	}
	for _, version := range []string{"", "v1.2.3", "01.2.3", "1.2", "1.2.3-", "1.2.3-rc.01", "1.2.3-rc..1", "1.2.3+build."} {
		if Valid(version) {
			t.Errorf("Valid(%q) = true", version)
		}
	}
}

// semverSign normalizes a Compare result to -1/0/1 so table cases can
// assert ordering without depending on the exact magnitudes the comparison
// arithmetic yields.
func semverSign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

// TestPreRelease: preRelease strips build metadata BEFORE cutting on the
// pre-release hyphen, so metadata identifiers that themselves contain "-"
// ("1.0.0+build-2") never fabricate a phantom pre-release.
func TestPreRelease(t *testing.T) {
	cases := []struct {
		name    string
		version string
		want    string
	}{
		{"plain release", "1.0.0", ""},
		{"pre-release", "1.0.0-rc.1", "rc.1"},
		{"build metadata only", "1.0.0+build", ""},
		{"build metadata containing a hyphen", "1.0.0+build-2", ""},
		{"pre-release plus build metadata", "1.0.0-rc.1+build", "rc.1"},
		{"pre-release plus hyphenated build metadata", "1.0.0-rc.1+build-2", "rc.1"},
		{"hyphen inside the pre-release itself", "1.0.0-alpha-beta", "alpha-beta"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := preRelease(tc.version); got != tc.want {
				t.Errorf("preRelease(%q) = %q, want %q", tc.version, got, tc.want)
			}
		})
	}
}

// TestCompareSemver exercises SemVer §11 precedence directly: release triples
// numerically, build metadata ignored, pre-release below release, numeric
// pre-release fields below alphanumeric ones, numerics numerically, and a
// shorter prefix of equal fields sorting lower.
func TestCompareSemver(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want int // sign of Compare(a, b)
	}{
		{"equal releases", "1.0.0", "1.0.0", 0},
		{"triple compares numerically", "1.2.0", "1.10.0", -1},
		{"patch orders after minor and major", "1.0.9", "1.0.10", -1},
		{"build metadata ignored", "1.0.0+build", "1.0.0", 0},
		{"build metadata containing a hyphen ignored", "1.0.0+build-2", "1.0.0", 0},
		{"hyphenated build metadata on both sides", "1.0.0+build-2", "1.0.0+other-9", 0},
		{"pre-release sorts below release", "1.0.0-rc.1", "1.0.0", -1},
		{"release sorts above pre-release", "1.0.0", "1.0.0-rc.1", 1},
		{"numeric pre-release field ranks below alphanumeric", "1.0.0-1", "1.0.0-alpha", -1},
		{"numeric pre-release fields compare numerically", "1.0.0-rc.9", "1.0.0-rc.10", -1},
		{"alphanumeric pre-release fields compare in ASCII order", "1.0.0-alpha", "1.0.0-beta", -1},
		{"shorter prefix of equal fields sorts lower", "1.0.0-rc", "1.0.0-rc.1", -1},
		{"equal pre-releases", "1.0.0-rc.1", "1.0.0-rc.1", 0},
		{"triple outranks pre-release presence", "1.0.1-rc.1", "1.0.0", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := semverSign(Compare(tc.a, tc.b)); got != tc.want {
				t.Errorf("Compare(%q, %q) sign = %d, want %d", tc.a, tc.b, got, tc.want)
			}
			if got := semverSign(Compare(tc.b, tc.a)); got != -tc.want {
				t.Errorf("Compare(%q, %q) sign = %d, want %d (antisymmetry)", tc.b, tc.a, got, -tc.want)
			}
		})
	}
}

// TestCompareSemverBeyondIntRange: version components and numeric pre-release
// fields are compared as exact decimal numbers. strconv.Atoi clamps an
// out-of-range value to the maximum int, so two distinct huge numbers used to
// compare equal, and a signed "-1" pre-release field (alphanumeric under
// SemVer §9, because it holds a hyphen) was read as the number -1.
func TestCompareSemverBeyondIntRange(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want int
	}{
		{"huge majors differ", "99999999999999999998.0.0", "99999999999999999999.0.0", -1},
		{"huge minors differ", "1.99999999999999999998.0", "1.99999999999999999999.0", -1},
		{"huge patches differ", "1.0.99999999999999999998", "1.0.99999999999999999999", -1},
		{"huge major outranks a small one", "99999999999999999999.0.0", "9.0.0", 1},
		{"huge numeric pre-release fields differ", "1.0.0-20260101123456789012", "1.0.0-20260101123456789013", -1},
		{"leading zeros do not change a component", "01.002.0003", "1.2.3", 0},
		{"signed field is alphanumeric, above any numeric field", "1.0.0-rc.9223372036854775807", "1.0.0-rc.-1", -1},
		{"signed fields compare in ASCII order", "1.0.0-rc.-1", "1.0.0-rc.-2", -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := semverSign(Compare(tc.a, tc.b)); got != tc.want {
				t.Errorf("Compare(%q, %q) sign = %d, want %d", tc.a, tc.b, got, tc.want)
			}
			if got := semverSign(Compare(tc.b, tc.a)); got != -tc.want {
				t.Errorf("Compare(%q, %q) sign = %d, want %d (antisymmetry)", tc.b, tc.a, got, -tc.want)
			}
		})
	}
}
