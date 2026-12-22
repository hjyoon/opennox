package opennox

import (
	"encoding/binary"
	"math"

	"github.com/opennox/opennox/v1/client"
)

type deltaZFXState48EA70 struct {
	Code        uint16
	Height      byte
	Velocity    int8
	BounceScale byte // GAME.EXE 004D9050 reads this from the server object's rebound multiplier.
}

type deltaZFXHooks48EA70 struct {
	connected func() bool
	byCode    func(uint16) *client.Drawable
	frame     func() uint32
}

func decodeDeltaZFXState48EA70(data []byte) (deltaZFXState48EA70, bool) {
	if len(data) < 6 {
		return deltaZFXState48EA70{}, false
	}
	return deltaZFXState48EA70{
		Code:        binary.LittleEndian.Uint16(data[1:3]),
		Height:      data[3],
		Velocity:    int8(data[4]),
		BounceScale: data[5],
	}, true
}

func handleDeltaZFXNative48EA70(data []byte, hooks deltaZFXHooks48EA70) int {
	state, ok := decodeDeltaZFXState48EA70(data)
	if !ok {
		return -1
	}
	if !hooks.connected() {
		return 6
	}
	dr := hooks.byCode(state.Code)
	if dr == nil {
		return 6
	}
	effect := dr.UnionVerticalMotion()
	effect.LastUpdateFrame = hooks.frame()
	effect.HeightBits = math.Float32bits(float32(state.Height))
	effect.VerticalSpeedBits = math.Float32bits(float32(state.Velocity))
	effect.BounceScaleBits = math.Float32bits(float32(state.BounceScale))
	return 6
}

func (c *Client) handleDeltaZFXPacketNative48EA70(data []byte) int {
	return handleDeltaZFXNative48EA70(data, deltaZFXHooks48EA70{
		connected: nox_client_isConnected,
		byCode:    c.Objs.ByNetCode,
		frame:     c.srv.Frame,
	})
}
