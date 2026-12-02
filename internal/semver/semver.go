// Package semver provides release validation and precedence for the SDK.
package semver

import (
	"regexp"
	"strings"
)

var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

// Valid reports whether v is a complete SemVer 2.0 version.
func Valid(v string) bool {
	if !versionPattern.MatchString(v) {
		return false
	}
	for part := range strings.SplitSeq(preRelease(v), ".") {
		if len(part) > 1 && part[0] == '0' && isDigits(part) {
			return false
		}
	}
	return true
}

// Compare orders two semver strings per SemVer §11 precedence: first by
// the numeric release triple (major.minor.patch), then — when the triples are
// equal — a version WITH a pre-release suffix sorts BEFORE the same triple
// without one, and two pre-releases of the same triple compare field-by-field
// by dot-separated identifier rules (numeric identifiers compare numerically
// and rank below alphanumeric ones, which compare in ASCII order; a shorter
// prefix of otherwise-equal fields sorts lower). Build metadata (+…) is always
// ignored. Inputs must have SemVer's three-component form. Returns <0, 0, >0 like
// strings.Compare.
func Compare(a, b string) int {
	ax, bx := ReleaseTriple(a), ReleaseTriple(b)
	for i := 0; i < 3; i++ {
		if c := compareDigits(ax[i], bx[i]); c != 0 {
			return c
		}
	}
	return comparePreRelease(preRelease(a), preRelease(b))
}

// compareDigits orders two non-negative decimal numbers written as digit
// strings of any length, so a version component or numeric pre-release field
// beyond the int range still compares exactly instead of saturating (strconv
// clamps an out-of-range number to the maximum int, which made two distinct
// huge values compare equal). Leading zeros are ignored. Returns <0, 0, >0.
func compareDigits(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}

// isDigits reports whether s is a non-empty run of ASCII digits: a SemVer
// numeric identifier. A field such as "-1" or "+1" is alphanumeric, which
// strconv.Atoi would have read as a signed number.
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// preRelease returns the pre-release identifier of a semver string (the segment
// after "-" in the version core), or "" when there is no pre-release suffix.
// Build metadata is stripped BEFORE looking for the pre-release hyphen: metadata
// identifiers may themselves contain "-" (e.g. "1.0.0+build-2"), and cutting on
// the whole string's first hyphen would fabricate a phantom pre-release from
// them.
func preRelease(v string) string {
	v, _, _ = strings.Cut(v, "+")
	_, pre, _ := strings.Cut(v, "-")
	return pre
}

// comparePreRelease orders two pre-release identifiers per SemVer §11: an empty
// pre-release (a normal release) ranks ABOVE any non-empty one; otherwise the
// dot-separated fields compare pairwise (numeric < alphanumeric; numerics
// numerically; alphanumerics in ASCII order), and a shorter run of equal fields
// sorts lower. Returns <0, 0, >0 like strings.Compare.
func comparePreRelease(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}
	af, bf := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(af) && i < len(bf); i++ {
		if c := comparePreReleaseField(af[i], bf[i]); c != 0 {
			return c
		}
	}
	return len(af) - len(bf)
}

// comparePreReleaseField orders one pair of pre-release identifier fields:
// numeric fields rank below alphanumeric ones; two numerics compare
// numerically; two alphanumerics compare in ASCII order.
func comparePreReleaseField(a, b string) int {
	aNum, bNum := isDigits(a), isDigits(b)
	switch {
	case aNum && bNum:
		return compareDigits(a, b)
	case aNum:
		return -1
	case bNum:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

// ReleaseTriple extracts the [major, minor, patch] components from a semver
// string as digit strings without leading zeros, dropping any pre-release or
// build suffix. They stay strings so no component can overflow an int; compare
// them with compareDigits.
func ReleaseTriple(v string) [3]string {
	core, _, _ := strings.Cut(v, "-")
	core, _, _ = strings.Cut(core, "+")
	out := [3]string{"0", "0", "0"}
	for i, part := range strings.SplitN(core, ".", 3) {
		if part = strings.TrimLeft(part, "0"); part != "" {
			out[i] = part
		}
	}
	return out
}
