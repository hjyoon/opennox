//go:build !cgo

package legacy

import "unsafe"

var dropHandlerTokens [11]byte

var dropHandlerIDs = dropHandlerIdentities{
	defaultDrop:  unsafe.Pointer(&dropHandlerTokens[0]),
	armor:        unsafe.Pointer(&dropHandlerTokens[1]),
	weapon:       unsafe.Pointer(&dropHandlerTokens[2]),
	treasure:     unsafe.Pointer(&dropHandlerTokens[3]),
	glyph:        unsafe.Pointer(&dropHandlerTokens[4]),
	potion:       unsafe.Pointer(&dropHandlerTokens[5]),
	trap:         unsafe.Pointer(&dropHandlerTokens[6]),
	food:         unsafe.Pointer(&dropHandlerTokens[7]),
	crown:        unsafe.Pointer(&dropHandlerTokens[8]),
	audEvent:     unsafe.Pointer(&dropHandlerTokens[9]),
	ankhTradable: unsafe.Pointer(&dropHandlerTokens[10]),
}
