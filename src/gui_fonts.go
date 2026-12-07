package opennox

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func (c *Client) loadGameFonts() error {
	if err := c.r.Fonts.Load(c.Strings().Lang()); err != nil {
		return err
	}
	c.resetLegacyFontSlots_43F1C0()
	return nil
}

func (c *Client) resetLegacyFontSlots_43F1C0() {
	legacy.SetLegacyFontCount_69BAD0(0)
	// GAME.EXE 0043F218 clears the five PE32 font pointer slots in a 4-byte stride.
	const firstFontSlot_69BAE4 = 0x69BAE4 - 0x5D4594
	for slot := range 5 {
		*memmap.PtrUint32(0x5D4594, firstFontSlot_69BAE4+uintptr(4*slot)) = 0
	}
}
