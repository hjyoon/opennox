package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

type game3MaterialServices struct {
	definition func(uint32) *server.Modifier
	set        func(int32, int32, int32, int32) int32
}

func game3MaterialRuntime(s *server.Server, data *noxrender.RenderData) game3MaterialServices {
	return game3MaterialServices{
		definition: func(bit uint32) *server.Modifier {
			return s.Modif.WeaponDefinitionByType_413250(s.Weapons.WeaponTypeIndexForEquipBit_415840(bit))
		},
		set: func(ind, r, g, b int32) int32 {
			return SetMaterialRGB_4340A0(data, ind, r, g, b)
		},
	}
}

func SetWeaponMaterials_4B8E10(s *server.Server, data *noxrender.RenderData, entries *server.EquipWeaponData, appearanceBit uint32) {
	applyWeaponMaterialPalette_4B8E10(entries, uintptr(appearanceBit), game3MaterialRuntime(s, data))
}

func applyWeaponMaterialPalette_4B8E10(entries *[server.PlayerWeaponCnt]server.EquipmentData, appearanceToken uintptr, materials game3MaterialServices) uintptr {
	var entry *server.EquipmentData
	for i := range entries {
		if uintptr(entries[i].AppearanceBit) == appearanceToken {
			entry = &entries[i]
			break
		}
	}
	if entry == nil {
		return uintptr(unsafe.Pointer(entries)) + unsafe.Sizeof(*entries)
	}
	definition := materials.definition(uint32(appearanceToken))
	if definition == nil {
		return 0
	}
	for i := int32(1); i <= 6; i++ {
		color := definition.Colors[i]
		materials.set(i, int32(color.R), int32(color.G), int32(color.B))
	}
	materialSlots := definition.ColorIndexes()
	var result int32
	for i := range entry.ModifierEffects {
		result = 0
		if effectPointer := entry.ModifierEffects[i]; effectPointer != nil {
			color := (*server.ModifierEff)(effectPointer).Color
			result = materials.set(materialSlots[i], int32(color.R), int32(color.G), int32(color.B))
		}
	}
	return uintptr(uint32(result))
}
