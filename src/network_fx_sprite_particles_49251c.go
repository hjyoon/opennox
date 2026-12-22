package opennox

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/client"
)

const spriteParticleFXPacketSize49251C = 14

type spriteParticleFXHooks49251C struct {
	connected func() bool
	byCode    func(uint16) *client.Drawable
	spawn     func(byte, spriteParticleEffect)
}

// handleSpriteParticleFX_49251C receives MSG_FX_PARTICLEFX. GAME.EXE PE32
// file offset 0x09251C. Packet bytes 10 through 13 are consumed without use.
func handleSpriteParticleFX_49251C(packet []byte, hooks spriteParticleFXHooks49251C) int {
	if len(packet) < spriteParticleFXPacketSize49251C {
		return -1
	}
	const staticCodeBit = 0x8000
	drawableID := binary.LittleEndian.Uint16(packet[8:10]) &^ staticCodeBit
	if !hooks.connected() {
		return spriteParticleFXPacketSize49251C
	}
	// 0049253C rereads the static flag and combines it with the saved ID.
	staticFlag := binary.LittleEndian.Uint16(packet[8:10]) & staticCodeBit
	drawable := hooks.byCode(drawableID | staticFlag)
	effect := spriteParticleEffect{
		drawable:     drawable,
		count:        int(binary.LittleEndian.Uint16(packet[2:4])),
		paletteIndex: binary.LittleEndian.Uint16(packet[4:6]),
		limit:        int(binary.LittleEndian.Uint16(packet[6:8])),
	}
	if kind := packet[1]; kind <= 6 {
		hooks.spawn(kind, effect)
	}
	return spriteParticleFXPacketSize49251C
}

func (c *Client) receiveSpriteParticleFX_49251C(packet []byte) int {
	return handleSpriteParticleFX_49251C(packet, spriteParticleFXHooks49251C{
		connected: nox_client_isConnected,
		byCode: func(code uint16) *client.Drawable {
			return c.Objs.ByNetCode(code)
		},
		spawn: func(kind byte, effect spriteParticleEffect) {
			c.r.partfx.spawnSpriteParticleEffect_492599(kind, effect)
		},
	})
}
