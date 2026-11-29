//go:build !cgo

package legacy

import "unsafe"

var glyphHarpoonDrawTokens [3]byte

var glyphHarpoonDrawIDs = glyphHarpoonDrawIdentities{
	glyph:   unsafe.Pointer(&glyphHarpoonDrawTokens[0]),
	harpoon: unsafe.Pointer(&glyphHarpoonDrawTokens[1]),
	rope:    unsafe.Pointer(&glyphHarpoonDrawTokens[2]),
}
