//go:build !cgo

package legacy

import "unsafe"

var clientDefaultDrawToken byte
var clientDefaultDrawID = unsafe.Pointer(&clientDefaultDrawToken)
