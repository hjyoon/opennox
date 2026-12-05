package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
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

func UnlinkDrawableEffect_495B50(fx *client.DrawableFX) { unlinkDrawableEffect_495B50(fx) }
func LinkDrawableEffect_495FC0(fx *client.DrawableFX, dr *client.Drawable) {
	linkDrawableEffect_495FC0(fx, dr)
}

func UpdateDrawableAudioLoop_45A9B0(source, listener *client.Drawable) {
	if UpdateDrawableAudioLoop45A9B0 != nil {
		UpdateDrawableAudioLoop45A9B0(source, listener)
	}
}

func drawableEffectListHead_6FA434() **client.DrawableFX {
	return (**client.DrawableFX)(unsafe.Pointer(memmap.PtrPtr(0x5D4594, 1203872)))
}

func linkDrawableEffect_495FC0(fx *client.DrawableFX, dr *client.Drawable) {
	if fx == nil || dr == nil {
		return
	}
	globalHead := drawableEffectListHead_6FA434()
	fx.Owner = dr
	fx.GlobalNext, fx.GlobalPrev = *globalHead, nil
	if fx.GlobalNext != nil {
		fx.GlobalNext.GlobalPrev = fx
	}
	*globalHead = fx
	fx.NextOnDrawable, fx.PreviousOnDrawable = dr.EffectListHead, nil
	if fx.NextOnDrawable != nil {
		fx.NextOnDrawable.PreviousOnDrawable = fx
	}
	dr.EffectListHead = fx
}

func unlinkDrawableEffect_495B50(fx *client.DrawableFX) {
	if fx == nil {
		return
	}
	if fx.GlobalNext != nil {
		fx.GlobalNext.GlobalPrev = fx.GlobalPrev
	}
	if fx.GlobalPrev != nil {
		fx.GlobalPrev.GlobalNext = fx.GlobalNext
	} else {
		*drawableEffectListHead_6FA434() = fx.GlobalNext
	}
	if fx.NextOnDrawable != nil {
		fx.NextOnDrawable.PreviousOnDrawable = fx.PreviousOnDrawable
	}
	if fx.PreviousOnDrawable != nil {
		fx.PreviousOnDrawable.NextOnDrawable = fx.NextOnDrawable
	} else if fx.Owner != nil {
		fx.Owner.EffectListHead = fx.NextOnDrawable
	}
	fx.Owner, fx.NextOnDrawable, fx.PreviousOnDrawable, fx.GlobalNext, fx.GlobalPrev = nil, nil, nil, nil, nil
}

func drawDrawableTrails_495BB0(dr *client.Drawable, vp *noxrender.Viewport) {
	if dr == nil || vp == nil {
		return
	}
	for fx := dr.EffectListHead; fx != nil; {
		next := fx.NextOnDrawable
		switch fx.Kind {
		case 1:
			drawSpriteTrail_495BF0(dr, fx, vp)
		case 2:
			drawLineTrail_495D00(dr, fx, vp)
		}
		fx = next
	}
}

func drawableTrailLength(dr *client.Drawable, fx *client.DrawableFX) (int, bool) {
	count := min(int(fx.TrailPointCount), len(fx.TrailPoints)-1)
	for i := range count {
		// Axis-aligned pairs count as collapsed in GAME.EXE.
		if fx.TrailPoints[i][0] != fx.TrailPoints[i+1][0] && fx.TrailPoints[i][1] != fx.TrailPoints[i+1][1] {
			return count, true
		}
	}
	if int32(dr.WorldPosition.X) != int32(dr.PreviousPositionX) || int32(dr.WorldPosition.Y) != int32(dr.PreviousPositionY) {
		return count, true
	}
	fx.TrailPointCount = 0
	return count, false
}

func advanceDrawableTrail(fx *client.DrawableFX, point image.Point, count int) {
	copy(fx.TrailPoints[1:count+1], fx.TrailPoints[:count])
	fx.TrailPoints[0] = [2]int32{int32(point.X), int32(point.Y)}
	fx.TrailPointCount = uint8(min(count+1, len(fx.TrailPoints)-1))
}

func drawSpriteTrail_495BF0(dr *client.Drawable, fx *client.DrawableFX, vp *noxrender.Viewport) int {
	if dr == nil || fx == nil || vp == nil {
		return 0
	}
	count, draw := drawableTrailLength(dr, fx)
	if !draw {
		return count
	}
	position := dr.Pos()
	data := GetClient().R2().Data()
	alpha := uint8(255)
	for i := range count {
		alpha -= 42
		data.SetAlphaEnabled(true)
		data.SetAlpha(alpha)
		dr.SetPos(image.Pt(int(fx.TrailPoints[i][0]), int(fx.TrailPoints[i][1])))
		dr.CallDraw(vp)
	}
	dr.SetPos(position)
	advanceDrawableTrail(fx, position, count)
	data.SetAlphaEnabled(false)
	return 1
}

func drawLineTrail_495D00(dr *client.Drawable, fx *client.DrawableFX, vp *noxrender.Viewport) int {
	if dr == nil || fx == nil || vp == nil {
		return 0
	}
	count, draw := drawableTrailLength(dr, fx)
	if !draw {
		return count
	}
	velocity := memmap.PtrT[[2]float32](0x587000, uintptr(194136+64*dr.AnimationFrame))
	dx := int32(vp.Screen.Min.X-vp.World.Min.X) + server.X87TruncateSignedDWORD419A70(-12*velocity[0])
	dy := int32(vp.Screen.Min.Y-vp.World.Min.Y) - int32(int16(dr.Elevation)) - int32(int16(dr.SpriteZOffset)) - 10 +
		server.X87TruncateSignedDWORD419A70(-12*velocity[1])
	previous := image.Pt(int(int32(dr.WorldPosition.X)+dx), int(int32(dr.WorldPosition.Y)+dy))
	r := GetClient().R2()
	data := r.Data()
	color := noxcolor.RGB5551Color(200, 200, 200)
	alpha := uint8(255)
	for i := range count {
		alpha -= 63
		data.SetAlphaEnabled(true)
		data.SetAlpha(alpha)
		current := image.Pt(int(fx.TrailPoints[i][0]+dx), int(fx.TrailPoints[i][1]+dy))
		data.SetColor2(color)
		r.AddPoint(previous)
		r.AddPoint(current)
		r.DrawLineFromPoints(data.Color2())
		previous = current
	}
	advanceDrawableTrail(fx, dr.Pos(), count)
	data.SetAlphaEnabled(false)
	return 1
}
