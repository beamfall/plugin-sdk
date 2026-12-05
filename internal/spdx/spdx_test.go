package spdx

import (
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	t.Parallel()

	valid := []string{
		"MIT",
		"AGPL-3.0-only",
		"GPL-2.0+",
		"LicenseRef-Vendor-1",
		"DocumentRef-spdx-tool-1.2:LicenseRef-MIT-Style-2",
		"MIT OR Apache-2.0",
		"(MIT OR Apache-2.0) AND BSD-3-Clause",
		"GPL-2.0-or-later WITH Classpath-exception-2.0",
		"Apache-2.0 WITH AdditionRef-Vendor-Exception",
		"((MIT))",
	}
	for _, expression := range valid {
		if err := Check(expression); err != nil {
			t.Errorf("Check(%q) = %v", expression, err)
		}
	}

	invalid := []string{
		"", "AND", "MIT AND", "MIT OR OR Apache-2.0", "(MIT", "MIT)", "( MIT)",
		"MIT  OR Apache-2.0", "MIT or Apache-2.0", "MIT With Classpath-exception-2.0",
		"MIT WITH", "MIT WITH OR", "(MIT) WITH Classpath-exception-2.0", "NONE",
		"noassertion", "MIT_2", "LicenseRef-", "LicenseRef-a+", "DocumentRef-x:MIT",
		"Doc:LicenseRef-a", "MIT\tOR Apache-2.0", "MIT ÖR Apache-2.0", "MIT Apache-2.0",
		strings.Repeat("A", MaxExpressionBytes+1),
	}
	for _, expression := range invalid {
		if err := Check(expression); err == nil {
			t.Errorf("Check(%q) accepted", expression)
		}
	}
}
