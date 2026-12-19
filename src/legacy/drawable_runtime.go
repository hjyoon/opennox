package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

const (
	DrawableEffectPoolOffset_6FA430 = 0x6FA430 - 0x5D4594 // GAME.EXE 00495AC4 stores the effect pool handle.
	DrawableEffectHeadOffset_6FA434 = 0x6FA434 - 0x5D4594 // GAME.EXE 00495FF0 publishes the global effect list head.
)

var (
	highlightedDrawable_6E0154 *client.Drawable // GAME.EXE 00477340 stores the drawable chosen for highlighting.
	interactionDrawable_6E0158 *client.Drawable // 0047738B and 004773A9 store the drawable chosen for interaction.
)

func HighlightedDrawable_476F80() *client.Drawable            { return highlightedDrawable_6E0154 }
func CursorInteractionTarget_476F90() *client.Drawable        { return interactionDrawable_6E0158 }
func CursorHighlight_6E0154() *client.Drawable                { return highlightedDrawable_6E0154 }
func SetCursorHighlight_6E0154(dr *client.Drawable)           { highlightedDrawable_6E0154 = dr }
func CursorInteractionDrawable_6E0158() *client.Drawable      { return interactionDrawable_6E0158 }
func SetCursorInteractionDrawable_6E0158(dr *client.Drawable) { interactionDrawable_6E0158 = dr }

func UnlinkDrawableEffect_495B50(effect *client.DrawableFX) {
	unlinkDrawableEffect_495B50(effect)
}
func LinkDrawableEffect_495FC0(effect *client.DrawableFX, drawable *client.Drawable) {
	linkDrawableEffect_495FC0(effect, drawable)
}

func UpdateDrawableAudioLoop_45A9B0(source, listener *client.Drawable) {
	if UpdateDrawableAudioLoop45A9B0 != nil {
		UpdateDrawableAudioLoop45A9B0(source, listener)
	}
}

func drawableEffectListHead_6FA434() **client.DrawableFX {
	return (**client.DrawableFX)(unsafe.Pointer(memmap.PtrPtr(0x5D4594, DrawableEffectHeadOffset_6FA434)))
}

// linkDrawableEffect_495FC0 prepends the effect to both lists.
// GAME.EXE PE32 file offset 0x095FC0.
func linkDrawableEffect_495FC0(effect *client.DrawableFX, drawable *client.Drawable) {
	if effect == nil || drawable == nil {
		return
	}
	globalHead := drawableEffectListHead_6FA434()
	effect.Owner = drawable
	effect.GlobalNext, effect.GlobalPrev = *globalHead, nil
	if effect.GlobalNext != nil {
		effect.GlobalNext.GlobalPrev = effect
	}
	*globalHead = effect
	effect.NextOnDrawable, effect.PreviousOnDrawable = drawable.EffectListHead, nil
	if effect.NextOnDrawable != nil {
		effect.NextOnDrawable.PreviousOnDrawable = effect
	}
	drawable.EffectListHead = effect
}

// unlinkDrawableEffect_495B50 removes an owned effect from the global and
// drawable lists. GAME.EXE PE32 file offset 0x095B50.
func unlinkDrawableEffect_495B50(effect *client.DrawableFX) {
	if effect == nil || effect.Owner == nil {
		return
	}
	if effect.GlobalNext != nil {
		effect.GlobalNext.GlobalPrev = effect.GlobalPrev
	}
	if effect.GlobalPrev != nil {
		effect.GlobalPrev.GlobalNext = effect.GlobalNext
	} else {
		*drawableEffectListHead_6FA434() = effect.GlobalNext
	}
	if effect.NextOnDrawable != nil {
		effect.NextOnDrawable.PreviousOnDrawable = effect.PreviousOnDrawable
	}
	if effect.PreviousOnDrawable != nil {
		effect.PreviousOnDrawable.NextOnDrawable = effect.NextOnDrawable
	} else {
		effect.Owner.EffectListHead = effect.NextOnDrawable
	}
	effect.Owner, effect.NextOnDrawable, effect.PreviousOnDrawable = nil, nil, nil
	effect.GlobalNext, effect.GlobalPrev = nil, nil
}

// drawDrawableTrails_495BB0 saves the next effect before dispatching the
// current trail renderer. GAME.EXE PE32 file offset 0x095BB0.
func drawDrawableTrails_495BB0(drawable *client.Drawable, viewport *noxrender.Viewport) {
	if drawable == nil || viewport == nil {
		return
	}
	for effect := drawable.EffectListHead; effect != nil; {
		next := effect.NextOnDrawable
		switch effect.Kind {
		case client.DrawableEffectSpriteTrail:
			drawSpriteTrail_495BF0(drawable, effect, viewport)
		case client.DrawableEffectLineTrail:
			drawLineTrail_495D00(drawable, effect, viewport)
		}
		effect = next
	}
}

func drawableTrailSampleCount(effect *client.DrawableFX) int {
	return min(int(effect.TrailPointCount), len(effect.TrailPoints)-1)
}

// drawableTrailHasMotion_495C0F retains trails with a diagonal history pair
// or a current position change. GAME.EXE PE32 offsets 0x095C0F and 0x095D1B.
func drawableTrailHasMotion_495C0F(drawable *client.Drawable, effect *client.DrawableFX, sampleCount int) bool {
	for index := range sampleCount {
		point, olderPoint := effect.TrailPoints[index], effect.TrailPoints[index+1]
		if point[0] != olderPoint[0] && point[1] != olderPoint[1] {
			return true
		}
	}
	position := drawable.Pos()
	if uint32(position.X) != drawable.PreviousPositionX || uint32(position.Y) != drawable.PreviousPositionY {
		return true
	}
	effect.TrailPointCount = 0
	return false
}

// advanceDrawableTrail_495CB1 inserts the new world position using the sample
// count after drawing. GAME.EXE PE32 file offsets 0x095CB1 and 0x095EE3.
func advanceDrawableTrail_495CB1(effect *client.DrawableFX, worldPosition image.Point) {
	sampleCount := drawableTrailSampleCount(effect)
	copy(effect.TrailPoints[1:sampleCount+1], effect.TrailPoints[:sampleCount])
	effect.TrailPoints[0] = [2]int32{int32(worldPosition.X), int32(worldPosition.Y)}
	effect.TrailPointCount = uint8(min(sampleCount+1, len(effect.TrailPoints)-1))
}

// drawSpriteTrail_495BF0 replays the drawable at each remembered position.
// GAME.EXE PE32 file offset 0x095BF0.
func drawSpriteTrail_495BF0(drawable *client.Drawable, effect *client.DrawableFX, viewport *noxrender.Viewport) int {
	if drawable == nil || effect == nil || viewport == nil {
		return 0
	}
	sampleCount := drawableTrailSampleCount(effect)
	if !drawableTrailHasMotion_495C0F(drawable, effect, sampleCount) {
		return sampleCount
	}
	worldPosition := drawable.Pos()
	data := GetClient().R2().Data()
	alpha := uint8(255)
	// GAME.EXE 00495C9C reloads the count after the DRAW callback.
	for index := 0; index < drawableTrailSampleCount(effect); index++ {
		alpha -= 42
		data.SetAlphaEnabled(true)
		data.SetAlpha(alpha)
		point := effect.TrailPoints[index]
		drawable.SetPos(image.Pt(int(point[0]), int(point[1])))
		drawable.CallDraw(viewport)
	}
	drawable.SetPos(worldPosition)
	advanceDrawableTrail_495CB1(effect, worldPosition)
	data.SetAlphaEnabled(false)
	return 1
}

// lineTrailDirection_495DA7 selects the table entry for the entire trail.
// GAME.EXE 00495E58 and 00495E6E read the selected entry again for each sample.
func lineTrailDirection_495DA7(drawable *client.Drawable) *[2]float32 {
	const (
		lineTrailDirectionsOffset_5B6658 = 0x5B6658 - 0x587000
		lineTrailDirectionStride_495D8F  = 64
	)
	directionOffset := uintptr(lineTrailDirectionsOffset_5B6658 + lineTrailDirectionStride_495D8F*drawable.AnimationFrame)
	return memmap.PtrT[[2]float32](0x587000, directionOffset)
}

// lineTrailScreenPoint_495D61 projects one world point with the current
// viewport, signed sprite heights and values in the selected direction entry.
func lineTrailScreenPoint_495D61(drawable *client.Drawable, viewport *noxrender.Viewport, direction *[2]float32, worldPoint image.Point) image.Point {
	const lineTrailDirectionScale_583A0C = -12
	directionX := legacycrt.Float32TowardZero(float64(direction[0]) * lineTrailDirectionScale_583A0C)
	directionY := legacycrt.Float32TowardZero(float64(direction[1]) * lineTrailDirectionScale_583A0C)
	point := viewport.ToScreenPos(worldPoint)
	height := int32(drawable.Z()) + int32(int16(drawable.SpriteZOffset)) + 10
	x := int32(point.X) + server.X87TruncateSignedDWORD419A70(directionX)
	y := int32(point.Y) - height + server.X87TruncateSignedDWORD419A70(directionY)
	return image.Pt(int(x), int(y))
}

// drawLineTrail_495D00 follows the drawable's path with fading gray lines.
// GAME.EXE PE32 file offset 0x095D00.
func drawLineTrail_495D00(drawable *client.Drawable, effect *client.DrawableFX, viewport *noxrender.Viewport) int {
	if drawable == nil || effect == nil || viewport == nil {
		return 0
	}
	sampleCount := drawableTrailSampleCount(effect)
	if !drawableTrailHasMotion_495C0F(drawable, effect, sampleCount) {
		return sampleCount
	}
	direction := lineTrailDirection_495DA7(drawable)
	segmentStart := lineTrailScreenPoint_495D61(drawable, viewport, direction, drawable.Pos())
	render := GetClient().R2()
	data := render.Data()
	trailColor := noxcolor.RGB5551Color(200, 200, 200).Color32()
	alpha := uint8(255)
	for index := 0; index < drawableTrailSampleCount(effect); index++ {
		alpha -= 63 // GAME.EXE 00495E0D decrements a byte, which wraps on the fifth sample.
		data.SetAlphaEnabled(true)
		data.SetAlpha(alpha)
		point := effect.TrailPoints[index]
		worldPoint := image.Pt(int(point[0]), int(point[1]))
		segmentEnd := lineTrailScreenPoint_495D61(drawable, viewport, direction, worldPoint)
		data.SetColor2Packed(trailColor)
		render.AddPoint(segmentStart)
		render.AddPoint(segmentEnd)
		render.DrawLineFromPointsPacked(data.Color2Packed())
		segmentStart = segmentEnd
	}
	advanceDrawableTrail_495CB1(effect, drawable.Pos())
	data.SetAlphaEnabled(false)
	return 1
}
