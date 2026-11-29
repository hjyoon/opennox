//go:build !cgo

package legacy

// FILE is an opaque handle to a Go-owned file.
type FILE struct{ _ [0]byte }
