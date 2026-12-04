package opennox

import (
	"unsafe"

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
	// GAME.EXE 0043F218 clears the five legacy font slots at 0069BAE4.
	fontSlots := unsafe.Slice((*uint32)(memmap.PtrOff(0x5D4594, 0x69BAE4-0x5D4594)), 5)
	for i := range fontSlots {
		fontSlots[i] = 0
	}
}
