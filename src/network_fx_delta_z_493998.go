package opennox

import (
	"encoding/binary"
	"math"

	"github.com/opennox/opennox/v1/client"
)

const deltaZFXPacketSize493998 = 6

type deltaZFXHooks493998 struct {
	connected func() bool
	byCode    func(uint16) *client.Drawable
	frame     func() uint32
}

// handleDeltaZFX_493998 starts vertical motion on a client drawable.
// GAME.EXE PE32 file offset 0x093998.
func handleDeltaZFX_493998(packet []byte, hooks deltaZFXHooks493998) int {
	if len(packet) < deltaZFXPacketSize493998 {
		return -1
	}
	const staticCodeBit = 0x8000
	drawableID := binary.LittleEndian.Uint16(packet[1:3]) &^ staticCodeBit
	if !hooks.connected() {
		return deltaZFXPacketSize493998
	}
	// 004939B4 rereads the static flag after the connection check.
	staticFlag := binary.LittleEndian.Uint16(packet[1:3]) & staticCodeBit
	drawable := hooks.byCode(drawableID | staticFlag)
	if drawable == nil {
		return deltaZFXPacketSize493998
	}
	effect := drawable.UnionVerticalMotion()
	effect.LastUpdateFrame = hooks.frame()
	effect.VerticalSpeedBits = math.Float32bits(float32(int8(packet[4])))
	effect.HeightBits = math.Float32bits(float32(packet[3]))
	effect.BounceScaleBits = math.Float32bits(float32(packet[5]))
	return deltaZFXPacketSize493998
}

func (c *Client) receiveDeltaZFX_493998(packet []byte) int {
	return handleDeltaZFX_493998(packet, deltaZFXHooks493998{
		connected: nox_client_isConnected,
		byCode:    c.Objs.ByNetCode,
		frame:     c.srv.Frame,
	})
}
