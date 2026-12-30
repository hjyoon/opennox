package legacy

/*
#include "game2_book_native.h"
*/
import "C"

import (
	"image"
	"unsafe"
)

//export nox_xxx_netSpellRewardCli_45CFE0
func nox_xxx_netSpellRewardCli_45CFE0(id, level, notify, extra C.int) {
	applyClientSpellReward(int32(id), int32(level), int32(notify), int32(extra))
}

//export nox_xxx_bookSetForward_45D200
func nox_xxx_bookSetForward_45D200(kind C.uintptr_t, id C.int, position *C.int2) C.uintptr_t {
	return C.uintptr_t(setBookRewardPage_45D200(bookRewardKind(kind), int32(id), image.Pt(int(position.field_0), int(position.field_4))))
}

//export nox_xxx_abilityReward_45D290
func nox_xxx_abilityReward_45D290(id C.int, notify C.uintptr_t, extra C.int) {
	notifyClientAbilityReward(int32(id), uintptr(notify), int32(extra))
}

//export sub_45D320
func sub_45D320(id C.int) C.int {
	return C.int(removeClientBookSpell_45D320(int32(id)))
}

//export sub_45D400
func sub_45D400(id C.int) C.int {
	return C.int(removeClientBookGuide_45D400(int32(id)))
}

//export nox_xxx_clientQuestDisableAbility_45D4A0
func nox_xxx_clientQuestDisableAbility_45D4A0(id C.int) C.int {
	return C.int(disableClientBookAbility(int32(id)))
}

//export sub_45D500
func sub_45D500(show C.int) C.int { return C.int(updateBookVisibility_45D500(int32(show) != 0)) }

//export sub_45D550
func sub_45D550(position *C.uint32_t) C.int {
	return C.int(spellbookPageIconPosition_45D550((*[2]uint32)(unsafe.Pointer(position))))
}

func spellbookPageIconPosition_45D550(position *[2]uint32) int32 {
	if position == nil {
		return 0
	}
	x, y := (*C.uint)(unsafe.Pointer(&position[0])), (*C.uint)(unsafe.Pointer(&position[1]))
	return int32(nox_client_wndGetPosition_46AA60(bookDetails.page_icon, x, y))
}

//export nox_xxx_bookFillAll_45D570
func nox_xxx_bookFillAll_45D570(kind, id C.int) {
	startBookQuickbarReward_45D570(bookRewardKind(uint32(kind)), int32(id))
}

//export sub_45D7D0
func sub_45D7D0(a, b *C.int) C.int {
	return C.int(storeBookRewardPathSegment_45D7D0((*rayPoint)(unsafe.Pointer(a)), (*rayPoint)(unsafe.Pointer(b))))
}

//export sub_45D810
func sub_45D810() { DismissBookReward_45D810() }
