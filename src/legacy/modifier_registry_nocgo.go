//go:build !cgo

package legacy

import "unsafe"

var stockModifierTokens [8]byte

func init() {
	registerStockModifierEffects(stockModifierAddresses{
		stun:         unsafe.Pointer(&stockModifierTokens[0]),
		confuse:      unsafe.Pointer(&stockModifierTokens[1]),
		fireRing:     unsafe.Pointer(&stockModifierTokens[2]),
		blueFireRing: unsafe.Pointer(&stockModifierTokens[3]),
		frost:        unsafe.Pointer(&stockModifierTokens[4]),
		parasite:     unsafe.Pointer(&stockModifierTokens[5]),
		attraction:   unsafe.Pointer(&stockModifierTokens[6]),
		replenish:    unsafe.Pointer(&stockModifierTokens[7]),
	})
}
