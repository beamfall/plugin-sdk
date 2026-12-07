//go:build wasip1 && wasm

package wasmguest

import (
	"fmt"
	"runtime"
	"unsafe"
)

const maxHostCallBytes = 16 << 20 // 16 MiB defensive allocation cap

//go:wasmimport beamfall_host host_call
func hostCall(reqPtr, reqLen uint32) int32

//go:wasmimport beamfall_host host_read
func hostRead(dstPtr, dstCap uint32) int32

func rawHostCall(req []byte) ([]byte, error) {
	if len(req) > maxHostCallBytes {
		return nil, fmt.Errorf("wasmguest: host_call request size %d exceeds %d-byte limit", len(req), maxHostCallBytes)
	}
	var reqPtr uint32
	if len(req) > 0 {
		reqPtr = uint32(uintptr(unsafe.Pointer(unsafe.SliceData(req))))
	}
	n := hostCall(reqPtr, uint32(len(req)))
	runtime.KeepAlive(req)
	if n < 0 {
		return nil, fmt.Errorf("wasmguest: host_call failed with code %d", n)
	}
	if n == 0 {
		return nil, nil
	}
	if int(n) > maxHostCallBytes {
		return nil, fmt.Errorf("wasmguest: host_call response size %d exceeds %d-byte limit", n, maxHostCallBytes)
	}
	buf := make([]byte, int(n))
	readN := hostRead(uint32(uintptr(unsafe.Pointer(unsafe.SliceData(buf)))), uint32(len(buf)))
	runtime.KeepAlive(buf)
	if readN < 0 {
		return nil, fmt.Errorf("wasmguest: host_read failed with code %d", readN)
	}
	if readN > n {
		return nil, fmt.Errorf("wasmguest: host_read returned %d bytes exceeding buffer %d", readN, n)
	}
	return buf[:int(readN)], nil
}
