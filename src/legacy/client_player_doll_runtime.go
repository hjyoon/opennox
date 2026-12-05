package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

func drawInventoryPlayerDoll(left, top int32) int16 {
	x, y := left+11, top+15
	setMeterColor(clientRenderColors.black)
	drawMeterRect(x, y, 200, 200)
	if *memmap.PtrPtr(0x852978, 8) == nil {
		return 0
	}
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return 0
	}
	colors := player.Colors
	render := GetClient().R2()
	for i, color := range [...]uint32{colors.Hair, colors.Goatee, colors.ThirdMaterial, colors.Beard, colors.Mustache, colors.Skin} {
		render.Data().SetMaterial(i+1, noxcolor.RGBA5551(int32(color)))
	}
	base := uintptr(playerDollBaseImagesOffset_973A30)
	if colors.Skin == colors.Hair {
		base = playerDollBaldImagesOffset_973A38
	}
	variant := int32(player.Info().FemaleFlag())
	render.DrawImageAt(render.GetBag().AsImage(inventoryDollImage(base, variant)), image.Pt(int(x), int(y)))
	world := GetServer().S()
	armor := playerDollArmorImagesOffset_973A40 + 4*playerDollArmorLayers*uintptr(variant)
	for layer := int32(0); layer < playerDollArmorLayers; layer++ {
		if layer == 24 && player.ArmorEquip&2 != 0 {
			thing := world.Armor.ArmorTypeIndexForEquipBit_415CD0(2)
			drawInventoryDollEquipment(int32(thing), x, y, armor, 0, true)
		}
		bit := uint32(1) << layer
		if player.ArmorEquip&bit != 0 {
			thing := world.Armor.ArmorTypeIndexForEquipBit_415CD0(bit)
			drawInventoryDollEquipment(int32(thing), x, y, armor, layer, false)
		}
	}
	weapons := playerDollWeaponImagesOffset_973B20 + 4*playerDollWeaponLayers*uintptr(variant)
	var result int16
	for layer := int32(0); layer < playerDollWeaponLayers; layer++ {
		result = int16(player.WeaponEquip)
		bit := uint32(1) << layer
		if player.WeaponEquip&bit != 0 {
			thing := world.Weapons.WeaponTypeIndexForEquipBit_415840(bit)
			result = drawInventoryDollEquipment(int32(thing), x, y, weapons, layer, false)
		}
	}
	return result
}

func inventoryDollImage(offset uintptr, layer int32) noxrender.ImageHandle {
	return noxrender.ImageHandle(*memmap.PtrPtr(playerDollImageStorageBase, offset+4*uintptr(layer)))
}

func drawInventoryDollEquipment(typeID, x, y int32, offset uintptr, layer int32, cloak bool) int16 {
	item := inventoryStateFindType461600(uint32(typeID))
	if item == nil {
		return 0
	}
	modif := &GetServer().S().Modif
	if uint32(item.ObjClass)&0x2000000 != 0 {
		applyDrawableEquipmentMaterials(modif.ArmorDefinitionByType_413270(int(int32(item.TypeIDVal))), item)
	} else {
		applyDrawableEquipmentMaterials(modif.WeaponDefinitionByType_413250(int(int32(item.TypeIDVal))), item)
	}
	handle := inventoryDollImage(offset, layer)
	if cloak {
		handle = noxrender.ImageHandle(*memmap.PtrPtr(0x5D4594, playerDollCloakTopOffset_716620))
	}
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(handle), image.Pt(int(x), int(y)))
	return int16(uintptr(unsafe.Pointer(item)))
}
