package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

const vampirismFXPacketSize49213E = 11

type vampirismFXHooks49213E struct {
	connected  func() bool
	orbType    *int32
	lookupType func() int32
	random     func(int, int) int
	spawn      func(int, image.Point) *client.Drawable
	activate   func(*client.Drawable)
}

func vampirismFXOrbCount_492166(amount uint16) int {
	return min(int(amount>>2), 7) + 1
}

// handleVampirismFX_49213E creates traveling orbs for a Vampirism effect.
// GAME.EXE PE32 file offset 0x09213E.
func handleVampirismFX_49213E(packet []byte, hooks vampirismFXHooks49213E) int {
	if len(packet) < vampirismFXPacketSize49213E {
		return -1
	}
	if !hooks.connected() {
		return vampirismFXPacketSize49213E
	}
	if *hooks.orbType == 0 {
		*hooks.orbType = hooks.lookupType()
	}

	count := vampirismFXOrbCount_492166(binary.LittleEndian.Uint16(packet[9:11]))
	var route [4]uint16
	orbRuntime := legacy.TravelingOrbRuntime{
		Spawn: func(typeID int, position image.Point) *client.Drawable {
			drawable := hooks.spawn(typeID, position)
			if drawable != nil {
				// 004994C3 reads the destination from the packet after allocation.
				route[0] = binary.LittleEndian.Uint16(packet[1:3])
				route[1] = binary.LittleEndian.Uint16(packet[3:5])
			}
			return drawable
		},
		Radius:   func() byte { return byte(hooks.random(3, 10)) },
		Activate: hooks.activate,
	}
	for range count {
		travelSpeed := byte(hooks.random(6, 12))
		offsetY := int32(hooks.random(-20, 20))
		offsetX := int32(hooks.random(-20, 20))
		typeID := int(*hooks.orbType)
		route[2] = binary.LittleEndian.Uint16(packet[5:7])
		route[3] = binary.LittleEndian.Uint16(packet[7:9])
		legacy.SpawnTravelingOrb_499490(typeID, &route, offsetX, offsetY, travelSpeed, 0, orbRuntime)
	}
	return vampirismFXPacketSize49213E
}

func (c *Client) receiveVampirismFX_49213E(packet []byte) int {
	return handleVampirismFX_49213E(packet, vampirismFXHooks49213E{
		connected: nox_client_isConnected,
		orbType:   &c.vampirismOrbType_6F9864,
		lookupType: func() int32 {
			return int32(c.Things.IndByID("HealOrb"))
		},
		random:   c.srv.Rand.Other.Int,
		spawn:    c.LoadAndLinkDrawable_45A360,
		activate: c.Objs.LinkEvictableDrawable_45A110,
	})
}
