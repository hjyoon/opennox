package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type clientSpecialDrawIdentities struct {
	generator, trigger, maiden, drainMana unsafe.Pointer
}

func init() {
	client.RegisterDraw("MonsterGeneratorDraw", clientSpecialDrawIDs.generator, client.DrawDataConditional, wrapDrawParse(parseConditionalAnimateDraw))
	client.BindDrawGo(clientSpecialDrawIDs.generator, DrawMonsterGenerator4BC750)
	client.RegisterDraw("TriggerDraw", clientSpecialDrawIDs.trigger, client.DrawDataNone, nil)
	client.BindDrawGo(clientSpecialDrawIDs.trigger, drawTriggerOutline_4BB9D0)
	client.BindDrawGo(clientSpecialDrawIDs.maiden, drawMaidenThing)
	client.RegisterDraw("DrainManaDraw", clientSpecialDrawIDs.drainMana, client.DrawDataNone, nil)
	client.BindDrawGo(clientSpecialDrawIDs.drainMana, func(*noxrender.Viewport, *client.Drawable) int32 { return 1 })
}

func drawMaidenThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	if !noxflags.HasGame(noxflags.GameMapEditor) {
		npc := GetServer().S().NPCs.ByNetCode_49A340(int(int32(drawable.NetCode32)))
		if npc == nil {
			return 1
		}
		colors := &npc.MaterialColors
		for i := range colors {
			GetClient().R2().Data().SetMaterial(i+1, noxcolor.RGBA5551(int(int32(colors[i]))))
		}
		return int32(Nox_thing_monster_draw(viewport, drawable))
	}
	for obj := GetServer().S().Objs.First(); obj != nil; obj = obj.Next() {
		if obj.Extent == drawable.NetCode32 {
			// The original selects by extent and reads the update record without a class check.
			colors := &(*server.MonsterUpdateData)(obj.UpdateData).Color
			for i := range colors {
				c := colors[i]
				setMaterialRGB4340A0(GetClient().R2().Data(), int32(i+1), int32(c.R), int32(c.G), int32(c.B))
			}
			break
		}
	}
	return int32(Nox_thing_monster_draw(viewport, drawable))
}

// drawTriggerOutline_4BB9D0 draws the four box edges in their original order.
// GAME.EXE PE32 file offset 0x0BB9D0.
func drawTriggerOutline_4BB9D0(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	north, west, east, south := drawable.ScreenBoxCorners(viewport)

	render := GetClient().R2()
	render.Data().SetColor2(noxcolor.RGBA5551(int(int32(clientRenderColors.black))))
	render.Data().SetAlphaEnabled(true)
	for _, line := range [...][2]image.Point{{north, east}, {south, east}, {north, west}, {south, west}} {
		render.AddPoint(line[0])
		render.AddPoint(line[1])
		render.DrawLineFromPoints(render.Data().Color2())
	}
	render.Data().SetAlphaEnabled(false)
	return 1
}

func setMaterialRGB4340A0(data *noxrender.RenderData, ind, r, g, b int32) int32 {
	expand := memmap.Uint32(0x973F18, 2376) != 0
	return data.SetMaterialRGBWithExpansion(int(ind), int(r), int(g), int(b), expand)
}

func Get_nox_thing_monster_gen_draw() unsafe.Pointer {
	return clientSpecialDrawIDs.generator
}

func Get_nox_thing_trigger_draw() unsafe.Pointer {
	return clientSpecialDrawIDs.trigger
}

func Get_nox_thing_maiden_draw() unsafe.Pointer {
	return clientSpecialDrawIDs.maiden
}
