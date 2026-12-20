// Package script is empty. It exists because script/sdk-version-matrix.go is
// a //go:build ignore helper: a directory whose only Go files are ignored
// makes every corvint test run INCOMPLETE (Corvint V1-5802), so make
// gate-affected could never narrow. Remove this file once V1-5802 is fixed.
package script
