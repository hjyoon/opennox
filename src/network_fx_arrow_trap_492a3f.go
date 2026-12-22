package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/client"
)

const arrowTrapFXPacketSize492A3F = 6

type arrowTrapFXHooks492A3F struct {
	connected  func() bool
	smokeTypes *[2]int32
	lookupType func(string) int
	spawn      func(int, image.Point) *client.Drawable
	activate   func(*client.Drawable)
}

// handleArrowTrapFX_492A3F reads the smoke variant after resolving the types.
// GAME.EXE PE32 file offset 0x092A3F.
func handleArrowTrapFX_492A3F(packet []byte, hooks arrowTrapFXHooks492A3F) int {
	if len(packet) < arrowTrapFXPacketSize492A3F {
		return -1
	}
	if !hooks.connected() {
		return arrowTrapFXPacketSize492A3F
	}
	if hooks.smokeTypes[0] == 0 {
		hooks.smokeTypes[0] = int32(hooks.lookupType("ArrowTrap1Smoke"))
		hooks.smokeTypes[1] = int32(hooks.lookupType("ArrowTrap2Smoke"))
	}
	variant := packet[5]
	x := int(int16(binary.LittleEndian.Uint16(packet[1:3])))
	y := int(int16(binary.LittleEndian.Uint16(packet[3:5])))
	index, xOffset := 1, -3
	if variant == 1 {
		index, xOffset = 0, 15
	}
	if drawable := hooks.spawn(int(hooks.smokeTypes[index]), image.Pt(x+xOffset, y)); drawable != nil {
		hooks.activate(drawable)
	}
	return arrowTrapFXPacketSize492A3F
}

func (c *Client) receiveArrowTrapFX_492A3F(packet []byte) int {
	return handleArrowTrapFX_492A3F(packet, arrowTrapFXHooks492A3F{
		connected:  nox_client_isConnected,
		smokeTypes: &c.arrowTrapSmokeTypes_6F9874,
		lookupType: c.Things.IndByID,
		spawn:      c.LoadAndLinkDrawable_45A360,
		activate:   c.Objs.LinkEvictableDrawable_45A110,
	})
}
