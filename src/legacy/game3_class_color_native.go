package legacy

/*
#include <math.h>
#include <sys/stat.h>

#include "compat.h"

#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__draw__animdraw.h"
#include "client__drawable__drawable.h"
#include "client__video__draw_common.h"
#include "common__system__team.h"

#include "client__gui__guicon.h"
#include "client__gui__guiquit.h"
#include "client__gui__window.h"
#include "client__shell__mainmenu.h"
#include "client__shell__noxworld.h"
#include "client__shell__optsback.h"
#include "client__shell__selchar.h"
#include "client__shell__selclass.h"
#include "client__shell__selcolor.h"

#include "client__draw__drawrays.h"
#include "client__draw__fx.h"
#include "client__draw__lvupdraw.h"

#include "common/fs/nox_fs.h"
#include "common__binfile.h"
#include "common__crypt.h"
#include "input.h"
#include "input_common.h"
#include "operators.h"



extern int nox_game_showOptions_native(void);
void nox_video_setMenuOptions(nox_window*);
int nox_gui_menu_proc_ext(int);
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_game_showSelClass_4A4840
func nox_game_showSelClass_4A4840() C.int { return C.int(showCharacterClass_4A4840()) }

//export sub_4A4970
func sub_4A4970() C.int { return C.int(startClassSelectionSlideOut_4A4970()) }

//export sub_4A49A0
func sub_4A49A0() C.int { return C.int(finishClassSelectionSlideOut_4A49A0()) }

//export sub_4A49D0
func sub_4A49D0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawClassSelectionChoice_4A49D0(asWindow(win), asWindowData(draw)))
}

//export sub_4A5E90
func sub_4A5E90() C.int { return C.int(initColorSelection()) }

//export sub_4A61E0
func sub_4A61E0(win *C.nox_window, group C.int, rgb *C.uchar) C.uintptr_t {
	return C.uintptr_t(matchColorSelection(asWindow(win), int32(group), (*[3]byte)(unsafe.Pointer(rgb))))
}

//export sub_4A6890
func sub_4A6890() C.int { return C.int(colorSelectionStartOut()) }

//export sub_4A6C90
func sub_4A6C90() C.int { return C.int(colorSelectionDoneOut()) }

//export sub_4A6D20
func sub_4A6D20(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawColorSelectionSwatch(asWindow(win), asWindowData(draw)))
}

//export sub_4A6DC0
func sub_4A6DC0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawColorSelectionModel(asWindow(win), asWindowData(draw)))
}

//export sub_4A7270
func sub_4A7270(win *C.nox_window, event C.int, packedMousePos, _ C.uintptr_t) C.int {
	return C.int(handleColorPalettePress_4A7270(asWindow(win), int(event), uintptr(packedMousePos), 0))
}

//export sub_4A72D0
func sub_4A72D0(index C.ushort) *C.nox_window {
	return (*C.nox_window)(closeColorSelectionPalette(uint16(index)).C())
}

//export sub_4A7530
func sub_4A7530(group C.ushort) *C.nox_window {
	return (*C.nox_window)(fillColorSelectionPalette(uint16(group)).C())
}

//export sub_4A7580
func sub_4A7580(x, y C.int) C.int {
	return C.int(showColorSelectionPalette(int32(x), int32(y)))
}

//export sub_4A7330
func sub_4A7330(_ *C.nox_window, event C.int, senderWord, packedMousePos C.uintptr_t) C.uintptr_t {
	return C.uintptr_t(handleColorSelectionEvent_4A7330(int(event), uintptr(senderWord), uintptr(packedMousePos)))
}

//export nox_xxx_compassGenStrings_4A9C80
func nox_xxx_compassGenStrings_4A9C80() C.int { return C.int(LoadMapgenCompassImages_4A9C80()) }

//export nox_xxx_wndRadioButtonProc_4A84E0
func nox_xxx_wndRadioButtonProc_4A84E0(w *C.nox_window, e C.int, a, b C.uintptr_t) C.int {
	var event gui.WindowEvent
	switch e {
	case 5, 6, 7, 8:
		event = gui.AsWindowEvent(int(e), uintptr(a), 0)
	case 17, 18:
		event = &gui.RawEvent{Event: int(e), Arg1: uintptr(a)}
	case 21:
		event = gui.WindowKeyPress{Key: keybind.Key(a), Pressed: b == 2}
	default:
		return 0
	}
	return C.int(gui.EventRespInt(gui.RadioButtonProcNative(asWindow(w), event)))
}

//export nox_xxx_wndRadioButtonProcPre_4A93C0
func nox_xxx_wndRadioButtonProcPre_4A93C0(w *C.nox_window, e C.int, a, b C.uintptr_t) C.int {
	var event gui.WindowEvent
	switch e {
	case 23:
		event = gui.AsWindowEvent(gui.EventWindowFocus, uintptr(a), uintptr(b))
	case 16385:
		// Preserve raw UTF-16 and the original63-word read bound.
		src := (*uint16)(alloc.PointerFromNativeWord(uintptr(a)))
		ended := false
		for i := 0; i < 63; i++ {
			var value uint16
			if !ended {
				value = *(*uint16)(unsafe.Add(unsafe.Pointer(src), 2*i))
				ended = value == 0
			}
			w.draw_data.text[i] = C.wchar2_t(value)
		}
		w.draw_data.text[63] = 0
		return 0
	case 16392:
		event = &gui.RawEvent{Event: int(e), Arg1: uintptr(a)}
	default:
		return 0
	}
	return C.int(gui.EventRespInt(gui.RadioButtonProcPre(asWindow(w), event)))
}

//export nox_xxx_wndRadioButtonSetAllFn_4A87E0
func nox_xxx_wndRadioButtonSetAllFn_4A87E0(w *C.nox_window) C.int {
	if w == nil {
		return -2
	}
	if uint32(w.flags)&0x80 != 0 {
		return nox_window_set_all_funcs(w, C.nox_xxx_wndRadioButtonProc_4A84E0, C.nox_xxx_wndRadioButtonDraw_4A8A20, nil)
	}
	return nox_window_set_all_funcs(w, C.nox_xxx_wndRadioButtonProc_4A84E0, C.nox_xxx_wndRadioButtonDrawNoImg_4A8820, nil)
}

//export nox_xxx_wndRadioButtonDrawNoImg_4A8820
func nox_xxx_wndRadioButtonDrawNoImg_4A8820(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(gui.RadioButtonDrawNoImageNative(asWindow(w), asWindowData(d)))
}

//export nox_xxx_wndRadioButtonDraw_4A8A20
func nox_xxx_wndRadioButtonDraw_4A8A20(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(gui.RadioButtonDrawImageNative(asWindow(w), asWindowData(d)))
}

//export nox_game_showOptions_4AA6B0
func nox_game_showOptions_4AA6B0() C.int { return C.nox_game_showOptions_native() }

//export sub_4AAA70
func sub_4AAA70() C.uintptr_t { return C.uintptr_t(refreshShellOptionsVideo_4AAA70()) }

//export sub_4AABE0
func sub_4AABE0(win *C.nox_window, event C.int, sender *C.nox_window, arg C.uintptr_t) C.int {
	return C.int(handleShellMenuOptions(int(event), asWindow(sender), uintptr(arg)))
}

//export sub_4AB0C0
func sub_4AB0C0() C.int { return C.int(shellOptionsKeyboardOut()) }

func init() {
	disconnectDialogKeysC_4AB340 = C.sub_4AB340
	disconnectDialogMessagesC_4AB390 = C.sub_4AB390
	disconnectIndicatorDrawC_4AB420 = C.sub_4AB420
}

//export sub_4AB260
func sub_4AB260() C.int { return C.int(CreateDisconnectWindows_4AB260()) }

//export sub_4AB340
func sub_4AB340(dialog *C.nox_window, eventCode, keyCode, _ C.int) C.int {
	return C.int(handleDisconnectDialogKey_4AB340(asWindow(dialog), int32(eventCode), int32(keyCode)))
}

// GAME.EXE 004AB390 dispatches the disconnect dialog by event and sender ID.
//
//export sub_4AB390
func sub_4AB390(dialog *C.nox_window, eventCode C.int, sender *C.nox_window, eventWord C.int) C.int {
	return C.int(handleDisconnectDialog_4AB390(int32(eventCode), asWindow(sender)))
}

//export sub_4AB420
func sub_4AB420(win *C.nox_window, _ unsafe.Pointer) C.int {
	return C.int(drawDisconnectIndicator_4AB420(asWindow(win), nil))
}

//export sub_4AB470
func sub_4AB470() C.int { DestroyDisconnectWindows_4AB470(); return 0 }

//export sub_4AB4A0
func sub_4AB4A0(show C.int) C.int { return C.int(setDisconnectIndicatorVisible_4AB4A0(show != 0)) }

//export sub_4AB4D0
func sub_4AB4D0(show C.int) C.int { return C.int(setDisconnectDialogVisible_4AB4D0(show != 0)) }
