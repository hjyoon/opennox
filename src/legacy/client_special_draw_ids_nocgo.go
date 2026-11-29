//go:build !cgo

package legacy

import "unsafe"

var clientSpecialDrawTokens [4]byte

var clientSpecialDrawIDs = clientSpecialDrawIdentities{
	generator: unsafe.Pointer(&clientSpecialDrawTokens[0]),
	trigger:   unsafe.Pointer(&clientSpecialDrawTokens[1]),
	maiden:    unsafe.Pointer(&clientSpecialDrawTokens[2]),
	drainMana: unsafe.Pointer(&clientSpecialDrawTokens[3]),
}
