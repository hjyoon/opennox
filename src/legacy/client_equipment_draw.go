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

type clientEquipmentDrawIdentities struct {
	weapon, armor, weaponAnimation, armorAnimation, flag, base unsafe.Pointer
}

func init() {
	client.RegisterDraw("WeaponDraw", clientEquipmentDrawIDs.weapon, client.DrawDataStatic, wrapDrawParse(parseStaticDraw_44C160))
	client.BindDrawGo(clientEquipmentDrawIDs.weapon, drawWeaponThing)
	client.RegisterDraw("ArmorDraw", clientEquipmentDrawIDs.armor, client.DrawDataStatic, wrapDrawParse(parseStaticDraw_44C160))
	client.BindDrawGo(clientEquipmentDrawIDs.armor, drawArmorThing)
	client.RegisterDraw("WeaponAnimateDraw", clientEquipmentDrawIDs.weaponAnimation, client.DrawDataAnimated, wrapDrawParse(parseAnimatedDraw_44B390))
	client.BindDrawGo(clientEquipmentDrawIDs.weaponAnimation, drawAnimatedWeaponThing)
	client.RegisterDraw("ArmorAnimateDraw", clientEquipmentDrawIDs.armorAnimation, client.DrawDataAnimated, wrapDrawParse(parseAnimatedDraw_44B390))
	client.BindDrawGo(clientEquipmentDrawIDs.armorAnimation, drawAnimatedArmorThing)
	client.RegisterDraw("FlagDraw", clientEquipmentDrawIDs.flag, client.DrawDataAnimated, wrapDrawParse(parseAnimatedDraw_44B390))
	client.BindDrawGo(clientEquipmentDrawIDs.flag, drawTeamFlag_4B9500)
	client.RegisterDraw("BaseDraw", clientEquipmentDrawIDs.base, client.DrawDataStatic, wrapDrawParse(parseStaticDraw_44C160))
	client.BindDrawGo(clientEquipmentDrawIDs.base, drawBaseThing)
}

func drawWeaponThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	weaponDrawableMaterials(drawable)
	return drawStaticThing(viewport, drawable)
}

func drawArmorThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	armorDrawableMaterials(drawable)
	return drawStaticThing(viewport, drawable)
}

func drawAnimatedWeaponThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	weaponDrawableMaterials(drawable)
	return drawAnimatedSprite_4BBD60(viewport, drawable)
}

func drawAnimatedArmorThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	armorDrawableMaterials(drawable)
	return drawAnimatedSprite_4BBD60(viewport, drawable)
}

func drawBaseThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	drawWeaponThing(viewport, drawable)
	return 1
}

// drawTeamFlag_4B9500 draws the flag and centers the team name in Chat mode.
// GAME.EXE PE32 file offset 0x0B9500.
func drawTeamFlag_4B9500(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	drawAnimatedWeaponThing(viewport, drawable)
	if noxflags.HasGame(noxflags.GameModeChat) && drawable.ObjFlags&0x1000000 != 0 {
		x := int32(viewport.Screen.Min.X) + int32(drawable.WorldPosition.X) - int32(viewport.World.Min.X)
		y := int32(viewport.Screen.Min.Y) + int32(drawable.WorldPosition.Y) - int32(int16(drawable.Elevation)) -
			server.X87TruncateSignedDWORD419A70(drawable.ZSizeMax) - int32(viewport.World.Min.Y)
		if team := teamByFlagColor(flagDrawableColor(drawable)); team != nil {
			render := GetClient().R2()
			render.Data().SetTextColor(noxcolor.RGBA5551(int(int32(ClientHighlightColor_853BAC()))))
			name := team.NameUTF16()
			size, _ := measureWrappedTextNative_43F840(render, nil, name, 0, noxrender.TextPlain)
			drawStringNative_43F6E0(render, nil, name, image.Pt(int(x-int32(size.X)/2), int(y)), noxrender.TextPlain)
		}
	}
	return 1
}

func teamByFlagColor(color int32) *server.Team {
	teams := &GetServer().S().Teams
	for team := teams.First(); team != nil; team = teams.Next(team) {
		if int32(team.ColorInd) == color {
			return team
		}
	}
	return nil
}

func flagDrawableColor(drawable *client.Drawable) int32 {
	if drawable == nil || drawable.ObjClass&0x10000000 == 0 {
		return 0
	}
	return flagMaterialColor((**byte)(drawable.UnionItem().MaterialModifier))
}

func flagMaterialColor(material **byte) int32 {
	if material == nil {
		return 0
	}
	for offset := uintptr(177488); ; offset += 8 {
		name := *memmap.PtrPtr(0x587000, offset)
		if name == nil {
			return 0
		}
		if equalCStrings(unsafe.Pointer(*material), name) {
			return memmap.Int32(0x587000, offset+4)
		}
	}
}

func applyDrawableEquipmentMaterials(def *server.Modifier, drawable *client.Drawable) {
	if def == nil {
		return
	}
	for slot := 1; slot <= 6; slot++ {
		color := def.Colors[slot]
		setMaterialRGB4340A0(GetClient().R2().Data(), int32(slot), int32(color.R), int32(color.G), int32(color.B))
	}
	if drawable == nil {
		return
	}
	item := drawable.UnionItem()
	for i, pointer := range [...]unsafe.Pointer{item.EffectivenessModifier, item.MaterialModifier, item.FirstEnchantment, item.SecondEnchantment} {
		if pointer != nil {
			color := (*server.ModifierEff)(pointer).Color
			slot := def.ColorIndexes()[i]
			setMaterialRGB4340A0(GetClient().R2().Data(), int32(slot), int32(color.R), int32(color.G), int32(color.B))
		}
	}
}

func weaponDrawableMaterials(drawable *client.Drawable) *server.Modifier {
	def := GetServer().S().Modif.WeaponDefinitionByType_413250(int(int32(drawable.TypeIDVal)))
	applyDrawableEquipmentMaterials(def, drawable)
	return def
}

func armorDrawableMaterials(drawable *client.Drawable) *server.Modifier {
	def := GetServer().S().Modif.ArmorDefinitionByType_413270(int(int32(drawable.TypeIDVal)))
	applyDrawableEquipmentMaterials(def, drawable)
	return def
}
