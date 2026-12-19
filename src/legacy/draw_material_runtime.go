package legacy

import (
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const materialChannelExpansionOffset_974860 = 0x974860 - 0x973F18

func materialChannelExpansionEnabled() bool {
	return memmap.Uint32(0x973F18, materialChannelExpansionOffset_974860) != 0
}

func SetMaterialRGB_4340A0(data *noxrender.RenderData, index, red, green, blue int32) int32 {
	return data.SetMaterialRGBWithExpansion(int(index), int(red), int(green), int(blue), materialChannelExpansionEnabled())
}

func SetPackedMaterial_4341D0(data *noxrender.RenderData, index int, packed uint32) {
	data.SetMaterialPackedWithExpansion(index, packed, materialChannelExpansionEnabled())
}

// ResetSpriteMaterials_4A9A10 restores materials 0 through 5 from the live
// white palette word. Player and NPC draws use the same range on reset.
func ResetSpriteMaterials_4A9A10(data *noxrender.RenderData) {
	for slot := 0; slot < 6; slot++ {
		SetPackedMaterial_4341D0(data, slot, clientRenderColors.white)
	}
}
