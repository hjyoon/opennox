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
func nox_xxx_dialogMsgBoxCreate_449A10(owner *nox_window, title, text *wchar2_t, flags int32, onConfirm, onCancel unsafe.Pointer) unsafe.Pointer {
	var confirm, cancel func()
	if onConfirm != nil {
		confirm = func() {
			ccall.CallVoidVoid(onConfirm)
		}
	}
	if onCancel != nil {
		cancel = func() {
			ccall.CallVoidVoid(onCancel)
		}
	}
	var caption, body *string
	if title != nil {
		value := GoWString(title)
		caption = &value
	}
	if text != nil {
		value := GoWString(text)
		body = &value
	}
	OpenModalDialogWithText_449A10(asWindow(owner), caption, body, gui.DialogFlags(flags), confirm, cancel)
	return nil
}

//export sub_449E00
func sub_449E00(title *wchar2_t) int32 { return int32(SetModalDialogTitle_449E00(GoWString(title))) }

//export sub_449E30
func sub_449E30(text *wchar2_t) int32 { return int32(SetModalDialogText_449E30(GoWString(text))) }

//export sub_449E60
func sub_449E60(entrySelector C.char) C.uintptr_t {
	return C.uintptr_t(ModalDialogEntryTextPointer_449E60(int8(entrySelector)))
}

//export sub_449EA0
func sub_449EA0(flags int32) { SetModalDialogFlags_449EA0(gui.DialogFlags(flags)) }

//export sub_44A4E0
func sub_44A4E0() int32 { return int32(CancelModalDialog_44A4E0()) }

//export sub_44A4B0
func sub_44A4B0() { RestoreModalDialog_44A4B0() }

//export sub_44A360
func sub_44A360(useLargeFont int32) { SetModalDialogFont_44A360(int(useLargeFont)) }
