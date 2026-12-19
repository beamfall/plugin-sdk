package compatibility

import (
	"strings"
	"testing"
)

// These cases exercise the bundle.go range parser without sibling consumer
// checkouts, which TestCanonicalMatrixMatchesRecordedConsumerHistory needs.
func TestBundleRangeValueSources(t *testing.T) {
	entry := Entry{ConsumerID: "fixture", SDKFloor: "0.1.0", SDKCeiling: "0.2.0"}
	tests := []struct {
		name    string
		source  string
		wantErr string // empty means the range must resolve and match entry
	}{
		{"literal fields", `package fixture

var Bundle = sdk.Bundle{
	SDKFloor:   "0.1.0",
	SDKCeiling: "0.2.0",
}
`, ""},
		{"standalone constants", `package fixture

const sdkFloor = "0.1.0"
const sdkCeiling string = "0.2.0"

var Bundle = sdk.Bundle{
	SDKFloor:   sdkFloor,
	SDKCeiling: sdkCeiling,
}
`, ""},
		{"grouped constants", `package fixture

const (
	sdkFloor   = "0.1.0"
	sdkCeiling = "0.2.0"
)

var A = sdk.Bundle{
	SDKFloor:   sdkFloor,
	SDKCeiling: sdkCeiling,
}
`, ""},
		{"mismatched constant value", `package fixture

const (
	sdkFloor   = "0.1.0"
	sdkCeiling = "0.3.0"
)

var Bundle = sdk.Bundle{
	SDKFloor:   sdkFloor,
	SDKCeiling: sdkCeiling,
}
`, `SDKCeiling = "0.3.0", matrix records "0.2.0"`},
		{"mismatched literal value", `package fixture

var Bundle = sdk.Bundle{
	SDKFloor:   "0.0.9",
	SDKCeiling: "0.2.0",
}
`, `SDKFloor = "0.0.9", matrix records "0.1.0"`},
		{"missing constant declaration", `package fixture

const sdkFloor = "0.1.0"

var Bundle = sdk.Bundle{
	SDKFloor:   sdkFloor,
	SDKCeiling: sdkCeiling,
}
`, "constant sdkCeiling has no unambiguous string declaration (found 0)"},
		{"duplicate constant declaration", `package fixture

const sdkFloor = "0.1.0"

const (
	sdkFloor   = "0.1.0"
	sdkCeiling = "0.2.0"
)

var Bundle = sdk.Bundle{
	SDKFloor:   sdkFloor,
	SDKCeiling: sdkCeiling,
}
`, "constant sdkFloor has no unambiguous string declaration (found 2)"},
		{"missing field", `package fixture

var Bundle = sdk.Bundle{
	SDKFloor: "0.1.0",
}
`, "no unambiguous SDKCeiling field (found 0)"},
		{"repeated field across bundles", `package fixture

var A = sdk.Bundle{
	SDKFloor:   "0.1.0",
	SDKCeiling: "0.2.0",
}

var B = sdk.Bundle{
	SDKFloor:   "0.1.0",
	SDKCeiling: "0.2.0",
}
`, "no unambiguous SDKFloor field (found 2)"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got []string
			for _, field := range []string{"SDKFloor", "SDKCeiling"} {
				value, err := bundleRangeValue(test.source, field)
				if err != nil {
					got = append(got, err.Error())
					continue
				}
				want := map[string]string{"SDKFloor": entry.SDKFloor, "SDKCeiling": entry.SDKCeiling}[field]
				if value != want {
					got = append(got, field+` = "`+value+`", matrix records "`+want+`"`)
				}
			}
			failure := strings.Join(got, "; ")
			if test.wantErr == "" {
				if failure != "" {
					t.Fatalf("range did not resolve: %s", failure)
				}
				return
			}
			if !strings.Contains(failure, test.wantErr) {
				t.Fatalf("failure = %q, want it to contain %q", failure, test.wantErr)
			}
		})
	}
}
