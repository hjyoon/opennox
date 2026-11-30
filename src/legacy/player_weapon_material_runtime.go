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
			return s.Modif.Nox_xxx_getProjectileClassById413250(s.Weapons.Sub_415840(bit))
		},
		set: func(ind, r, g, b int32) int32 {
			return setMaterialRGB4340A0(data, ind, r, g, b)
		},
	}
}

func SetWeaponMaterials4B8E10(s *server.Server, data *noxrender.RenderData, entries *server.EquipWeaponData, bit uint32) {
	game3EquipmentMaterials(entries, uintptr(bit), game3MaterialRuntime(s, data))
}

func game3EquipmentMaterials(entries *[server.PlayerWeaponCnt]server.EquipmentData, token uintptr, h game3MaterialServices) uintptr {
	var found *server.EquipmentData
	for i := range entries {
		if uintptr(entries[i].Field0) == token {
			found = &entries[i]
			break
		}
	}
	if found == nil {
		return uintptr(unsafe.Pointer(entries)) + unsafe.Sizeof(*entries)
	}
	def := h.definition(uint32(token))
	if def == nil {
		return 0
	}
	for i := int32(1); i <= 6; i++ {
		c := def.Colors12[i]
		h.set(i, int32(c.R), int32(c.G), int32(c.B))
	}
	inds := def.ColorIndexes()
	var result int32
	for i := range found.Field4 {
		result = 0
		if p := found.Field4[i]; p != nil {
			c := (*server.ModifierEff)(p).Color24
			result = h.set(inds[i], int32(c.R), int32(c.G), int32(c.B))
		}
	}
	return uintptr(uint32(result))
}
