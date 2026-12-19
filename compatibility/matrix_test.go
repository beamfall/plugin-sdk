package compatibility

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
)

func matrixBundle(entry Entry) sdk.Bundle {
	return sdk.Bundle{
		ID:           entry.ConsumerID,
		Version:      entry.ConsumerVersion,
		SDKFloor:     entry.SDKFloor,
		SDKCeiling:   entry.SDKCeiling,
		DisplayName:  sdk.L("Matrix"),
		MediaLabel:   sdk.L("Item"),
		MediaClasses: []string{"video"},
		Layouts:      []sdk.LayoutSpec{{ID: "browse", Role: "browse"}},
	}
}

func TestCanonicalMatrixIsExactAndCurrent(t *testing.T) {
	wantIDs := []sdk.ID{"adult", "archive", "audiobook", "filmtv", "karaoke", "livetv", "music", "photos", "podcasts", "requests"}
	got := Entries()
	if err := validateMatrix(got, sdk.Version); err != nil {
		t.Fatalf("matrix invariants: %v", err)
	}
	seen := map[sdk.ID]bool{}
	revisionPattern := regexp.MustCompile(`^[0-9a-f]{40}$`)
	digestPattern := regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	for _, entry := range got {
		if !slices.Contains(wantIDs, entry.ConsumerID) {
			t.Errorf("matrix consumer %s is not canonical", entry.ConsumerID)
		}
		if !revisionPattern.MatchString(entry.ConsumerRevision) {
			t.Errorf("%s consumer revision = %q, want full Git commit", entry.ConsumerID, entry.ConsumerRevision)
		}
		if !digestPattern.MatchString(entry.ConsumerDigest) {
			t.Errorf("%s consumer digest = %q, want sha256 digest", entry.ConsumerID, entry.ConsumerDigest)
		}
		seen[entry.ConsumerID] = true
		if err := sdk.ValidateBundle(matrixBundle(entry)); err != nil {
			t.Errorf("%s matrix metadata: %v", entry.ConsumerID, err)
		}
		if !sdk.CompatibleWithSDK(matrixBundle(entry), entry.SDKFloor) {
			t.Errorf("%s matrix floor %s is not admissible by its declared range", entry.ConsumerID, entry.SDKFloor)
		}
		for _, version := range entry.ProvenSDKVersions() {
			if err := Verify(matrixBundle(entry), version); err != nil {
				t.Errorf("%s matrix verification on SDK %s: %v", entry.ConsumerID, version, err)
			}
		}
	}
	for _, id := range wantIDs {
		if !seen[id] {
			t.Errorf("canonical consumer %s is unregistered", id)
		}
	}
}

func TestCanonicalMatrixMatchesRecordedConsumerHistory(t *testing.T) {
	workspace := consumerWorkspace(t)
	for _, entry := range Entries() {
		entry := entry
		t.Run(string(entry.ConsumerID), func(t *testing.T) {
			repo := filepath.Join(workspace, "beamfall-plugin-"+string(entry.ConsumerID))
			if _, err := os.Stat(filepath.Join(repo, ".git")); err != nil {
				t.Skipf("consumer workspace unavailable: %v", err)
			}
			// Relaxed cycle-breaker: only requires the commit object to exist in the
			// consumer repository (not that it is an ancestor of main), because a matrix
			// row must be able to name an unmerged plugin branch tip before that branch lands.
			// A stricter "is-ancestor-of-main" check can return once the plugins land.
			command := exec.Command("git", "-C", repo, "cat-file", "-e", entry.ConsumerRevision+"^{commit}")
			if err := command.Run(); err != nil {
				t.Fatalf("recorded revision %s does not resolve in consumer repository: %v", entry.ConsumerRevision, err)
			}
			mainHead := gitOutput(t, repo, "rev-parse", "main")
			if mainHead != entry.ConsumerRevision {
				t.Logf("consumer main has advanced to %s; matrix records ancestor %s", mainHead, entry.ConsumerRevision)
			}
			bundleSource := gitOutput(t, repo, "show", entry.ConsumerRevision+":bundle.go")
			assertBundleRange(t, entry, bundleSource)
			archive := gitBytes(t, repo, "archive", "--format=tar", entry.ConsumerRevision)
			digest := fmt.Sprintf("sha256:%x", sha256.Sum256(archive))
			if digest != entry.ConsumerDigest {
				t.Errorf("archive digest = %s, matrix records %s", digest, entry.ConsumerDigest)
			}
		})
	}
}

func consumerWorkspace(t *testing.T) string {
	t.Helper()
	commonDir := gitOutput(t, ".", "rev-parse", "--git-common-dir")
	if !filepath.IsAbs(commonDir) {
		absolute, err := filepath.Abs(commonDir)
		if err != nil {
			t.Fatal(err)
		}
		commonDir = absolute
	}
	return filepath.Dir(filepath.Dir(commonDir))
}

func gitOutput(t *testing.T, repo string, args ...string) string {
	t.Helper()
	return strings.TrimSpace(string(gitBytes(t, repo, args...)))
}

func gitBytes(t *testing.T, repo string, args ...string) []byte {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repo}, args...)...)
	out, err := command.Output()
	if err != nil {
		t.Fatalf("git -C %s %s: %v", repo, strings.Join(args, " "), err)
	}
	return out
}

func assertBundleRange(t *testing.T, entry Entry, source string) {
	t.Helper()
	for field, want := range map[string]string{"SDKFloor": entry.SDKFloor, "SDKCeiling": entry.SDKCeiling} {
		got, err := bundleRangeValue(source, field)
		if err != nil {
			t.Fatalf("%s bundle.go: %v", entry.ConsumerID, err)
		}
		if got != want {
			t.Errorf("%s bundle.go %s = %q, matrix records %q", entry.ConsumerID, field, got, want)
		}
	}
}

// bundleRangeValue resolves the single SDKFloor or SDKCeiling field in a
// bundle.go source. The field holds a string literal or names a string
// constant declared exactly once in the same file (modules with several
// bundles share one range); missing or repeated declarations are errors.
func bundleRangeValue(source, field string) (string, error) {
	pattern := regexp.MustCompile(`(?m)^\s*` + field + `:\s*(?:"([^"]+)"|([A-Za-z_][A-Za-z0-9_]*)),\s*$`)
	matches := pattern.FindAllStringSubmatch(source, -1)
	if len(matches) != 1 {
		return "", fmt.Errorf("no unambiguous %s field (found %d)", field, len(matches))
	}
	constant := matches[0][2]
	if constant == "" {
		return matches[0][1], nil
	}
	declaration := regexp.MustCompile(`(?m)^\s*(?:const\s+)?` + constant + `(?:\s+string)?\s*=\s*"([^"]+)"\s*$`)
	declared := declaration.FindAllStringSubmatch(source, -1)
	if len(declared) != 1 {
		return "", fmt.Errorf("%s constant %s has no unambiguous string declaration (found %d)", field, constant, len(declared))
	}
	return declared[0][1], nil
}

func TestVerifyRejectsUnprovedCompatibility(t *testing.T) {
	// Any row works: rows may sit on different SDK releases mid-rollout, so the
	// base verifies against the SDK its own row proves.
	first := Entries()[0]
	base, proven := matrixBundle(first), first.SDKVersion
	tests := []struct {
		name string
		edit func(*sdk.Bundle) string
		want string
	}{
		{"unregistered consumer", func(bundle *sdk.Bundle) string {
			bundle.ID = "unknown"
			return proven
		}, "no producer compatibility evidence"},
		{"unregistered consumer version", func(bundle *sdk.Bundle) string {
			bundle.Version = "0.1.1"
			return proven
		}, "no producer compatibility evidence"},
		{"SDK version outside the declared range", func(_ *sdk.Bundle) string {
			return "0.1.5"
		}, "does not support"},
		{"in-range SDK version without a row", func(bundle *sdk.Bundle) string {
			bundle.SDKCeiling = "0.99.0"
			return "0.99.0"
		}, "no producer compatibility evidence"},
		{"new SDK major", func(bundle *sdk.Bundle) string {
			bundle.SDKCeiling = "1.0.0"
			return "1.0.0"
		}, "does not support"},
		{"unproved range", func(bundle *sdk.Bundle) string {
			bundle.SDKFloor = "0.1.9"
			return proven
		}, "exceeds producer evidence range"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bundle := base
			sdkVersion := test.edit(&bundle)
			err := Verify(bundle, sdkVersion)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Verify error = %v, want %q", err, test.want)
			}
		})
	}
}
