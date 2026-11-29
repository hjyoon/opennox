//go:build !cgo

package legacy

import "unsafe"

var serverFilterTokens [2]byte

var serverObjectFilterID = unsafe.Pointer(&serverFilterTokens[0])
var serverSpellFilterID = unsafe.Pointer(&serverFilterTokens[1])
