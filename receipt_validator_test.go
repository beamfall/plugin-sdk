package sdk

import (
	"os/exec"
	"strings"
	"testing"
)

// TestDownstreamReceiptValidatorControls runs the reviewer-side receipt
// validator's negative controls: every accept fixture must be accepted and
// every reject fixture refused, so a validator that fails open (a boolean
// schema_version, a value with a trailing newline) fails here. It needs
// python3, which the validator itself needs, and skips when it is absent.
func TestDownstreamReceiptValidatorControls(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not on PATH")
	}
	out, err := exec.Command(python, "-I", "contracts/validate-downstream-receipt.py", "--controls").CombinedOutput()
	if err != nil {
		t.Fatalf("receipt validator controls failed: %v\n%s", err, strings.TrimSpace(string(out)))
	}
}
