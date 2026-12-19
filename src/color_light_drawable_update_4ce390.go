package opennox

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Offsets within the ColorLightData block that starts at PE32 drawable +0x0B0.
const (
	colorLightFlagsOffset          = 0
	colorLightRedOffset            = 2
	colorLightGreenOffset          = 3
	colorLightBlueOffset           = 4
	colorLightIntensityOffset      = 50 // PE32 +0x0E2.
	colorLightPenumbraOffset       = 66 // PE32 +0x0F2.
	colorLightColorDelayOffset     = 82 // PE32 +0x102.
	colorLightIntensityDelayOffset = 84 // PE32 +0x104.
	colorLightPenumbraDelayOffset  = 86 // PE32 +0x106.
	colorLightTargetCodeOffset     = 88 // PE32 +0x108.
	colorLightRotationStartOffset  = 92 // PE32 +0x10C.
	colorLightRotationSpeedOffset  = 94 // PE32 +0x10E.
	colorLightRotationEndOffset    = 96 // PE32 +0x110.
	colorLightRotationEndLimit     = 98
)

const (
	colorLightLoopColor       = 1
	colorLightLoopIntensity   = 4
	colorLightLoopPenumbra    = 0x10
	colorLightTrackTarget     = 0x40
	colorLightRotate          = 0x80
	colorLightBoundedRotation = 0x100
)

type colorLightDrawableHooks4CE390 struct {
	mapEditor    func() bool
	frame        func() uint32
	fps          func() uint32
	delete       func(*client.Drawable)
	byStaticCode func(int) *client.Drawable
}

func (c *Client) colorLightDrawableHooks4CE390() colorLightDrawableHooks4CE390 {
	return colorLightDrawableHooks4CE390{
		mapEditor: func() bool { return noxflags.HasGame(noxflags.GameMapEditor) },
		frame:     c.srv.Frame,
		fps:       c.srv.TickRate,
		delete:    c.Objs.UnlinkUpdatingDrawable_49BCD0,
		byStaticCode: func(code int) *client.Drawable {
			return c.Objs.ByNetCodeStatic(code)
		},
	}
}

// updateColorLightDrawable4CE390 runs from the Go renderer and the legacy
// parser's registered update callback.
func updateColorLightDrawable4CE390(vp *noxrender.Viewport, dr *client.Drawable, hooks colorLightDrawableHooks4CE390) int {
	if vp == nil || dr == nil {
		return 1
	}
	keyframeCounts := dr.ColorLightKeyframeCountsWord()
	if *keyframeCounts&0x00ffffff == 0 {
		hooks.delete(dr)
		return 1
	}
	// The two bounds on each axis are signed DWORDs in GAME.EXE.
	pos := dr.Pos()
	x, y := int32(pos.X), int32(pos.Y)
	left, top := int32(vp.World.Min.X), int32(vp.World.Min.Y)
	if x < left-100 || x > left+int32(vp.Size.X)+100 ||
		y < top-100 || y > top+int32(vp.Size.Y)+100 {
		return 1
	}
	if hooks.mapEditor() {
		return 1
	}

	data := dr.ColorLightData()
	alterColorLightColor4CE440(dr, data, byte(*keyframeCounts), hooks.frame)
	alterColorLightIntensity4CE610(dr, data, byte(*keyframeCounts>>8), hooks.frame)
	animateColorLightPenumbra_4CE760(dr, data, byte(*keyframeCounts>>16), hooks.frame)
	rotateColorLight4CE960(dr, data, hooks)
	trackColorLight4CE8C0(dr, data, hooks.byStaticCode)
	return 1
}

func (c *Client) updateColorLightDrawable4CE390(vp *noxrender.Viewport, dr *client.Drawable) int {
	return updateColorLightDrawable4CE390(vp, dr, c.colorLightDrawableHooks4CE390())
}

func colorLightKeyFrames4CE440(cycle float64, count byte, delay uint16, loop bool) (from, to int, fraction float64) {
	from, to, subframe := colorLightFrameSelection4CE440(cycle, count, delay, loop)
	return from, to, colorLightDivideChop53_4CE440(float64(subframe), float64(delay))
}

func alterColorLightColor4CE440(dr *client.Drawable, data *[100]byte, count byte, frame func() uint32) {
	delay := binary.LittleEndian.Uint16(data[colorLightColorDelayOffset:colorLightIntensityDelayOffset])
	if int8(count) <= 1 || delay == 0 {
		return
	}
	cycle := colorLightDivideChop53_4CE440(float64(frame()), float64(uint32(delay)*uint32(count)))
	from, to, subframe := colorLightFrameSelection4CE440(cycle, count, delay, data[colorLightFlagsOffset]&colorLightLoopColor != 0)
	interpolate := func(offset int) byte {
		return byte(int64(colorLightLinear4CE440(int(data[offset+3*from]), int(data[offset+3*to]), subframe, delay)))
	}
	dr.SetLightColor(interpolate(colorLightRedOffset), interpolate(colorLightGreenOffset), interpolate(colorLightBlueOffset))
}

func alterColorLightIntensity4CE610(dr *client.Drawable, data *[100]byte, count byte, frame func() uint32) {
	delay := binary.LittleEndian.Uint16(data[colorLightIntensityDelayOffset:colorLightPenumbraDelayOffset])
	if int8(count) <= 1 || delay == 0 {
		return
	}
	cycle := colorLightDivideChop53_4CE440(float64(frame()), float64(uint32(delay)*uint32(count)))
	from, to, subframe := colorLightFrameSelection4CE440(cycle, count, delay, data[colorLightFlagsOffset]&colorLightLoopIntensity != 0)
	value := colorLightLinear4CE440(int(data[colorLightIntensityOffset+from]), int(data[colorLightIntensityOffset+to]), subframe, delay)
	dr.SetLightIntensity(fireballSpill32_52C790(value))
}

func animateColorLightPenumbra_4CE760(dr *client.Drawable, data *[100]byte, count byte, frame func() uint32) int {
	result := int(dr.LightDirectionMode)
	delay := binary.LittleEndian.Uint16(data[colorLightPenumbraDelayOffset:colorLightTargetCodeOffset])
	if result != 0 || int8(count) <= 1 || delay == 0 {
		return result
	}
	cycle := colorLightDivideChop53_4CE440(float64(frame()), float64(uint32(delay)*uint32(count)))
	from, to, subframe := colorLightFrameSelection4CE440(cycle, count, delay, data[colorLightFlagsOffset]&colorLightLoopPenumbra != 0)
	value := colorLightLinear4CE440(int(data[colorLightPenumbraOffset+from]), int(data[colorLightPenumbraOffset+to]), subframe, delay)
	return int(dr.SetLightPenumbra(int32(colorLightTruncate4CE960(value))))
}

func trackColorLight4CE8C0(dr *client.Drawable, data *[100]byte, byStaticCode func(int) *client.Drawable) {
	if data[colorLightFlagsOffset]&colorLightTrackTarget == 0 {
		return
	}
	target := byStaticCode(int(binary.LittleEndian.Uint32(data[colorLightTargetCodeOffset:colorLightRotationStartOffset])))
	if target == nil {
		return
	}
	dx := int32(uint32(target.WorldPosition.X) - uint32(dr.WorldPosition.X))
	dy := int32(uint32(target.WorldPosition.Y) - uint32(dr.WorldPosition.Y))
	dr.SetLightDirection(colorLightTrackedAngle4CE8C0(dx, dy))
}

func rotateColorLight4CE960(dr *client.Drawable, data *[100]byte, hooks colorLightDrawableHooks4CE390) {
	if dr.LightDirectionMode != 0 {
		return
	}
	flags := binary.LittleEndian.Uint16(data[colorLightFlagsOffset:colorLightRedOffset])
	step := int16(binary.LittleEndian.Uint16(data[colorLightRotationSpeedOffset:colorLightRotationEndOffset]))
	if flags&colorLightRotate == 0 || step == 0 {
		return
	}
	fps := float64(hooks.fps())
	span := 360.0
	if flags&colorLightBoundedRotation != 0 {
		span = float64(int(binary.LittleEndian.Uint16(data[colorLightRotationEndOffset:colorLightRotationEndLimit])) -
			int(binary.LittleEndian.Uint16(data[colorLightRotationStartOffset:colorLightRotationSpeedOffset])))
	}
	stepD := float64(step)
	basePeriod := colorLightDivide4CE960(span, stepD)
	frame := hooks.frame()
	period := fireballMulChop53_52C790(basePeriod, fps)
	cycle := colorLightDivide4CE960(float64(frame), period)
	whole := float64(int32(colorLightTruncate4CE960(cycle)))
	start := float64(binary.LittleEndian.Uint16(data[colorLightRotationStartOffset:colorLightRotationSpeedOffset]))
	phase := fireballAddChop53_52C790(cycle, -whole)
	phase = fireballMulChop53_52C790(phase, period)
	speed := colorLightDivide4CE960(stepD, fps)
	value := fireballAddChop53_52C790(fireballMulChop53_52C790(phase, speed), start)
	direction := int32(colorLightTruncate4CE960(value))
	if direction < 0 {
		direction += 360
	} else if direction >= 360 {
		direction -= 360
	}
	dr.SetLightDirection(direction)
}
