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
	"strconv"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	disconnectDialog    *nox_window
	disconnectIndicator *nox_window
)

//export nox_game_showSelClass_4A4840
func nox_game_showSelClass_4A4840() C.int { return C.int(showCharacterClass()) }

//export sub_4A4970
func sub_4A4970() C.int { return C.int(classSelectionStartOut()) }

//export sub_4A49A0
func sub_4A49A0() C.int { return C.int(classSelectionDoneOut()) }

//export sub_4A49D0
func sub_4A49D0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(classSelectionDraw(asWindow(win), asWindowData(draw)))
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
func sub_4A7270(win *C.nox_window, event C.int, a3, a4 C.uintptr_t) C.int {
	return C.int(colorSelectionPaletteEvent(asWindow(win), int(event), uintptr(a3), uintptr(a4)))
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
func sub_4A7330(win *C.nox_window, event C.int, a3, a4 C.uintptr_t) C.uintptr_t {
	return C.uintptr_t(colorSelectionHandleEvent(int(event), uintptr(a3), uintptr(a4)))
}

//export nox_xxx_compassGenStrings_4A9C80
func nox_xxx_compassGenStrings_4A9C80() C.int {
	*memmap.PtrUint32(0x5D4594, 1309664) = 0
	for i := 1; i <= 4; i++ {
		h := Nox_xxx_gLoadImg("Compass" + strconv.Itoa(i)).C()
		*memmap.PtrUint32(0x5D4594, 1309644+uintptr(4*(i-1))) = uint32(uintptr(h))
	}
	for i := 1; i <= 32; i++ {
		h := Nox_xxx_gLoadImg("CompassMainArrow" + strconv.Itoa(i)).C()
		*memmap.PtrUint32(0x5D4594, 1309516+uintptr(4*(i-1))) = uint32(uintptr(h))
	}
	return 1
}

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
		event = gui.WindowFocus(a != 0)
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
func sub_4AAA70() C.uintptr_t {
	if optionsRoot == nil {
		return 0
	}
	C.nox_video_setMenuOptions(optionsRoot)
	id := C.int(331)
	if C.nox_video_getFullScreen() != 0 {
		id = 332
	}
	if w := nox_xxx_wndGetChildByID_46B0C0(optionsRoot, int32(id)); w != nil {
		nox_window_call_field_94_fnc(w, 16392, 1, 0, internCStr("game3_options"), 0)
	}
	cut := C.nox_video_getCutSize_4766D0()
	*memmap.PtrUint32(0x587000, 172884) = uint32(cut)
	switch {
	case cut <= 69:
		id = 311
	case cut <= 79:
		id = 312
	case cut <= 89:
		id = 313
	default:
		id = 314
	}
	if w := nox_xxx_wndGetChildByID_46B0C0(optionsRoot, int32(id)); w != nil {
		return C.uintptr_t(nox_window_call_field_94_fnc(w, 16392, 1, 0, internCStr("game3_options"), 0))
	}
	return 0
}
func game3OptionsToggle(w *C.nox_window) {
	if w != nil {
		nox_window_call_field_93(w, 21, 28, 2)
	}
}

//export sub_4AABE0
func sub_4AABE0(win *C.nox_window, event C.int, sender *C.nox_window, arg C.uintptr_t) C.int {
	switch event {
	case 16389:
		nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		return 1
	case 16391:
		id := C.int(nox_xxx_wndGetID_46B0A0(sender))
		if id >= 380 {
			return C.nox_gui_menu_proc_ext(id)
		}
		if id > 341 {
			if id > 363 {
				if id == 2099 {
					sub_4AAA70()
				}
			} else if id == 363 {
				if C.sub_43DC30() == 1 {
					C.sub_43DC00()
				} else {
					C.sub_43DC10()
					value := *(*uint32)(unsafe.Add(clientAudioStorage.music_timer, 4))
					C.sub_486320(clientAudioStorage.music_timer, C.int(value>>16))
				}
			} else {
				switch id - 361 {
				case 0:
					if C.sub_453070() == 1 {
						C.sub_453050()
					} else {
						C.nox_xxx____setargv_9_453060()
					}
				case 1:
					if C.sub_44D990() == 1 {
						C.sub_44D960()
					} else {
						C.sub_44D970()
					}
				}
			}
		} else if id == 341 {
			C.sub_4AA9C0()
			a := optionsAnimation
			a.FncDoneOutPtr = C.sub_4AB0C0
			a.Func13Ptr = C.sub_4CB880
		} else {
			switch id {
			case 311:
				C.nox_video_setCutSize_4766A0(65)
			case 312:
				C.nox_video_setCutSize_4766A0(75)
			case 313:
				C.nox_video_setCutSize_4766A0(85)
			case 314:
				C.nox_video_setCutSize_4766A0(100)
			case 332:
				legacyWords.nox_xxx_normalWndBits_587000_172880 = 16
				C.nox_video_setFullScreen(1)
			case 333:
				C.nox_video_setFullScreen(1)
			case 331:
				legacyWords.nox_xxx_normalWndBits_587000_172880 = 8
				C.nox_video_setFullScreen(0)
			case 334:
				C.nox_video_setFullScreen(0)
			}
		}
		nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
		return 1
	case 16393:
		id := C.int(nox_xxx_wndGetID_46B0A0(sender))
		active := C.nox_client_getWin1064916_46C720()
		switch id {
		case 351:
			C.sub_486320(clientAudioStorage.effects_timer, C.int(arg))
			if active != nil && active.parent == sender {
				return 0
			}
			if arg != 0 {
				if C.sub_453070() != 0 {
					nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
					return 0
				}
				game3OptionsToggle(optionsAudioChecks[0])
				nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
				return 0
			}
			if C.sub_453070() != 1 {
				return 0
			}
			game3OptionsToggle(optionsAudioChecks[0])
			return 0
		case 352:
			C.sub_486320(audioPointers.dialogTimer, C.int(arg))
			if arg != 0 {
				if C.sub_44D990() != 0 {
					optionsDialogCycleNative4AA650()
					return 0
				}
				game3OptionsToggle(optionsAudioChecks[1])
				optionsDialogCycleNative4AA650()
				return 0
			}
			if C.sub_44D990() != 1 {
				return 0
			}
			game3OptionsToggle(optionsAudioChecks[1])
			return 0
		case 353:
			C.sub_486320(clientAudioStorage.music_timer, C.int(arg))
			if arg != 0 {
				if C.sub_43DC30() != 0 {
					return 0
				}
				game3OptionsToggle(optionsAudioChecks[2])
			} else {
				if C.sub_43DC30() != 1 {
					return 0
				}
				game3OptionsToggle(optionsAudioChecks[2])
			}
			return 0
		case 316:
			C.nox_video_setGammaSlider(C.int(arg))
			return 0
		case 318:
			C.nox_input_setSensitivity(C.powf(10, C.float(C.int(arg))/50-1))
			return 0
		}
		return 0
	case 16396:
		id := C.int(nox_xxx_wndGetID_46B0A0(sender)) - 351
		if id != 0 {
			if id != 1 {
				return 0
			}
			C.sub_486320(audioPointers.dialogTimer, C.int(arg))
			if arg != 0 {
				if C.sub_44D990() == 0 {
					game3OptionsToggle(optionsAudioChecks[1])
				}
				optionsDialogCycleNative4AA650()
				return 0
			}
			if C.sub_44D990() != 1 {
				return 0
			}
			game3OptionsToggle(optionsAudioChecks[1])
			return 0
		}
		C.sub_486320(clientAudioStorage.effects_timer, C.int(arg))
		if arg != 0 {
			if C.sub_453070() != 0 {
				nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
				return 0
			}
			game3OptionsToggle(optionsAudioChecks[0])
			nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
			return 0
		}
		if C.sub_453070() != 1 {
			return 0
		}
		game3OptionsToggle(optionsAudioChecks[0])
		return 0
	}
	return 0
}

//export sub_4AB0C0
func sub_4AB0C0() C.int {
	done := optionsAnimation.Func13Ptr
	optionsAnimation.Free()
	nox_xxx_windowDestroyMB_46C4E0(optionsRoot)
	optionsAnimation = nil
	optionsRoot = nil
	clear(optionsAudioChecks[:])
	gui.CallAnimationProc(done)
	return 1
}

//export sub_4AB260
func sub_4AB260() C.int {
	mem_setPtrValue(0x5D4594, 1309752, unsafe.Pointer(loadImageHandle("DisconnectIcon")))
	disconnectIndicator = nox_window_new(nil, 136, clientDisplayStorage.width-50, clientDisplayStorage.height/2+3, 50, 50, nil)
	nox_xxx_wndSetIcon_46AE60(disconnectIndicator, (*C.nox_video_bag_image_t)(mem_getPtrValue(0x5D4594, 1309752)))
	nox_window_set_all_funcs(disconnectIndicator, nil, C.sub_4AB420, nil)
	disconnectDialog = loadWindowFromFile("discon.wnd", C.sub_4AB390)
	nox_xxx_wndSetWindowProc_46B300(disconnectDialog, C.sub_4AB340)
	sub_46B120(disconnectDialog, nil)
	nox_window_setPos_46A9B0(disconnectDialog, int32(int64(clientDisplayStorage.width)/2-int64(disconnectDialog.end_x)/2), int32(int64(clientDisplayStorage.height)/2-int64(disconnectDialog.end_y)/2))
	return 1
}

//export sub_4AB340
func sub_4AB340(win *C.nox_window, event, a3, a4 C.int) C.int {
	if event != 21 {
		return 0
	}
	if a3 == 1 {
		return 1
	}
	if a3 == 57 {
		p := C.nox_client_getMousePos_4309F0()
		nox_window_call_field_93(win, 5, uintptr(uint32(p.x)|uint32(p.y)<<16), 0)
	}
	return 0
}

//export sub_4AB390
func sub_4AB390(win *C.nox_window, event C.int, sender *C.nox_window, arg C.int) C.int {
	if event == 23 {
		return 1
	}
	if event != 16391 {
		return 0
	}
	id := C.int(nox_xxx_wndGetID_46B0A0(sender)) - 576
	if id == 0 {
		C.sub_43CF40()
		return 0
	}
	if id != 1 {
		return 0
	}
	C.sub_446380()
	if serverNetworkMode != 0 && C.sub_41E2F0() == 9 {
		sub_41F4B0()
		sub_41EC30()
		Sub_446490(0)
		C.nox_xxx____setargv_4_44B000()
		sub_4AB4D0(0)
	} else {
		sub_43B750()
		sub_4AB4D0(0)
	}
	return 0
}

//export sub_4AB420
func sub_4AB420(win *C.nox_window, draw unsafe.Pointer) C.int {
	var x, y C.uint
	nox_client_wndGetPosition_46AA60(win, &x, &y)
	nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(win.draw_data.bg_image), int32(int64(x)+int64(win.draw_data.img_px)), int32(int64(y)+int64(win.draw_data.img_py)))
	return 1
}

//export sub_4AB470
func sub_4AB470() C.int {
	nox_xxx_windowDestroyMB_46C4E0(disconnectDialog)
	nox_xxx_windowDestroyMB_46C4E0(disconnectIndicator)
	disconnectIndicator = nil
	disconnectDialog = nil
	return 0
}

//export sub_4AB4A0
func sub_4AB4A0(show C.int) C.int {
	if show != 0 {
		return C.int(nox_window_set_hidden(disconnectIndicator, 0))
	}
	return C.int(nox_window_set_hidden(disconnectIndicator, 1))
}

//export sub_4AB4D0
func sub_4AB4D0(show C.int) C.int {
	if show != 0 {
		nox_video_stopAllFades_44E040()
		nox_window_set_hidden(disconnectDialog, 0)
		nox_xxx_wndShowModalMB_46A8C0(disconnectDialog)
		sub_46C690(disconnectDialog)
		nox_xxx_windowFocus_46B500(disconnectDialog)
		return nox_xxx_wnd_46ABB0(disconnectDialog, 1)
	}
	nox_window_set_hidden(disconnectDialog, 1)
	nox_xxx_wnd_46C6E0(disconnectDialog)
	nox_xxx_windowFocus_46B500(nil)
	return nox_xxx_wnd_46ABB0(disconnectDialog, 0)
}
