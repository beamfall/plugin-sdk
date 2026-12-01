//go:build ignore

// Prints one tab-separated line per compatibility matrix row for
// script/sdk-version-consumers.sh, using the package's own loader so the
// listing cannot drift from what Verify reads.
package main

import (
	"fmt"
	"strings"

	"github.com/beamfall/plugin-sdk/compatibility"
)

func main() {
	for _, entry := range compatibility.Entries() {
		fmt.Printf("matrix\tplugin-sdk\tcompatibility/matrix.json\t%s@%s proves %s range [%s, %s]\n",
			entry.ConsumerID, entry.ConsumerVersion, strings.Join(entry.ProvenSDKVersions(), ","), entry.SDKFloor, entry.SDKCeiling)
	}
}
