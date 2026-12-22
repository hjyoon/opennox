package opennox

import (
	"encoding/binary"
	"image"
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

type arrowTrapFXState48EA70 struct {
	Position image.Point
	Variant  byte
}

type arrowTrapFXHooks48EA70 struct {
	connected func() bool
	typeIDs   func() [2]int
	spawn     func(int, image.Point) *client.Drawable
	activate  func(*client.Drawable)
}

func decodeArrowTrapFXState48EA70(data []byte) (arrowTrapFXState48EA70, bool) {
	if len(data) < 6 {
		return arrowTrapFXState48EA70{}, false
	}
	return arrowTrapFXState48EA70{
		Position: image.Pt(
			int(int16(binary.LittleEndian.Uint16(data[1:3]))),
			int(int16(binary.LittleEndian.Uint16(data[3:5]))),
		),
		Variant: data[5],
	}, true
}

func handleArrowTrapFXNative48EA70(data []byte, hooks arrowTrapFXHooks48EA70) int {
	state, ok := decodeArrowTrapFXState48EA70(data)
	if !ok {
		return -1
	}
	if !hooks.connected() {
		return 6
	}
	types := hooks.typeIDs()
	index := 1
	pos := state.Position.Add(image.Pt(-3, 0))
	if state.Variant == 1 {
		index = 0
		pos = state.Position.Add(image.Pt(15, 0))
	}
	if dr := hooks.spawn(types[index], pos); dr != nil {
		hooks.activate(dr)
	}
	return 6
}

func (c *Client) handleDeltaZFXPacketNative48EA70(data []byte) int {
	return handleDeltaZFXNative48EA70(data, deltaZFXHooks48EA70{
		connected: nox_client_isConnected,
		byCode:    c.Objs.ByNetCode,
		frame:     c.srv.Frame,
	})
}

func (c *Client) handleArrowTrapFXPacketNative48EA70(data []byte) int {
	return handleArrowTrapFXNative48EA70(data, arrowTrapFXHooks48EA70{
		connected: nox_client_isConnected,
		typeIDs: func() [2]int {
			if c.fxArrowTrapTypes[0] == 0 {
				c.fxArrowTrapTypes[0] = c.Things.IndByID("ArrowTrap1Smoke")
				c.fxArrowTrapTypes[1] = c.Things.IndByID("ArrowTrap2Smoke")
			}
			return c.fxArrowTrapTypes
		},
		spawn:    c.LoadAndLinkDrawable_45A360,
		activate: c.Objs.LinkEvictableDrawable_45A110,
	})
}
