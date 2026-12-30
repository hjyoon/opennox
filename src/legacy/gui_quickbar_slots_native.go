package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guispell.h"
*/
import "C"

import (
	"unsafe"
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
	return C.int(findEmptyCurrentQuickbarSlot_4612A0())
}

//export nox_xxx_buttonHaveSpellInBarMB_4612D0
func nox_xxx_buttonHaveSpellInBarMB_4612D0(id C.int) C.int {
	return C.int(quickbarHasSpell(int32(id)))
}

//export nox_xxx_buttonSetImgMB_461320
func nox_xxx_buttonSetImgMB_461320(slot C.int, dst *C.uint32_t) {
	writeQuickbarButtonPosition(int32(slot), (*rayPoint)(unsafe.Pointer(dst)))
}

//export sub_461360
func sub_461360(id C.int) C.int {
	return C.int(removeQuickbarSpell_461360(int32(id)))
}

//export sub_461400
func sub_461400() C.int { return C.int(RestoreQuickbarBackup_461400()) }

//export sub_461440
func sub_461440(value C.int) C.int {
	SetQuickbarRestorePending_461440(int(value))
	return value
}

//export sub_461450
func sub_461450() C.int {
	return C.int(QuickbarRestorePending_461450())
}
