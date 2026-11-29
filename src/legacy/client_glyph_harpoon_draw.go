package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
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
	client.RegisterDraw("GlyphDraw", glyphHarpoonDrawIDs.glyph, 3, wrapDrawParse(parseAnimateDraw))
	client.BindDrawGo(glyphHarpoonDrawIDs.glyph, drawGlyphThing)
	client.RegisterDraw("HarpoonDraw", glyphHarpoonDrawIDs.harpoon, 2, wrapDrawParse(parseSlaveDraw))
	client.BindDrawGo(glyphHarpoonDrawIDs.harpoon, drawStaticRandomThing)
	client.RegisterDraw("HarpoonRopeDraw", glyphHarpoonDrawIDs.rope, 0, nil)
	client.BindDrawGo(glyphHarpoonDrawIDs.rope, drawHarpoonRopeThing)
}

type GlyphDrawState struct {
	Visible  bool
	Alpha    byte
	Colorize bool
}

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
		if backbufferDepth >= 16 {
			state.Alpha = 255
		} else {
			state.Alpha = 128
		}
		return state
	}
	dx := int64(dr.PosVec.X) - int64(local.PosVec.X)
	dy := int64(dr.PosVec.Y) - int64(local.PosVec.Y)
	dist2 := dx*dx + dy*dy
	if dist2 >= 22500 {
		state.Visible = false
		return state
	}
	state.Alpha = byte(-56 - 200*dist2/22500)
	return state
}

func drawGlyphThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	state := GlyphDrawStateFor(drawable, local, noxflags.HasGame(noxflags.GameClient), 32)
	if !state.Visible {
		return 1
	}
	if state.Colorize {
		drawObjectSetTint(int32(Get_dword_8531A0_2572()))
	}
	drawObjectSetAlpha(state.Alpha)
	result := drawAnimatedThing(viewport, drawable)
	GetClient().R2().Data().SetAlphaEnabled(false)
	GetClient().R2().Data().SetColorize17(0)
	return result
}

func harpoonRopeEndpoint(code uint16) *client.Drawable {
	objects := &GetClient().Cli().Objs
	if code&0x8000 != 0 {
		return objects.ByNetCodeStatic(int(code & 0x7fff))
	}
	return objects.ByNetCodeDynamic(int(code))
}

func drawHarpoonRopeThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	ray := drawableEffectBytes(drawable)
	sourceCode := binary.LittleEndian.Uint32(ray[5:9])
	targetCode := binary.LittleEndian.Uint32(ray[9:13])
	x := int32(viewport.Screen.Min.X) - int32(viewport.World.Min.X)
	y := int32(viewport.Screen.Min.Y) - int32(viewport.World.Min.Y)
	var source, target game3LinePoint
	if ray[0] == 0 {
		source = game3LinePoint{x + int32(uint16(sourceCode)), y + int32(sourceCode>>16) - 20}
		target = game3LinePoint{x + int32(uint16(targetCode)), y + int32(targetCode>>16) - 20}
	} else {
		from, to := harpoonRopeEndpoint(uint16(sourceCode)), harpoonRopeEndpoint(uint16(targetCode))
		if from == nil || to == nil {
			return 1
		}
		offset := 8 * uintptr(from.AnimDir)
		source.x = x + int32(from.PosVec.X) + memmap.Int32(0x587000, 175864+offset)
		source.y = y + int32(from.PosVec.Y) + memmap.Int32(0x587000, 175868+offset)
		target.x = x + int32(to.PosVec.X)
		target.y = y + int32(to.PosVec.Y) - int32(int16(to.ZVal2)) - int32(int16(to.ZVal)) - 8
	}
	*memmap.PtrUint32(0x5D4594, 1312492) = game3EffectColor(144, 104, 64)
	*memmap.PtrUint32(0x5D4594, 1312496) = game3EffectColor(24, 16, 0)
	drawHarpoonLine(source, target)
	return 1
}

func drawHarpoonLine(a, b game3LinePoint) int32 {
	colorSet, lastEdge := false, false
	return game3HarpoonLines(a, b, func(start, end game3LinePoint, edge bool) int32 {
		render := GetClient().R2()
		if !colorSet || edge != lastEdge {
			offset := uintptr(1312492)
			if edge {
				offset = 1312496
			}
			render.Data().SetColor2(noxcolor.RGBA5551(int(memmap.Int32(0x5D4594, offset))))
			colorSet, lastEdge = true, edge
		}
		render.AddPoint(image.Pt(int(start.x), int(start.y)))
		render.AddPoint(image.Pt(int(end.x), int(end.y)))
		return int32(bool2int(render.DrawLineFromPoints(render.Data().Color2())))
	})
}

func drawableEffectBytes(dr *client.Drawable) *[20]byte {
	return (*[20]byte)(unsafe.Pointer(&dr.Union))
}

type game3LinePoint struct{ x, y int32 }

// game3HarpoonLines preserves the PE32 geometry and the three draw-call order.
// Keeping the scalar geometry separate also allows bounded original controls.
func game3HarpoonLines(a, b game3LinePoint, draw func(game3LinePoint, game3LinePoint, bool) int32) int32 {
	draw(a, b, false)
	dx, dy := b.x-a.x, b.y-a.y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx <= dy {
		draw(game3LinePoint{a.x - 1, a.y}, game3LinePoint{b.x - 1, b.y}, true)
		return draw(game3LinePoint{a.x + 1, a.y}, game3LinePoint{b.x + 1, b.y}, true)
	}
	draw(game3LinePoint{a.x, a.y - 1}, game3LinePoint{b.x, b.y - 1}, true)
	return draw(game3LinePoint{a.x, a.y + 1}, game3LinePoint{b.x, b.y + 1}, true)
}

func Get_nox_thing_glyph_draw() unsafe.Pointer {
	return glyphHarpoonDrawIDs.glyph
}
