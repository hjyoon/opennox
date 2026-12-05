package legacy

import (
	"image"
	"math"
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
	client.RegisterDraw("MonsterGeneratorDraw", clientSpecialDrawIDs.generator, 4, wrapDrawParse(parseConditionalAnimateDraw))
	client.BindDrawGo(clientSpecialDrawIDs.generator, DrawMonsterGenerator4BC750)
	client.RegisterDraw("TriggerDraw", clientSpecialDrawIDs.trigger, 0, nil)
	client.BindDrawGo(clientSpecialDrawIDs.trigger, drawTriggerThing)
	client.BindDrawGo(clientSpecialDrawIDs.maiden, drawMaidenThing)
	client.RegisterDraw("DrainManaDraw", clientSpecialDrawIDs.drainMana, 0, nil)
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

func drawTriggerThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	screenCenterX := int32(viewport.Screen.Min.X) - int32(viewport.World.Min.X) + int32(drawable.WorldPosition.X)
	screenCenterY := int32(viewport.Screen.Min.Y) - int32(viewport.World.Min.Y) + int32(drawable.WorldPosition.Y)
	box := &drawable.Shape.Box
	north := image.Pt(int(triggerDrawCoordinate(screenCenterX, box.NorthX)), int(triggerDrawCoordinate(screenCenterY, box.NorthY)))
	south := image.Pt(int(triggerDrawCoordinate(screenCenterX, box.SouthX)), int(triggerDrawCoordinate(screenCenterY, box.SouthY)))
	west := image.Pt(int(triggerDrawCoordinate(screenCenterX, box.WestX)), int(triggerDrawCoordinate(screenCenterY, box.WestY)))
	east := image.Pt(int(triggerDrawCoordinate(screenCenterX, box.EastX)), int(triggerDrawCoordinate(screenCenterY, box.EastY)))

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

func triggerDrawCoordinate(origin int32, offset float32) int32 {
	rounded := math.RoundToEven(float64(offset))
	if math.IsNaN(rounded) || rounded >= 1<<31 || rounded < -1<<31 {
		return origin + math.MinInt32
	}
	return origin + int32(rounded)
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
