package legacy

/*
#include "defs.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2_2.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

//export sub_44A4A0
func sub_44A4A0() int32 { return int32(HasModalDialog_44A4A0()) }

//export nox_xxx_dialogMsgBoxCreate_449A10
func nox_xxx_dialogMsgBoxCreate_449A10(win *nox_window, title, text *wchar2_t, a4_cgo int32, a5, a6 unsafe.Pointer) unsafe.Pointer {
	a4 := int(a4_cgo)
	var fnc5, fnc6 func()
	if a5 != nil {
		fnc5 = func() {
			ccall.CallVoidVoid(a5)
		}
	}
	if a6 != nil {
		fnc6 = func() {
			ccall.CallVoidVoid(a6)
		}
	}
	OpenModalDialog_449A10(asWindow(win), GoWString(title), GoWString(text), gui.DialogFlags(a4), fnc5, fnc6)
	return nil
}

//export sub_449E00
func sub_449E00(a1 *wchar2_t) int32 { return int32(SetModalDialogTitle_449E00(GoWString(a1))) }

//export sub_449E30
func sub_449E30(a1 *wchar2_t) int32 { return int32(SetModalDialogText_449E30(GoWString(a1))) }

//export sub_449E60
func sub_449E60(a1 C.char) C.uintptr_t {
	return C.uintptr_t(ModalDialogEntryTextPointer_449E60(int8(a1)))
}

//export sub_449EA0
func sub_449EA0(a1_cgo int32) { a1 := int(a1_cgo); SetModalDialogFlags_449EA0(gui.DialogFlags(a1)) }

//export sub_44A4E0
func sub_44A4E0() int32 { return int32(CancelModalDialog_44A4E0()) }

//export sub_44A4B0
func sub_44A4B0() { RestoreModalDialog_44A4B0() }

//export sub_44A360
func sub_44A360(a1_cgo int32) { a1 := int(a1_cgo); SetModalDialogFont_44A360(a1) }
