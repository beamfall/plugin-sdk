//go:build !wasip1 || !wasm

package wasmguest

import (
	"errors"
	"sync"
)

var (
	testHostMu sync.RWMutex
	testHostFn func([]byte) ([]byte, error)
)

// ErrHostUnavailable reports that a beamfall_host call was attempted outside
// the wasip1/wasm guest runtime without an installed SetTestHostCall stub.
var ErrHostUnavailable = errors.New("wasmguest: beamfall_host is unavailable outside wasip1/wasm")

// SetTestHostCall installs a thread-safe host_call handler for native unit
// tests (`go test`) and returns an idempotent restore function that reverts to
// the previous handler.
func SetTestHostCall(fn func([]byte) ([]byte, error)) (restore func()) {
	testHostMu.Lock()
	prev := testHostFn
	testHostFn = fn
	testHostMu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			testHostMu.Lock()
			testHostFn = prev
			testHostMu.Unlock()
		})
	}
}

func rawHostCall(req []byte) ([]byte, error) {
	testHostMu.RLock()
	fn := testHostFn
	testHostMu.RUnlock()
	if fn == nil {
		return nil, ErrHostUnavailable
	}
	return fn(req)
}
