//go:build !server

package opennox

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
)

type bubbleVortexDrawKind4B7540 uint8

const (
	bubbleVortexDrawUnknown4B7540 bubbleVortexDrawKind4B7540 = iota
	bubbleVortexDrawBubble4B7540
	bubbleVortexDrawVortex4B9F50
)

func init() {
	// Registered callbacks are also invoked directly through Drawable.CallDraw,
	// outside the world's native draw dispatch. Both routes must use the same
	// native-width state, raster and lifetime implementation.
	legacy.Nox_thing_bubble_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawBubble4B7540(dr, vp)
	}
	legacy.Nox_thing_vortex_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawVortex4B9F50(dr, vp)
	}
}

func bubbleVortexDrawKindFor4B7540(fn unsafe.Pointer) bubbleVortexDrawKind4B7540 {
	switch fn {
	case legacy.Get_nox_thing_bubble_draw():
		return bubbleVortexDrawBubble4B7540
	case legacy.Get_nox_thing_vortex_draw():
		return bubbleVortexDrawVortex4B9F50
	default:
		return bubbleVortexDrawUnknown4B7540
	}
}

func (c *Client) callBubbleVortexDraw4B7540(dr *client.Drawable, vp *noxrender.Viewport) (int, bool) {
	switch bubbleVortexDrawKindFor4B7540(dr.DrawFuncPtr) {
	case bubbleVortexDrawBubble4B7540:
		return c.drawBubble4B7540(dr, vp), true
	case bubbleVortexDrawVortex4B9F50:
		return c.drawVortex4B9F50(dr, vp), true
	default:
		return 0, false
	}
}

func packedEffectByte4B7540(value uint32, shift uint) byte {
	return byte(value >> shift)
}

func setPackedEffectByte4B7540(value uint32, shift uint, next byte) uint32 {
	mask := uint32(0xff) << shift
	return value&^mask | uint32(next)<<shift
}

type bubbleDrawVisual4B7540 struct {
	point       image.Point
	baseRadius  byte
	glowColor   uint32
	centerColor uint32
}

func bubbleDrawVisualFor4B7540(dr *client.Drawable, vp *noxrender.Viewport) bubbleDrawVisual4B7540 {
	effect := dr.UnionBubble()
	return bubbleDrawVisual4B7540{
		point:       vp.ToScreenPos(dr.WorldPosition).Add(image.Pt(0, -int(int16(dr.Elevation)))),
		baseRadius:  packedEffectByte4B7540(effect.RadiusAnimation, 0),
		glowColor:   effect.GlowColor,
		centerColor: effect.CenterColor,
	}
}

// prepareBubbleDraw4B7540 performs the checks that preceded the original
// draw calls. A deadline transition starts a fresh one-second transparent
// decay before the radius-zero removal check.
func prepareBubbleDraw4B7540(dr *client.Drawable, frame uint32) (startDecay, remove bool) {
	effect := dr.UnionBubble()
	radius := packedEffectByte4B7540(effect.RadiusAnimation, 0)
	phase := packedEffectByte4B7540(effect.RadiusAnimation, 8)
	if phase == 3 {
		return false, radius == 0
	}
	if dr.ExpiryFrame != 0 && dr.ExpiryFrame <= frame {
		effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 8, 3)
		effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 16, 4)
		effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 24, 4)
		return true, radius == 0
	}
	return false, false
}

// advanceBubbleDraw4B7540 applies the post-draw animation state. It returns
// true when the caller must remove the drawable after the frame was drawn.
func advanceBubbleDraw4B7540(dr *client.Drawable, frame uint32) (remove bool) {
	effect := dr.UnionBubble()
	if byte(frame)&3 != 0 {
		step := int8(packedEffectByte4B7540(effect.HeightOscillation, 16))
		dr.Elevation = uint16(int32(int16(dr.Elevation)) + int32(step))
	}

	timer := packedEffectByte4B7540(effect.RadiusAnimation, 16)
	if timer != 0 {
		timer--
		effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 16, timer)
		if timer == 0 {
			phase := packedEffectByte4B7540(effect.RadiusAnimation, 8)
			radius := packedEffectByte4B7540(effect.RadiusAnimation, 0)
			switch phase {
			case 1:
				radius++
				effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 0, radius)
				if radius >= 5 {
					effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 8, 2)
				}
			case 2:
				radius--
				effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 0, radius)
				if radius == 0 {
					effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 8, 1)
				}
			default:
				radius--
				effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 0, radius)
				if radius == 0 {
					return true
				}
			}
			reset := packedEffectByte4B7540(effect.RadiusAnimation, 24)
			effect.RadiusAnimation = setPackedEffectByte4B7540(effect.RadiusAnimation, 16, reset)
		}
	}

	zTimer := packedEffectByte4B7540(effect.HeightOscillation, 8)
	if zTimer != 0 {
		zTimer--
		effect.HeightOscillation = setPackedEffectByte4B7540(effect.HeightOscillation, 8, zTimer)
		if zTimer == 0 {
			reset := packedEffectByte4B7540(effect.HeightOscillation, 0)
			step := packedEffectByte4B7540(effect.HeightOscillation, 16)
			effect.HeightOscillation = setPackedEffectByte4B7540(effect.HeightOscillation, 16, byte(0-step))
			effect.HeightOscillation = setPackedEffectByte4B7540(effect.HeightOscillation, 8, reset)
		}
	}
	return int16(dr.Elevation) < 0
}

// drawBubble4B7540 uses the packed PE32 color and animation words through the
// native drawable pointer.
func (c *Client) drawBubble4B7540(dr *client.Drawable, vp *noxrender.Viewport) int {
	startDecay, remove := prepareBubbleDraw4B7540(dr, c.srv.Frame())
	if startDecay {
		c.Objs.ScheduleDrawableExpiry_49B950(dr, int(c.srv.TickRate()))
	}
	if remove {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}

	visual := bubbleDrawVisualFor4B7540(dr, vp)
	glowColor := noxcolor.RGBA5551(visual.glowColor)
	centerColor := noxcolor.RGBA5551(visual.centerColor)
	c.r.DrawGlow_4B6720(visual.point, glowColor, int(visual.baseRadius), int(visual.baseRadius)+3)
	c.r.DrawPoint(visual.point, int(visual.baseRadius>>1), centerColor)
	if advanceBubbleDraw4B7540(dr, c.srv.Frame()) {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	return 1
}

type vortexDrawState4B9F50 struct {
	point       image.Point
	tail        image.Point
	pointColor  uint32
	tailColor   uint32
	glowSize    int
	pointRadius int
	inside      bool
	alive       bool
	nextAngle   byte
	nextRadius  byte
	nextZ       uint16
}

var vortexGray4B9F50 = nox_color_rgb_4344A0(170, 170, 170)

func vortexRadiusForZ4B9F50(z int16) int {
	const heightScale4BA1DD = float32(0.0025)
	// Both products are exact at binary64 precision for a signed WORD height.
	scaled := float64(z) * float64(heightScale4BA1DD) * 50
	return 50 - int(legacycrt.TruncateSignedDWORD(legacycrt.Float32TowardZero(scaled)))
}

func vortexDrawStateFor4B9F50(dr *client.Drawable, vp *noxrender.Viewport) vortexDrawState4B9F50 {
	effect := dr.UnionVortex()
	motion := effect.OrbitParameters
	angle := packedEffectByte4B7540(motion, 0)
	spin := int8(packedEffectByte4B7540(motion, 8))
	radius := int(packedEffectByte4B7540(motion, 16))
	rise := packedEffectByte4B7540(motion, 24)
	center := image.Pt(int(int32(effect.CenterX)), int(int32(effect.CenterY)))

	direction := sincosTable16[angle]
	pointWorld := center.Add(image.Pt(radius*direction.X/16, radius*direction.Y/16))
	point := vp.ToScreenPos(pointWorld).Add(image.Pt(0, -int(int16(dr.Elevation))))
	state := vortexDrawState4B9F50{
		point:       point,
		inside:      point.X > vp.Screen.Min.X && point.X < vp.Screen.Max.X && point.Y > vp.Screen.Min.Y && point.Y < vp.Screen.Max.Y,
		nextAngle:   angle + byte(spin),
		nextRadius:  byte(radius),
		nextZ:       dr.Elevation + uint16(rise),
		pointColor:  effect.GlowColor,
		glowSize:    3,
		pointRadius: 3,
	}
	if !state.inside {
		return state
	}
	if pointWorld.Y < center.Y {
		state.pointColor = vortexGray4B9F50
		state.glowSize = 2
		state.pointRadius = 2
	}

	tailAngle := byte(int(angle) - 2*int(spin))
	tailDirection := sincosTable16[tailAngle]
	tailWorld := center.Add(image.Pt(radius*tailDirection.X/16, radius*tailDirection.Y/16))
	state.tail = vp.ToScreenPos(tailWorld).Add(image.Pt(0, -int(int16(dr.Elevation))))
	state.tailColor = effect.GlowColor
	if tailWorld.Y < center.Y {
		state.tailColor = vortexGray4B9F50
	}

	remaining := vortexRadiusForZ4B9F50(int16(state.nextZ))
	state.alive = remaining > 0
	if state.alive {
		state.nextRadius = byte(remaining)
	}
	return state
}

func applyVortexDrawState4B9F50(dr *client.Drawable, state vortexDrawState4B9F50) {
	effect := dr.UnionVortex()
	effect.OrbitParameters = setPackedEffectByte4B7540(effect.OrbitParameters, 0, state.nextAngle)
	if state.alive {
		effect.OrbitParameters = setPackedEffectByte4B7540(effect.OrbitParameters, 16, state.nextRadius)
	}
	dr.Elevation = state.nextZ
}

// VortexDraw previously indexed the Drawable through a truncated int. Keep
// its orbit, front/back colors, altitude decay, and strict viewport bounds
// while reading the native-width Drawable directly.
func (c *Client) drawVortex4B9F50(dr *client.Drawable, vp *noxrender.Viewport) int {
	state := vortexDrawStateFor4B9F50(dr, vp)
	if !state.inside {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	// The existing state colors describe the glow's first color slot. The
	// original point and tail use the independent second slot (+436), with
	// gray selected separately when each point is behind the orbit center.
	effect := dr.UnionVortex()
	center := image.Pt(int(int32(effect.CenterX)), int(int32(effect.CenterY)))
	centerY := vp.ToScreenPos(center).Y - int(int16(dr.Elevation))
	pointColor := noxcolor.RGBA5551(effect.PointColor)
	tailColor := pointColor
	if state.point.Y < centerY {
		pointColor = noxcolor.RGBA5551(vortexGray4B9F50)
	}
	if state.tail.Y < centerY {
		tailColor = noxcolor.RGBA5551(vortexGray4B9F50)
	}
	c.r.DrawGlow_4B6720(state.point, noxcolor.RGBA5551(state.pointColor), state.glowSize, state.glowSize+2)
	c.r.Data().SetColor2(pointColor)
	c.r.DrawPoint(state.point, state.pointRadius, pointColor)
	c.r.AddPoint(state.point)
	c.r.AddPoint(state.tail)
	c.r.Data().SetColor2(tailColor)
	c.r.DrawLineFromPoints(tailColor)
	applyVortexDrawState4B9F50(dr, state)
	if !state.alive {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	return 1
}
