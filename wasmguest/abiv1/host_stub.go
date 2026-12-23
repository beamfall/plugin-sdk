//go:build !wasip1 || !wasm

package abiv1

import "github.com/beamfall/plugin-sdk/wasmguest"

// ErrHostUnavailable reports that no native test host is installed.
var ErrHostUnavailable = wasmguest.ErrHostUnavailable

// SetTestHostCall installs a native test host shared with wasmguest.
func SetTestHostCall(fn func([]byte) ([]byte, error)) (restore func()) {
	return wasmguest.SetTestHostCall(fn)
}
