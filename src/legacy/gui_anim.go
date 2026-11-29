package legacy

/*
#include "defs.h"
#include "GAME1_2.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "client__gui__window.h"
#include "client__shell__selcolor.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var (
	Nox_gui_makeAnimation_43C5B0 func(win *gui.Window, x1, y1, x2, y2, in_dx, in_dy, out_dx, out_dy int) *gui.Anim
)

func init() {
	registerAnimationProc(Get_nox_game_switchStates_43C0A0(), nox_game_switchStates_43C0A0)
	registerAnimationProc(Get_nox_game_showOptions_4AA6B0(), nox_game_showOptions_native)
	registerAnimationProc(Get_nox_game_showMainMenu_4A1C00(), nox_game_showMainMenu_4A1C00)
	registerAnimationProc(GetNoxGameShowConnection4AA270(), nox_game_showConnection_4AA270_native)
	registerAnimationProc(GetConnectionOutStart4AA450(), nox_connection_outStart_4AA450_native)
	registerAnimationProc(GetConnectionOutDone4AA490(), nox_connection_outDone_4AA490_native)
	registerAnimationProc(Get_nox_game_showGameSel_4379F0(), nox_game_showGameSel_native)
	registerAnimationProc(Get_nox_game_showSelChar_4A4DB0(), nox_game_showSelChar_4A4DB0)
	registerAnimationProc(Get_sub_4A50A0(), sub_4A50A0)
	registerAnimationProc(Get_sub_4A50D0(), sub_4A50D0)
	registerAnimationProc(Get_nox_game_showSelClass_4A4840(), nox_game_showSelClass_4A4840)
	registerAnimationProc(Get_winMainMenuAnimOutStartFnc(), winMainMenuAnimOutStartFnc)
	registerAnimationProc(Get_winMainMenuAnimOutDoneFnc(), winMainMenuAnimOutDoneFnc)
	registerAnimationProc(Get_nox_client_drawGeneralCallback_4A2200(), nox_client_drawGeneralCallback_4A2200)
	registerAnimationProc(OptionsStartOut4AA6B0(), sub_4AA9C0)
	registerAnimationProc(OptionsDoneOut4AA6B0(), sub_4AAA10)
	registerAnimationProc(C.nox_game_showSelColor_4A5D00, nox_game_showSelColor_4A5D00)
	registerAnimationProc(C.sub_4A4970, sub_4A4970)
	registerAnimationProc(C.sub_4A49A0, sub_4A49A0)
	registerAnimationProc(C.sub_4A6890, sub_4A6890)
	registerAnimationProc(C.sub_4A6C90, sub_4A6C90)
	registerAnimationProc(C.sub_4AB0C0, sub_4AB0C0)
	registerAnimationProc(C.sub_4CB880, sub_4CB880)
	registerAnimationProc(C.sub_4CBB70, sub_4CBB70)
	registerAnimationProc(C.sub_4CBBB0, sub_4CBBB0)
	registerAnimationProc(C.sub_438330, sub_438330)
	registerAnimationProc(C.sub_438370, sub_438370)
	registerAnimationProc(C.sub_43B490, sub_43B490)
}

func registerAnimationProc[T ~int32](addr unsafe.Pointer, proc func() T) {
	gui.RegisterAnimationProcC(addr, func() int32 { return int32(proc()) })
}

var (
	_ = [1]struct{}{}[unsafe.Sizeof(C.nox_gui_animation{})-unsafe.Sizeof(gui.Anim{})]
	_ = [1]struct{}{}[unsafe.Alignof(C.nox_gui_animation{})-unsafe.Alignof(gui.Anim{})]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_gui_animation{}.field_0)-unsafe.Offsetof(gui.Anim{}.StateID)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_gui_animation{}.field_12)-unsafe.Offsetof(gui.Anim{}.Func12Ptr)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_gui_animation{}.field_13)-unsafe.Offsetof(gui.Anim{}.Func13Ptr)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_gui_animation{}.fnc_done_out)-unsafe.Offsetof(gui.Anim{}.FncDoneOutPtr)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_gui_animation{}.fnc_done_in)-unsafe.Offsetof(gui.Anim{}.FncDoneInPtr)]
)

func asGUIAnim(p *C.nox_gui_animation) *gui.Anim {
	return (*gui.Anim)(unsafe.Pointer(p))
}

//export nox_gui_freeAnimation_43C570
func nox_gui_freeAnimation_43C570(a *C.nox_gui_animation) {
	asGUIAnim(a).Free()
}

//export nox_gui_makeAnimation_43C5B0
func nox_gui_makeAnimation_43C5B0(win *nox_window, x1_cgo, y1_cgo, x2_cgo, y2_cgo, in_dx_cgo, in_dy_cgo, out_dx_cgo, out_dy_cgo int32) *C.nox_gui_animation {
	x1 := int(x1_cgo)
	y1 := int(y1_cgo)
	x2 := int(x2_cgo)
	y2 := int(y2_cgo)
	in_dx := int(in_dx_cgo)
	in_dy := int(in_dy_cgo)
	out_dx := int(out_dx_cgo)
	out_dy := int(out_dy_cgo)
	a := Nox_gui_makeAnimation_43C5B0(asWindow(win), x1, y1, x2, y2, in_dx, in_dy, out_dx, out_dy)
	return (*C.nox_gui_animation)(unsafe.Pointer(a))
}
