package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	playerDollBaseNamesOffset_5B32E0   = 180960
	playerDollBaldNamesOffset_5B32E8   = 180968
	playerDollArmorNamesOffset_5B32F0  = 180976
	playerDollWeaponNamesOffset_5B33C0 = 181184

	playerDollImageStorageBase          = 0x973A20
	playerDollBaseImagesOffset_973A30   = 16
	playerDollBaldImagesOffset_973A38   = 24
	playerDollArmorImagesOffset_973A40  = 32
	playerDollWeaponImagesOffset_973B20 = 256
	playerDollCloakTopOffset_716620     = 1319052
	playerDollArmorLayers               = 26
	playerDollWeaponLayers              = 27
)

func loadDollTexture(nameOffset, imageOffset uintptr) {
	name := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, nameOffset)))
	*memmap.PtrPtr(playerDollImageStorageBase, imageOffset) = unsafe.Pointer(Nox_xxx_gLoadImg(name).C())
}

func LoadPlayerDollTextures_4BFAD0() int {
	for variant := uintptr(0); variant < 2; variant++ {
		loadDollTexture(playerDollBaseNamesOffset_5B32E0+4*variant, playerDollBaseImagesOffset_973A30+4*variant)
		loadDollTexture(playerDollBaldNamesOffset_5B32E8+4*variant, playerDollBaldImagesOffset_973A38+4*variant)
		for layer := uintptr(0); layer < playerDollArmorLayers; layer++ {
			index := playerDollArmorLayers*variant + layer
			loadDollTexture(playerDollArmorNamesOffset_5B32F0+4*index, playerDollArmorImagesOffset_973A40+4*index)
		}
		for layer := uintptr(0); layer < playerDollWeaponLayers; layer++ {
			index := playerDollWeaponLayers*variant + layer
			loadDollTexture(playerDollWeaponNamesOffset_5B33C0+4*index, playerDollWeaponImagesOffset_973B20+4*index)
		}
	}
	*memmap.PtrPtr(0x5D4594, playerDollCloakTopOffset_716620) = unsafe.Pointer(Nox_xxx_gLoadImg("MaleMedievalCloakTop").C())
	return 1
}
