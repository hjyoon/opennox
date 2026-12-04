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
	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_playerResetControlBuffer_51AC30
func nox_xxx_playerResetControlBuffer_51AC30(playerIndex int32) {
	GetServer().S().Players.Control.Player(int(playerIndex)).Reset()
}

//export sub_42E8E0
func sub_42E8E0(eventID, bindingIndex32 int32) *wchar2_t {
	event := int(eventID)
	bindingIndex := int(bindingIndex32)
	title := GetClient().GetCtrlEvent().BindingTitle_42E8E0(keybind.Event(event), bindingIndex)
	return internWStr(title)
}

//export sub_42CD90
func sub_42CD90() {
	GetClient().GetCtrlEvent().Reset()
}

//export nox_client_parseConfigHotkeysLine_42CF50
func nox_client_parseConfigHotkeysLine_42CF50(configText *C.char) int32 {
	return int32(Nox_client_parseConfigHotkeysLine_42CF50(GoString(configText)))
}

//export nox_xxx_guiCursor_477600
func nox_xxx_guiCursor_477600() C.int {
	return C.int(*memmap.PtrUint32(0x5D4594, InGameHUDHiddenOffset_6E0174))
}
