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

func projectEffectPosition4B7540(vp *noxrender.Viewport, world image.Point, elevation int16) image.Point {
	point := vp.ToScreenPos(world)
	point.Y -= int(elevation)
	// The original draw entry computes both coordinates in DWORD registers.
	return image.Pt(int(int32(point.X)), int(int32(point.Y)))
}

// startBubbleDecay4B7540 resets both radius timers at the first expired frame.
func startBubbleDecay4B7540(dr *client.Drawable, frame uint32) bool {
	effect := dr.UnionBubble()
	if effect.Phase == client.BubbleDecaying || dr.ExpiryFrame == 0 || dr.ExpiryFrame > frame {
		return false
	}
	effect.Phase = client.BubbleDecaying
	effect.RadiusTimer, effect.RadiusInterval = 4, 4
	return true
}

// advanceBubbleDraw4B7540 applies the post-draw animation state. It returns
// true when the caller must remove the drawable after the frame was drawn.
func advanceBubbleDraw4B7540(dr *client.Drawable, frame uint32) bool {
	effect := dr.UnionBubble()
	if frame&3 != 0 {
		dr.Elevation += uint16(effect.HeightStep)
	}

	if effect.RadiusTimer != 0 {
		effect.RadiusTimer--
		if effect.RadiusTimer == 0 {
			switch effect.Phase {
			case client.BubbleGrowing:
				effect.Radius++
				if effect.Radius >= 5 {
					effect.Phase = client.BubbleShrinking
				}
			default:
				effect.Radius--
				if effect.Radius == 0 {
					if effect.Phase != client.BubbleShrinking {
						return true
					}
					effect.Phase = client.BubbleGrowing
				}
			}
			effect.RadiusTimer = effect.RadiusInterval
		}
	}

	if effect.HeightTimer != 0 {
		effect.HeightTimer--
		if effect.HeightTimer == 0 {
			effect.HeightStep = -effect.HeightStep
			effect.HeightTimer = effect.HeightInterval
		}
	}
	return int16(dr.Elevation) < 0
}

// drawBubble4B7540 uses the PE32 color words and byte-sized animation fields.
func (c *Client) drawBubble4B7540(dr *client.Drawable, vp *noxrender.Viewport) int {
	if startBubbleDecay4B7540(dr, c.srv.Frame()) {
		c.Objs.ScheduleDrawableExpiry_49B950(dr, int(c.srv.TickRate()))
	}
	effect := dr.UnionBubble()
	if effect.Phase == client.BubbleDecaying && effect.Radius == 0 {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}

	point := projectEffectPosition4B7540(vp, dr.WorldPosition, int16(dr.Elevation))
	radius := int(effect.Radius)
	c.r.DrawGlow_4B6720(point, noxcolor.RGBA5551(effect.GlowColor), radius, radius+3)
	centerColor := effect.CenterColor
	c.r.Data().SetColor2Packed(centerColor)
	c.r.DrawPointPacked(point, int(effect.Radius>>1), centerColor)
	if advanceBubbleDraw4B7540(dr, c.srv.Frame()) {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	return 1
}

type vortexDrawState4B9F50 struct {
	point      image.Point
	tail       image.Point
	glowColor  uint32
	pointColor uint32
	tailColor  uint32
	glowRadius int
	inside     bool
	alive      bool
	nextAngle  byte
	nextRadius byte
	nextZ      uint16
}

var vortexGray4B9F50 = nox_color_rgb_4344A0(170, 170, 170)

func vortexRadiusForZ4B9F50(z int16) int {
	const heightScale4BA1DD = float32(0.0025)
	// Both products are exact at binary64 precision for a signed WORD height.
	scaled := float64(z) * float64(heightScale4BA1DD) * 50
	return 50 - int(legacycrt.TruncateSignedDWORD(legacycrt.Float32TowardZero(scaled)))
}

// vortexOrbitPoint4B9F50 compares the depth in world space before projection.
func vortexOrbitPoint4B9F50(vp *noxrender.Viewport, effect *client.DrawableUnionVortex, angle byte, elevation int16) (image.Point, bool) {
	direction := sincosTable16[angle]
	radius := int(effect.Radius)
	x := effect.CenterX + int32(radius*direction.X/16)
	y := effect.CenterY + int32(radius*direction.Y/16)
	return projectEffectPosition4B7540(vp, image.Pt(int(x), int(y)), elevation), y < effect.CenterY
}

func vortexDrawStateFor4B9F50(dr *client.Drawable, vp *noxrender.Viewport) vortexDrawState4B9F50 {
	effect := dr.UnionVortex()
	height := int16(dr.Elevation)
	point, pointBehind := vortexOrbitPoint4B9F50(vp, effect, effect.Angle, height)
	state := vortexDrawState4B9F50{
		point:  point,
		inside: point.X > vp.Screen.Min.X && point.X < vp.Screen.Max.X && point.Y > vp.Screen.Min.Y && point.Y < vp.Screen.Max.Y,
	}
	if !state.inside {
		return state
	}

	state.glowColor, state.pointColor, state.glowRadius = effect.GlowColor, effect.PointColor, 3
	if pointBehind {
		state.glowColor = vortexGray4B9F50
		state.pointColor = vortexGray4B9F50
		state.glowRadius = 2
	}

	tailAngle := effect.Angle - 2*byte(effect.Spin)
	tail, tailBehind := vortexOrbitPoint4B9F50(vp, effect, tailAngle, height)
	state.tail, state.tailColor = tail, effect.PointColor
	if tailBehind {
		state.tailColor = vortexGray4B9F50
	}

	state.nextAngle = effect.Angle + byte(effect.Spin)
	state.nextZ = dr.Elevation + uint16(effect.Rise)
	remaining := vortexRadiusForZ4B9F50(int16(state.nextZ))
	state.alive = remaining > 0
	if state.alive {
		state.nextRadius = byte(remaining)
	}
	return state
}

func applyVortexDrawState4B9F50(dr *client.Drawable, state vortexDrawState4B9F50) {
	effect := dr.UnionVortex()
	effect.Angle = state.nextAngle
	if state.alive {
		effect.Radius = state.nextRadius
	}
	dr.Elevation = state.nextZ
}

// drawVortex4B9F50 draws the orbit point and tail before advancing the drawable.
func (c *Client) drawVortex4B9F50(dr *client.Drawable, vp *noxrender.Viewport) int {
	state := vortexDrawStateFor4B9F50(dr, vp)
	if !state.inside {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	c.r.DrawGlow_4B6720(state.point, noxcolor.RGBA5551(state.glowColor), state.glowRadius, state.glowRadius+2)
	c.r.Data().SetColor2Packed(state.pointColor)
	c.r.DrawPointPacked(state.point, state.glowRadius, state.pointColor)
	c.r.AddPoint(state.point)
	c.r.AddPoint(state.tail)
	c.r.Data().SetColor2Packed(state.tailColor)
	c.r.DrawLineFromPointsPacked(state.tailColor)
	applyVortexDrawState4B9F50(dr, state)
	if !state.alive {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	return 1
}
