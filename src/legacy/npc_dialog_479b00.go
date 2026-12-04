package legacy

/*
#include "GAME2_2.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

//export nox_xxx_guiDialog_479B00
func nox_xxx_guiDialog_479B00(windowArg int32, event int32, buttonp *int32, reservedArg int32) int32 {
	if event != 0x4007 {
		return 0
	}
	return int32(gui.NPCDialogProc479B00(int(event), (*gui.Window)(unsafe.Pointer(buttonp)), npcDialogRuntime479B00()))
}

// NPCDialogProc479B00 is the callback installed by the stock Dialog.wnd
// constructor. It is also used by native CGo/window regression tests.
func NPCDialogProc479B00() unsafe.Pointer { return C.nox_xxx_guiDialog_479B00 }

func npcDialogPauseSlot479B00() *uint32 { return &clientBookStateStorage.rewardActive }

func npcDialogWindowSlot479B00() **gui.Window {
	return &npcDialogWindow_6E6A58
}
