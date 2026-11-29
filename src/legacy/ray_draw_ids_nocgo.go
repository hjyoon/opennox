//go:build !cgo

package legacy

import "unsafe"

var rayDrawTokens [5]byte

var rayDrawIDs = rayDrawIdentities{
	lightning: unsafe.Pointer(&rayDrawTokens[0]),
	chain:     unsafe.Pointer(&rayDrawTokens[1]),
	energy:    unsafe.Pointer(&rayDrawTokens[2]),
	green:     unsafe.Pointer(&rayDrawTokens[3]),
	plasma:    unsafe.Pointer(&rayDrawTokens[4]),
}
