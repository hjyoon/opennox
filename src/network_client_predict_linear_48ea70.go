package opennox

import (
	"encoding/binary"
	"image"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
)

const clientPredictLinearPacketSize48EA70 = 14

type clientPredictLinearState48EA70 struct {
	Code      uint16
	TypeID    uint16
	Pos       image.Point
	Direction uint16
	Damping   int8
	VelocityX int8
	VelocityY int8
}

type clientPredictLinearHooks48EA70 struct {
	connected       func() bool
	create          func(typeID int, code uint16, x, y int) *client.Drawable
	frame           func() uint32
	secondaryUpdate unsafe.Pointer
	activate        func(*client.Drawable)
}

func decodeClientPredictLinearState48EA70(data []byte) (clientPredictLinearState48EA70, bool) {
	if len(data) < clientPredictLinearPacketSize48EA70 {
		return clientPredictLinearState48EA70{}, false
	}
	return clientPredictLinearState48EA70{
		Code:   binary.LittleEndian.Uint16(data[1:3]),
		TypeID: binary.LittleEndian.Uint16(data[3:5]),
		Pos: image.Pt(
			int(binary.LittleEndian.Uint16(data[5:7])),
			int(binary.LittleEndian.Uint16(data[7:9])),
		),
		Direction: binary.LittleEndian.Uint16(data[9:11]),
		Damping:   int8(data[11]),
		VelocityX: int8(data[12]),
		VelocityY: int8(data[13]),
	}, true
}

func handleClientPredictLinearNative48EA70(data []byte, hooks clientPredictLinearHooks48EA70) int {
	state, ok := decodeClientPredictLinearState48EA70(data)
	if !ok {
		return -1
	}
	if !hooks.connected() {
		return clientPredictLinearPacketSize48EA70
	}

	// GAME.EXE explicitly clears the static-object namespace bit before
	// creating this short-lived predicted drawable.
	dr := hooks.create(
		int(state.TypeID),
		netCodeWithoutHighBit_578B30(state.Code),
		state.Pos.X,
		state.Pos.Y,
	)
	if dr == nil {
		return clientPredictLinearPacketSize48EA70
	}

	// Opcode 0xB5 writes a 16-bit direction at PE32 drawable +0x1FC.
	// Preserve the upper half of the native field.
	dr.EffectDirectionWord = dr.EffectDirectionWord&0xffff0000 | uint32(state.Direction)
	dr.PredictionVelocityXBits = math.Float32bits(float32(state.VelocityX) * 0.0625)
	dr.PredictionVelocityYBits = math.Float32bits(float32(state.VelocityY) * 0.0625)
	dr.PredictionDampingBits = math.Float32bits(float32(state.Damping) * 0.0625)
	dr.AnimationStartFrame = hooks.frame()
	dr.EffectReferenceX = uint32(state.Pos.X)
	dr.EffectReferenceY = uint32(state.Pos.Y)
	dr.SecondaryClientUpdateFuncPtr = hooks.secondaryUpdate
	hooks.activate(dr)
	return clientPredictLinearPacketSize48EA70
}

func (c *Client) handleClientPredictLinearPacketNative48EA70(data []byte) int {
	return handleClientPredictLinearNative48EA70(data, clientPredictLinearHooks48EA70{
		connected:       nox_client_isConnected,
		create:          c.CreateNetworkDrawable_48E970,
		frame:           c.Server.Frame,
		secondaryUpdate: legacy.Get_nox_xxx_sprite_4CA540(),
		activate:        c.Objs.LinkUpdatingDrawable_49BC80,
	})
}

type clientPredictLinearUpdateHooks4CA540 struct {
	frame   func() uint32
	move    func(*client.Drawable, int, int)
	visible func(int, int) int
	remove  func(*client.Drawable)
}

// clientPredictLinearPosition4CA540 reconstructs the predicted position from
// the packet's initial point on every frame, matching GAME.EXE 004CA540.
func clientPredictLinearPosition4CA540(dr *client.Drawable, frame uint32) image.Point {
	damping := float64(math.Float32frombits(dr.PredictionDampingBits))
	velocityX := float64(math.Float32frombits(dr.PredictionVelocityXBits))
	velocityY := float64(math.Float32frombits(dr.PredictionVelocityYBits))
	var displacementX, displacementY float64

	steps := frame - dr.AnimationStartFrame + 1
	for ; steps != 0; steps-- {
		// 004CA59A stores the Y deceleration as binary32 in the startup rounding mode.
		deltaX := -legacycrt.Mul53TowardZero(velocityX, damping)
		deltaY := legacycrt.Float32TowardZero(-legacycrt.Mul53TowardZero(velocityY, damping))
		velocityX = legacycrt.Add53TowardZero(velocityX, deltaX)
		velocityY = legacycrt.Add53TowardZero(velocityY, float64(deltaY))
		displacementX = legacycrt.Add53TowardZero(displacementX, velocityX)
		displacementY = legacycrt.Add53TowardZero(displacementY, velocityY)
	}

	// 004CA5B0 stores the Y displacement before 004CA5D3 adds the reference coordinate.
	storedY := legacycrt.Float32TowardZero(displacementY)
	x := legacycrt.Add53TowardZero(float64(int32(dr.EffectReferenceX)), displacementX)
	y := legacycrt.Add53TowardZero(float64(int32(dr.EffectReferenceY)), float64(storedY))
	return image.Pt(
		int(legacycrt.TruncateSignedDWORD(legacycrt.Float32TowardZero(x))),
		int(legacycrt.TruncateSignedDWORD(legacycrt.Float32TowardZero(y))),
	)
}

func updateClientPredictLinearNative4CA540(vp *noxrender.Viewport, dr *client.Drawable, hooks clientPredictLinearUpdateHooks4CA540) int {
	pos := clientPredictLinearPosition4CA540(dr, hooks.frame())
	if pos.X > 0 && pos.Y > 0 && pos.X < client.DrawableWorldLimit && pos.Y < client.DrawableWorldLimit {
		hooks.move(dr, pos.X, pos.Y)
		screen := dr.WorldPosition
		if vp != nil {
			screen = vp.ToScreenPos(dr.WorldPosition)
		}
		if hooks.visible(screen.X, screen.Y) != 0 {
			return 1
		}
	}
	hooks.remove(dr)
	return 0
}

func (c *Client) updateClientPredictLinear4CA540(vp *noxrender.Viewport, dr *client.Drawable) int {
	return updateClientPredictLinearNative4CA540(vp, dr, clientPredictLinearUpdateHooks4CA540{
		frame:   c.Server.Frame,
		move:    c.SetDrawablePosition_49AA90,
		visible: c.Sight.SightContainsPoint_4992B0,
		remove:  c.DeleteDrawable_45A4E0,
	})
}
