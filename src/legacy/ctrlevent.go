package legacy

/*
#include "GAME1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__gui__guicon.h"
#include "client__gui__guisave.h"
#include "client__gui__guispell.h"
#include "client__gui__servopts__guiserv.h"


int nox_ctrlevent_add_ticks_42E630();

*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_playerResetControlBuffer_51AC30
func nox_xxx_playerResetControlBuffer_51AC30(pi_cgo int32) {
	pi := int(pi_cgo)
	GetServer().S().Players.Control.Player(pi).Reset()
}

//export sub_42E8E0
func sub_42E8E0(key_cgo, a2_cgo int32) *wchar2_t {
	key := int(key_cgo)
	a2 := int(a2_cgo)
	s := GetClient().GetCtrlEvent().Sub_42E8E0_go(keybind.Event(key), a2)
	return internWStr(s)
}

//export sub_42CD90
func sub_42CD90() {
	GetClient().GetCtrlEvent().Reset()
}

//export nox_client_parseConfigHotkeysLine_42CF50
func nox_client_parseConfigHotkeysLine_42CF50(a1 *C.char) int32 {
	return int32(Nox_client_parseConfigHotkeysLine_42CF50(GoString(a1)))
}

func Nox_client_orderCreature(a1, a2 int) {
	var creature *C.nox_gui_summon_record
	if a1 != 0 {
		creature = (*C.nox_gui_summon_record)(unsafe.Pointer(uintptr(a1)))
	}
	nox_client_orderCreature(creature, C.int(a2))
}

func Nox_gui_shopState() (active bool, mode, itemCount uint32) {
	var cmode, ccount C.uint32_t
	active = nox_gui_shop_state(&cmode, &ccount) != 0
	return active, uint32(cmode), uint32(ccount)
}

func Nox_client_toggleSpellbook_45AC70() {
	C.nox_client_toggleSpellbook_45AC70()
}

func Nox_client_toggleInventory_467C60() {
	nox_client_toggleInventory_467C60()
}

func Nox_client_invAlterWeapon_4672C0() {
	nox_client_invAlterWeapon_4672C0()
}

func Nox_client_quickHealthPotion_472220() {
	C.nox_client_quickHealthPotion_472220()
}

func Nox_client_quickManaPotion_472240() {
	C.nox_client_quickManaPotion_472240()
}

func Nox_client_quickCurePoisonPotion_472260() {
	C.nox_client_quickCurePoisonPotion_472260()
}

func Nox_xxx_guiServerOptsLoad_457500() {
	C.nox_xxx_guiServerOptsLoad_457500()
}

//export nox_xxx_guiCursor_477600
func nox_xxx_guiCursor_477600() C.int {
	return C.int(*memmap.PtrUint32(0x5D4594, 1096672))
}
