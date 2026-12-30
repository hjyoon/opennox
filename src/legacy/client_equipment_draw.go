package legacy

import (
	"unsafe"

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
	applyWeaponDrawableMaterials_4B95D0(drawable)
	return drawStaticThing(viewport, drawable)
}

func drawArmorThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	applyArmorDrawableMaterials_4B96F0(drawable)
	return drawStaticThing(viewport, drawable)
}

func drawAnimatedWeaponThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	applyWeaponDrawableMaterials_4B95D0(drawable)
	return drawAnimatedSprite_4BBD60(viewport, drawable)
}

func drawAnimatedArmorThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	applyArmorDrawableMaterials_4B96F0(drawable)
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
		point := drawableLabelPosition(viewport, drawable)
		if team := teamByFlagColor_418A80(flagDrawableTeamColor_4B94E0(drawable)); team != nil {
			render := GetClient().R2()
			render.Data().SetTextColorPacked(ClientHighlightColor_853BAC())
			name := team.NameUTF16()
			size, _ := measureWrappedTextNative_43F840(render, nil, name, 0, noxrender.TextPlain)
			point.X = int(int32(point.X) - int32(size.X)/2)
			drawStringNative_43F6E0(render, nil, name, point, noxrender.TextPlain)
		}
	}
	return 1
}

func teamByFlagColor_418A80(color int32) *server.Team {
	teams := &GetServer().S().Teams
	for team := teams.First(); team != nil; team = teams.Next(team) {
		if int32(team.ColorInd) == color {
			return team
		}
	}
	return nil
}

func flagDrawableTeamColor_4B94E0(drawable *client.Drawable) int32 {
	if drawable == nil || drawable.ObjClass&0x10000000 == 0 {
		return 0
	}
	return flagMaterialTeamColor_4B9470((**byte)(drawable.UnionItem().MaterialModifier))
}

func flagMaterialTeamColor_4B9470(material **byte) int32 {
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
		SetMaterialRGB_4340A0(GetClient().R2().Data(), int32(slot), int32(color.R), int32(color.G), int32(color.B))
	}
	if drawable == nil {
		return
	}
	item := drawable.UnionItem()
	for i, pointer := range [...]unsafe.Pointer{item.EffectivenessModifier, item.MaterialModifier, item.FirstEnchantment, item.SecondEnchantment} {
		if pointer != nil {
			color := (*server.ModifierEff)(pointer).Color
			slot := def.ColorIndexes()[i]
			SetMaterialRGB_4340A0(GetClient().R2().Data(), int32(slot), int32(color.R), int32(color.G), int32(color.B))
		}
	}
}

func applyWeaponDrawableMaterials_4B95D0(drawable *client.Drawable) *server.Modifier {
	def := GetServer().S().Modif.WeaponDefinitionByType_413250(int(int32(drawable.TypeIDVal)))
	applyDrawableEquipmentMaterials(def, drawable)
	return def
}

func applyDefaultWeaponMaterials_4B9650(thing int) *server.Modifier {
	def := GetServer().S().Modif.WeaponDefinitionByType_413250(thing)
	applyDrawableEquipmentMaterials(def, nil)
	return def
}

func applyArmorDrawableMaterials_4B96F0(drawable *client.Drawable) *server.Modifier {
	def := GetServer().S().Modif.ArmorDefinitionByType_413270(int(int32(drawable.TypeIDVal)))
	applyDrawableEquipmentMaterials(def, drawable)
	return def
}
