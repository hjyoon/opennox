package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guimeter.h"
#include "client__system__ctrlevnt.h"
#include "GAME2_3.h"

*/
import "C"

import (
	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_cliShowHideTubes_470AA0
func nox_xxx_cliShowHideTubes_470AA0(visible C.int) {
	SetFloatingPlayerTubesVisible_470AA0(int32(visible))
}

//export nox_xxx_guiHealthManaColorInit_470B00
func nox_xxx_guiHealthManaColorInit_470B00() *C.uchar {
	initClientMeterColors()
	return (*C.uchar)(memmap.PtrOff(0x5D4594, redPotionTypeOffset_6DFFE0))
}

//export sub_470D20
func sub_470D20(current, maximum C.int) C.int {
	return C.int(setClientStamina_470D20(int32(current), int32(maximum)))
}

//export sub_470D70
func sub_470D70() {
	hideClientCharges_470D70()
}

//export sub_470D90
func sub_470D90(current, maximum C.int) C.int {
	return C.int(setClientCharges_470D90(int32(current), int32(maximum)))
}

//export sub_470DE0
func sub_470DE0() C.int { return C.int(playLowHealthHeartbeat_470DE0()) }

//export sub_470E90
func sub_470E90(_ *C.nox_window, event C.int) C.int {
	return C.int(handleEquippedWeaponMeter_470E90(int(event)))
}

//export nox_win_init_cur_weapon
func nox_win_init_cur_weapon(parent *C.nox_window, x, y, width, height C.int) {
	initEquippedWeaponMeter(asWindow(parent), int32(x), int32(y), int32(width), int32(height))
}

//export sub_472080
func sub_472080() C.int {
	return C.int(updateClientStamina_472080())
}

//export sub_4720C0
func sub_4720C0(x, y C.int) C.int {
	nox_client_drawPixel_49EFA0(int32(x+1), int32(y))
	nox_client_drawRectFilledOpaque_49CE30(int32(x), int32(y+1), 3, 1)
	nox_client_drawPixel_49EFA0(int32(x+1), int32(y+2))
	return 0
}

//export nox_xxx_guiHealthManaTubeProc_472100
func nox_xxx_guiHealthManaTubeProc_472100(_ *C.nox_window, event C.int) C.int {
	return C.int(handleHealthManaTubeEvent_472100(int(event)))
}

//export sub_4721A0
func sub_4721A0(visible C.int) C.int { return C.int(setClientMeterVisibility_4721A0(visible != 0)) }

//export nox_xxx_cliPrepareGameplay2_4721D0
func nox_xxx_cliPrepareGameplay2_4721D0() C.int {
	return C.int(rebuildClientMeters())
}

//export nox_client_quickHealthPotion_472220
func nox_client_quickHealthPotion_472220() { Nox_client_quickHealthPotion_472220() }

//export nox_client_quickManaPotion_472240
func nox_client_quickManaPotion_472240() { Nox_client_quickManaPotion_472240() }

//export nox_client_quickCurePoisonPotion_472260
func nox_client_quickCurePoisonPotion_472260() { Nox_client_quickCurePoisonPotion_472260() }

//export sub_472280
func sub_472280() *C.wchar2_t { return (*C.wchar2_t)(refreshPotionShortcutLabels_472280()) }

//export sub_472310
func sub_472310() *C.uchar {
	return (*C.uchar)(refreshQuickPotionItems_472310().C())
}
