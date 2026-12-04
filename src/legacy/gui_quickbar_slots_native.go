package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guispell.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_460D50
func sub_460D50() C.int {
	DestroyGameplayQuickbar_460D50()
	return 0
}

//export nox_xxx_cliPrepareGameplay1_460E60
func nox_xxx_cliPrepareGameplay1_460E60() C.int { return C.int(Nox_xxx_cliPrepareGameplay1_460E60()) }

//export sub_460EA0
func sub_460EA0(show C.int) C.int {
	return sub_460B90(show)
}

//export nox_xxx_buttonFindFirstEmptySlot_461250
func nox_xxx_buttonFindFirstEmptySlot_461250() C.int {
	return C.int(findFirstQuickbarSlot())
}

//export sub_4612A0
func sub_4612A0() C.int {
	return C.int(findEmptyCurrentQuickbarSlot())
}

//export nox_xxx_buttonHaveSpellInBarMB_4612D0
func nox_xxx_buttonHaveSpellInBarMB_4612D0(id C.int) C.int {
	return C.int(quickbarHasSpell(int32(id)))
}

//export nox_xxx_buttonSetImgMB_461320
func nox_xxx_buttonSetImgMB_461320(slot C.int, dst *C.uint32_t) {
	writeQuickbarButtonPosition(int32(slot), (*[2]uint32)(unsafe.Pointer(dst)))
}

//export sub_461360
func sub_461360(id C.int) C.int {
	return C.int(removeQuickbarSpell(int32(id)))
}

//export sub_461400
func sub_461400() C.int { return C.int(restoreQuickbarBackup()) }

//export sub_461440
func sub_461440(value C.int) C.int {
	setQuickbarMapFlag(int32(value))
	return value
}

//export sub_461450
func sub_461450() C.int {
	return C.int(memmap.Int32(0x5D4594, 1049688))
}
