package server

import "unsafe"

func init() {
	RegisterObjectInit("GlyphInit", nil, unsafe.Sizeof(GlyphInitData{}))
}

type GlyphInitData struct {
	Spells    [5]uint32      // PE32 +0x00. 00516AFB stores the first of three script spell slots.
	SpellsCnt uint32         // PE32 +0x14. 00516B03 writes the low byte for scripted bombers.
	SpellArg  SpellAcceptArg // PE32 +0x18. 00516B1D clears the target and 00516B27 stores the bomber position.
}
