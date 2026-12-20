package server

func init() {
	registerObjectInitRecord[GlyphInitData]("GlyphInit", nil)
}

type GlyphInitData struct {
	Spells    [5]uint32      // PE32 +0x00. 00516AFB stores the first of three script spell slots.
	SpellsCnt uint32         // PE32 +0x14. 00516B03 writes the low byte for scripted bombers.
	SpellArg  SpellAcceptArg // PE32 +0x18. 00516B1D clears the target and 00516B27 stores the bomber position.
}

// SetSpellCount updates the byte at PE32 +0x14 and preserves its padding.
func (glyph *GlyphInitData) SetSpellCount(count uint8) {
	glyph.SpellsCnt = glyph.SpellsCnt&^0xff | uint32(count)
}

type BomberGlyphSpells [3]uint32

func (update *MonsterUpdateData) BomberGlyphSpells() BomberGlyphSpells {
	return BomberGlyphSpells{update.BomberGlyphSpell1, update.BomberGlyphSpell2, update.BomberGlyphSpell3}
}

func (spells BomberGlyphSpells) Count() uint8 {
	var count uint8
	for _, spellID := range spells {
		if spellID != 0 {
			count++
		}
	}
	return count
}
