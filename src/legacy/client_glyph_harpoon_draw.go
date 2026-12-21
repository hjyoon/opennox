package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type glyphHarpoonDrawIdentities struct {
	glyph, harpoon, rope unsafe.Pointer
}

func init() {
	client.RegisterDraw("GlyphDraw", glyphHarpoonDrawIDs.glyph, client.DrawDataAnimated, wrapDrawParse(parseAnimatedDraw_44B390))
	client.BindDrawGo(glyphHarpoonDrawIDs.glyph, drawGlyphThing)
	client.RegisterDraw("HarpoonDraw", glyphHarpoonDrawIDs.harpoon, client.DrawDataImageList, wrapDrawParse(parseSlaveDraw_44C120))
	client.BindDrawGo(glyphHarpoonDrawIDs.harpoon, drawStaticRandomThing)
	client.RegisterDraw("HarpoonRopeDraw", glyphHarpoonDrawIDs.rope, client.DrawDataNone, nil)
	client.BindDrawGo(glyphHarpoonDrawIDs.rope, drawHarpoonRopeThing)
}

type GlyphDrawState struct {
	Visible  bool
	Alpha    byte
	Colorize bool
}

const (
	glyphDrawRangeSquared_4B9D0A = 150 * 150
	glyphNearAlpha_4B9D26        = 200
)

func GlyphDrawStateFor(dr, local *client.Drawable, gameClient bool, backbufferDepth uint32) GlyphDrawState {
	if dr == nil {
		return GlyphDrawState{}
	}
	// The original x86 routine reused the low byte of the drawable pointer outside client mode.
	state := GlyphDrawState{Visible: true, Alpha: byte(uintptr(unsafe.Pointer(dr)))}
	if !gameClient || local == nil {
		return state
	}
	if dr.ObjFlags&0x40000000 != 0 {
		state.Alpha = 255
		return state
	}
	if local.HasEnchant(server.ENCHANT_INFRAVISION) {
		state.Colorize = true
		if int32(backbufferDepth) >= 16 {
			state.Alpha = 255
		} else {
			state.Alpha = 128
		}
		return state
	}
	dx := int32(dr.WorldPosition.X) - int32(local.WorldPosition.X)
	dy := int32(dr.WorldPosition.Y) - int32(local.WorldPosition.Y)
	distanceSquared := dx*dx + dy*dy
	if distanceSquared >= glyphDrawRangeSquared_4B9D0A {
		state.Visible = false
		return state
	}
	// GAME.EXE 004B9D1C truncates the scaled distance to a signed DWORD.
	state.Alpha = byte(glyphNearAlpha_4B9D26 - glyphNearAlpha_4B9D26*distanceSquared/glyphDrawRangeSquared_4B9D0A)
	return state
}

func drawGlyphThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	state := GlyphDrawStateFor(drawable, local, noxflags.HasGame(noxflags.GameClient), 16)
	if !state.Visible {
		return 1
	}
	if state.Colorize {
		drawObjectSetTint(int32(ClientHighlightColor_853BAC()))
	}
	drawObjectSetAlpha(state.Alpha)
	result := drawAnimatedSprite_4BBD60(viewport, drawable)
	GetClient().R2().Data().SetAlphaEnabled(false)
	GetClient().R2().Data().SetColorization_434600(0)
	return result
}

func harpoonRopeEndpoint(code uint16) *client.Drawable {
	objects := &GetClient().Cli().Objs
	if code&0x8000 != 0 {
		return objects.ByNetCodeStatic(int(code & 0x7fff))
	}
	return objects.ByNetCodeDynamic(int(code))
}

const (
	harpoonRopeColorOffset_714C80   = 0x714C80 - 0x5D4594
	harpoonRopeOutlineOffset_714C84 = 0x714C84 - 0x5D4594
)

func drawHarpoonRopeThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	ray := drawable.UnionRay()
	sourceCode := binary.LittleEndian.Uint32(ray.SourceEndpoint[:])
	targetCode := binary.LittleEndian.Uint32(ray.TargetEndpoint[:])
	x := int32(viewport.Screen.Min.X) - int32(viewport.World.Min.X)
	y := int32(viewport.Screen.Min.Y) - int32(viewport.World.Min.Y)
	var source, target rayPoint
	if ray.UsesNetCodes == 0 {
		source = rayPoint{x + int32(uint16(sourceCode)), y + int32(sourceCode>>16) - 20}
		target = rayPoint{x + int32(uint16(targetCode)), y + int32(targetCode>>16) - 20}
	} else {
		from, to := harpoonRopeEndpoint(uint16(sourceCode)), harpoonRopeEndpoint(uint16(targetCode))
		if from == nil || to == nil {
			return 1
		}
		offset := 8 * uintptr(from.AnimationDirection)
		source.x = x + int32(from.WorldPosition.X) + memmap.Int32(0x587000, 175864+offset)
		source.y = y + int32(from.WorldPosition.Y) + memmap.Int32(0x587000, 175868+offset)
		target.x = x + int32(to.WorldPosition.X)
		target.y = y + int32(to.WorldPosition.Y) - int32(int16(to.SpriteZOffset)) - int32(int16(to.Elevation)) - 8
	}
	*memmap.PtrUint32(0x5D4594, harpoonRopeColorOffset_714C80) = game3EffectColor(144, 104, 64)
	*memmap.PtrUint32(0x5D4594, harpoonRopeOutlineOffset_714C84) = game3EffectColor(24, 16, 0)
	drawHarpoonLine_4B63B0(source, target)
	return 1
}

func drawHarpoonLine_4B63B0(a, b rayPoint) int32 {
	render := GetClient().R2()
	data := render.Data()
	colorSet, lastEdge := false, false
	return drawHarpoonStrokes_4B63B0(a, b, func(start, end rayPoint, edge bool) int32 {
		if !colorSet || edge != lastEdge {
			offset := uintptr(harpoonRopeColorOffset_714C80)
			if edge {
				offset = harpoonRopeOutlineOffset_714C84
			}
			data.SetColor2Packed(memmap.Uint32(0x5D4594, offset))
			colorSet, lastEdge = true, edge
		}
		render.AddPoint(image.Pt(int(start.x), int(start.y)))
		render.AddPoint(image.Pt(int(end.x), int(end.y)))
		return int32(bool2int(render.DrawLineFromPointsPacked(data.Color2Packed())))
	})
}

// drawHarpoonStrokes_4B63B0 preserves the PE32 geometry and the three draw-call order.
// Keeping the scalar geometry separate also allows bounded original controls.
func drawHarpoonStrokes_4B63B0(a, b rayPoint, draw func(rayPoint, rayPoint, bool) int32) int32 {
	draw(a, b, false)
	dx, dy := b.x-a.x, b.y-a.y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx <= dy {
		draw(rayPoint{a.x - 1, a.y}, rayPoint{b.x - 1, b.y}, true)
		return draw(rayPoint{a.x + 1, a.y}, rayPoint{b.x + 1, b.y}, true)
	}
	draw(rayPoint{a.x, a.y - 1}, rayPoint{b.x, b.y - 1}, true)
	return draw(rayPoint{a.x, a.y + 1}, rayPoint{b.x, b.y + 1}, true)
}

func Get_nox_thing_glyph_draw() unsafe.Pointer {
	return glyphHarpoonDrawIDs.glyph
}
