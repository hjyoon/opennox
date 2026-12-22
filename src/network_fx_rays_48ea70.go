package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/libs/noxnet/netmsg"
)

const rayFXPacketSize48EA70 = 9

type rayFXHooks492094 struct {
	connected       func() bool
	drawRay         func(*[rayFXPacketSize48EA70]byte)
	lightningSparks func(from, to image.Point)
	plasmaEndSparks func(to image.Point)
}

func validRayFXPacket48EA70(op netmsg.Op, packet []byte) bool {
	if len(packet) < rayFXPacketSize48EA70 || netmsg.Op(packet[0]) != op {
		return false
	}
	switch op {
	case netmsg.MSG_FX_PLASMA,
		netmsg.MSG_FX_LIGHTNING,
		netmsg.MSG_FX_ENERGY_BOLT,
		netmsg.MSG_FX_CHAIN_LIGHTNING_BOLT,
		netmsg.MSG_FX_DRAIN_MANA,
		netmsg.MSG_FX_CHARM,
		netmsg.MSG_FX_GREATER_HEAL:
		return true
	default:
		return false
	}
}

// handleRayFX_492094 creates the main ray and then checks for endpoint sparks.
// GAME.EXE PE32 offsets 0x092094 and 0x092124.
func handleRayFX_492094(op netmsg.Op, packet []byte, hooks rayFXHooks492094) int {
	if !validRayFXPacket48EA70(op, packet) {
		return -1
	}
	if !hooks.connected() {
		return rayFXPacketSize48EA70
	}

	hooks.drawRay((*[rayFXPacketSize48EA70]byte)(packet))
	switch op {
	case netmsg.MSG_FX_DRAIN_MANA, netmsg.MSG_FX_CHARM, netmsg.MSG_FX_GREATER_HEAL:
		// The 00492124 arm finishes after drawing the ray.
		return rayFXPacketSize48EA70
	}
	to := image.Pt(int(binary.LittleEndian.Uint16(packet[5:7])), int(binary.LittleEndian.Uint16(packet[7:9])))
	switch netmsg.Op(packet[0]) {
	case netmsg.MSG_FX_LIGHTNING, netmsg.MSG_FX_CHAIN_LIGHTNING_BOLT:
		from := image.Pt(int(binary.LittleEndian.Uint16(packet[1:3])), int(binary.LittleEndian.Uint16(packet[3:5])))
		hooks.lightningSparks(from, to)
	case netmsg.MSG_FX_PLASMA:
		hooks.plasmaEndSparks(to)
	}
	return rayFXPacketSize48EA70
}
