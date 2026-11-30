package legacy

/*
#include "cgo_const.h"
#include "game2_book_native.h"
*/
import "C"

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

//export nox_xxx_bookCreatureTest_4D70C0
func nox_xxx_bookCreatureTest_4D70C0(id C.int) C.int {
	return C.int(bool2int(noxflags.HasGame(noxflags.GameModeQuest) || id < 37 || id > 40))
}

//export sub_4D7100
func sub_4D7100(id C.int) C.int {
	return C.int(bool2int(noxflags.HasGame(noxflags.GameModeQuest) || id < 111 || id > 114))
}

// Cgo omits the packed info member; use the existing native Player accessor.
func game2PlayerClass(p *C.nox_playerInfo) C.uchar {
	return C.uchar(asPlayerS(p).PlayerClass())
}

func bookSelectedPlayer() *nox_playerInfo {
	return *(**nox_playerInfo)(unsafe.Pointer(&bookState.player_word))
}

func game2BookClass() C.int { return C.int(game2PlayerClass(bookSelectedPlayer())) }
func game2BookGameFlag(flag C.int) bool {
	return bool(C.nox_common_gameFlags_check_40A5C0(C.uint(flag)))
}
func game2BookSpellFlag(id, flag C.int) bool { return bool(C.nox_xxx_spellHasFlags_424A50(id, flag)) }
func game2BookSound(id C.int)                { nox_xxx_clientPlaySoundSpecial_452D80(id, 100) }
func game2BookHide(w *C.nox_window, hidden C.int) C.int {
	return C.int(nox_window_set_hidden(w, int32(hidden)))
}
func game2BookPtr32(p unsafe.Pointer, i int) *uint32 { return (*uint32)(unsafe.Add(p, i*4)) }

var bookAnimationCallbackIDs = [2]unsafe.Pointer{
	C.nox_xxx_bookClickSpell_45B1F0,
	C.nox_xxx_bookClickCreature_45B200,
}

func game2BookAnimChoose(ref *C.nox_things_imageRef_t, guide bool) {
	setBookPageAnimation((*ImageRef)(unsafe.Pointer(ref)), guide)
}

func callForeignImageAnimationEnd(callback unsafe.Pointer, ref *ImageRef) {
	ccall.CallVoidPtr(callback, ref.C())
}

//export nox_book_anim_data
func nox_book_anim_data(ref *C.nox_things_imageRef_t) *C.nox_image_ref_anim_t {
	if ref == nil {
		return nil
	}
	return (*C.nox_image_ref_anim_t)(ref.field_24)
}

//export nox_book_anim_set_end
func nox_book_anim_set_end(ref *C.nox_things_imageRef_t, fn unsafe.Pointer) {
	if anim := nox_book_anim_data(ref); anim != nil {
		anim.on_end = fn
	}
}

//export nox_book_anim_start
func nox_book_anim_start(ref *C.nox_things_imageRef_t) {
	if anim := nox_book_anim_data(ref); anim != nil {
		anim.field_3 = C.uint32_t(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	}
}

//export nox_client_localPlayerHasFlags30
func nox_client_localPlayerHasFlags30(flags C.uint32_t) C.int {
	dr := (*C.nox_drawable)(*memmap.PtrPtr(0x852978, 8))
	if dr != nil && dr.flags30&flags == flags {
		return 1
	}
	return 0
}

//export nox_xxx_guiSpellSortFn_45ABC0
func nox_xxx_guiSpellSortFn_45ABC0(a, b *C.nox_cgo_const_void) C.int {
	id2 := *(*uint32)(unsafe.Pointer(b)) // The original reads argument 2 before argument 1.
	id1 := *(*uint32)(unsafe.Pointer(a))
	return C.int(compareBookEntries(id1, id2))
}

//export nox_xxx_bookSetColor_45AC40
func nox_xxx_bookSetColor_45AC40() C.int {
	return C.int(initBookPalette45AC40())
}

//export nox_client_toggleSpellbook_45AC70
func nox_client_toggleSpellbook_45AC70() { Nox_client_toggleSpellbook_45AC70() }

//export nox_xxx_bookHideMB_45ACA0
func nox_xxx_bookHideMB_45ACA0(animate C.int) C.int {
	return C.int(Nox_xxx_bookHideMB_45ACA0(int(animate)))
}

//export nox_xxx_guiSpellSortList_45ADF0
func nox_xxx_guiSpellSortList_45ADF0(class C.int) C.int { return C.int(sortBookEntries(int32(class))) }

//export nox_xxx_book_45B010
func nox_xxx_book_45B010(force C.int) { openBook(int32(force)) }

//export nox_xxx_bookClickSpell_45B1F0
func nox_xxx_bookClickSpell_45B1F0() C.int {
	return C.int(setBookPageMode(0))
}

//export nox_xxx_bookClickCreature_45B200
func nox_xxx_bookClickCreature_45B200() C.int {
	return C.int(setBookPageMode(1))
}

//export sub_45CFC0
func sub_45CFC0() C.int {
	return C.int((^uint8(nox_xxx_wndGetFlags_46ADA0(bookUI.list_window)) >> 4) & 1)
}

//export sub_45D9B0
func sub_45D9B0() C.int { return C.int(bookState.reward_active) }

//export nox_xxx_guiSpellTargetClickSet_45D9D0
func nox_xxx_guiSpellTargetClickSet_45D9D0(id C.int) C.int {
	if *game2BookU(1047916) != 0 {
		return 0
	}
	*game2BookU(1047916) = uint32(id)
	*memmap.PtrUint8(0x5D4594, 1047920) = 0
	C.nox_xxx_setKeybTimeout_4160D0(5)
	*game2BookU(1047928) = 0
	*game2BookU(1047924) = 0
	return 1
}

//export nox_xxx_guiSpell_45DA10
func nox_xxx_guiSpell_45DA10(id C.int) C.int {
	if *game2BookU(1047916) != 0 {
		return 0
	}
	*game2BookU(1047916) = uint32(id)
	*memmap.PtrUint8(0x5D4594, 1047920) = 0
	C.nox_xxx_setKeybTimeout_4160D0(5)
	*game2BookU(1047924) = 1
	return 1
}

//export nox_client_invokeSpellSlot_45DA50
func nox_client_invokeSpellSlot_45DA50(index C.int) {
	player := g2qPlayer()
	if player == nil || C.nox_xxx_playerAnimCheck_4372B0() != 0 {
		return
	}
	slot := nox_quickbar_selected_slot(worldOwnerStorage.quickbar_data, index)
	if slot == nil {
		return
	}
	if game2PlayerClass(player) != 0 {
		nox_xxx_clientSendSpell_45DB20((*C.char)(unsafe.Pointer(slot)), 1, C.char(*(*byte)(unsafe.Add(unsafe.Pointer(slot), 4))&1))
	} else {
		nox_xxx_clientSendAbil_45DAF0(C.int(*(*uint32)(unsafe.Pointer(slot))))
	}
	nox_xxx_clientStoreLastButton_45DAD0(index)
}

//export nox_xxx_clientStoreLastButton_45DAD0
func nox_xxx_clientStoreLastButton_45DAD0(index C.int) {
	storeLastQuickbarButton(int32(index))
}

//export nox_xxx_clientSendAbil_45DAF0
func nox_xxx_clientSendAbil_45DAF0(id C.int) C.int {
	return C.int(sendQuickbarAbility(int32(id)))
}

//export nox_xxx_clientSendSpell_45DB20
func nox_xxx_clientSendSpell_45DB20(ids *C.char, count C.int, flag C.char) C.int {
	return C.int(sendQuickbarSpells(unsafe.Pointer(ids), int32(count), byte(flag)))
}

//export sub_45DB90
func sub_45DB90() C.int {
	Sub_45DB90()
	return 0
}

//export nox_xxx_guiSpellTargetClickCheckSend_45DBB0
func nox_xxx_guiSpellTargetClickCheckSend_45DBB0() {
	Nox_xxx_guiSpellTargetClickCheckSend_45DBB0()
}

//export nox_quickbar_selected_row
func nox_quickbar_selected_row(base unsafe.Pointer) *C.uchar {
	return (*C.uchar)(quickbarSelectedRow(base))
}

//export nox_quickbar_trap_selected_row
func nox_quickbar_trap_selected_row() *C.uchar {
	return (*C.uchar)(quickbarTrapSelectedRow())
}

//export nox_quickbar_selected_slot
func nox_quickbar_selected_slot(base unsafe.Pointer, slot C.int) *C.uchar {
	if slot < 0 || slot >= 5 {
		return nil
	}
	row := nox_quickbar_selected_row(base)
	if row == nil {
		return nil
	}
	return (*C.uchar)(unsafe.Add(unsafe.Pointer(row), 8*int(slot)))
}
