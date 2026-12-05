package catalogindex

import "github.com/beamfall/plugin-sdk/internal/spdx"

// Keep the package-local names used by catalog validation and its regression
// tests while sharing one canonical parser with generated-artifact provenance.
const maxSPDXLength = spdx.MaxExpressionBytes

func checkSPDX(expression string) error { return spdx.Check(expression) }
