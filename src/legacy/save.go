package legacy

/*
#include "compat.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_2.h"
void nox_xxx_unitsNewAddToList_4DAC00();
int sub_41C280(void* a1);
int nox_xxx_parseFileInfoData_41C3B0(int a1);
int sub_41C780(int a1);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

//export nox_setSaveFileName_4DB130
func nox_setSaveFileName_4DB130(s *C.char) {
	SetCoopSaveSlotName_4DB130(GoString(s))
}

//export nox_savegame_rm_4DBE10
func nox_savegame_rm_4DBE10(cname *C.char, rmDir_cgo int32) {
	rmDir := int(rmDir_cgo)
	if cname == nil {
		return
	}
	saveName := GoString(cname)
	Nox_savegame_rm(saveName, rmDir != 0)
}

//export nox_client_countPlayerFiles04_4DC7D0
func nox_client_countPlayerFiles04_4DC7D0() int32 {
	return int32(Nox_client_countPlayerFiles04_4DC7D0())
}

//export nox_client_countSaveFiles_4DC550
func nox_client_countSaveFiles_4DC550() C.int { return C.int(Nox_client_countSaveFiles_4DC550()) }

//export nox_client_countPlayerFiles02_4DC630
func nox_client_countPlayerFiles02_4DC630() C.int {
	return C.int(Nox_client_countPlayerFiles02_4DC630())
}

//export nox_xxx_gameGet_4DB1B0
func nox_xxx_gameGet_4DB1B0() int32 { return int32(bool2int(CoopSaveRequested_4DB1B0())) }

//export sub_4DCC90
func sub_4DCC90() int32 { return int32(CoopSaveBusy_4DCC90()) }

//export sub_4DB1C0
func sub_4DB1C0() unsafe.Pointer { return CoopSaveExit_4DB1C0() }

//export sub_4DCBF0
func sub_4DCBF0(pending int32) { SetCoopExitMigrationPending_4DCBF0(int(pending)) }

//export nox_xxx_serverIsClosing_446180
func nox_xxx_serverIsClosing_446180() int32 { return int32(ShutdownRequested_446180()) }

//export sub_4DCC10
func sub_4DCC10(playerUnit *nox_object_t) int32 {
	return int32(CanSaveOrUseCoopExit_4DCC10(asObjectS(playerUnit)))
}

//export nox_xxx_mapLoadOrSaveMB_4DCC70
func nox_xxx_mapLoadOrSaveMB_4DCC70(value C.int) C.int {
	SetCoopLoadPending_4DCC70(int(value))
	return value
}

//export nox_xxx_mapLoadRequired_4DCC80
func nox_xxx_mapLoadRequired_4DCC80() C.int {
	return C.int(CoopLoadPending_4DCC80())
}

//export nox_xxx_game_4DCCB0
func nox_xxx_game_4DCCB0() C.int { return C.int(CanStartCoopSaveLoad_4DCCB0()) }

//export sub_4DCFB0
func sub_4DCFB0(playerUnit *nox_object_t) {
	SaveAndDisconnectQuestPlayer_4DCFB0(asObjectS(playerUnit))
}

//export sub_4DD0B0
func sub_4DD0B0(playerUnit *nox_object_t) {
	FinishQuestPlayerSaveTransfer_4DD0B0(asObjectS(playerUnit))
}

//export sub_41A590
func sub_41A590(unit, info unsafe.Pointer) C.int {
	err := playerAttribReadRuntime41A590(
		cryptfile.Global(),
		asObjectS((*nox_object_t)(unit)),
		(*server.PlayerInfo)(info),
	)
	return C.int(bool2int(err == nil))
}

//export sub_41AA30
func sub_41AA30(unit, _ unsafe.Pointer) C.int {
	err := playerStatusReadRuntime41AA30(
		cryptfile.Global(),
		asObjectS((*nox_object_t)(unit)),
	)
	return C.int(bool2int(err == nil))
}

//export sub_41AC30
func sub_41AC30(unit, _ unsafe.Pointer) C.int {
	err := playerInventoryReadRuntime41AC30(
		cryptfile.Global(),
		asObjectS((*nox_object_t)(unit)),
	)
	return C.int(bool2int(err == nil))
}

//export nox_xxx_guiFieldbook_41B420
func nox_xxx_guiFieldbook_41B420(unit, _ unsafe.Pointer) C.int {
	err := playerFieldbookReadRuntime41B420(
		cryptfile.Global(),
		asObjectS((*nox_object_t)(unit)),
	)
	return C.int(bool2int(err == nil))
}

//export nox_xxx_guiSpellbook_41B660
func nox_xxx_guiSpellbook_41B660(unit, _ unsafe.Pointer) C.int {
	err := playerSpellbookReadRuntime41B660(
		cryptfile.Global(),
		asObjectS((*nox_object_t)(unit)),
	)
	return C.int(bool2int(err == nil))
}

//export nox_xxx_guiEnchantment_41B9C0
func nox_xxx_guiEnchantment_41B9C0(unit, _ unsafe.Pointer) C.int {
	err := playerEnchantmentReadRuntime41B9C0(
		cryptfile.Global(),
		asObjectS((*nox_object_t)(unit)),
	)
	return C.int(bool2int(err == nil))
}

//export sub_41BEC0
func sub_41BEC0(unit, _ unsafe.Pointer) C.int {
	err := playerJournalReadRuntime41BEC0(
		cryptfile.Global(),
		asObjectS((*nox_object_t)(unit)),
	)
	return C.int(bool2int(err == nil))
}

//export sub_41C080
func sub_41C080(unit, _ unsafe.Pointer) C.int {
	err := playerGameReadRuntime41C080(
		cryptfile.Global(),
		asObjectS((*nox_object_t)(unit)),
	)
	return C.int(bool2int(err == nil))
}
