package legacy

/*
#include "cgo_const.h"
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "client__gui__servopts__advserv.h"
#include "client__gui__servopts__objlst.h"
#include "client__gui__servopts__spelllst.h"
#include "client__gui__window.h"
*/
import "C"

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

var (
	advancedServerWindow   *nox_window
	advancedServerTab      *nox_window
	advancedServerTabIndex uint32
)

//export nox_xxx_loadAdvancedWnd_4BDC10
func nox_xxx_loadAdvancedWnd_4BDC10(settings *C.int) C.int {
	if advancedServerWindow != nil || settings == nil {
		return 0
	}
	root := nox_new_window_from_file(internCStr("advanced.wnd"), C.nox_xxx_windowAdvancedServProc_4BDDB0)
	advancedServerWindow = root
	if root == nil {
		return 0
	}
	asWindow(root).AddCleanup(func() {
		if advancedServerWindow == root {
			advancedServerWindow, advancedServerTab = nil, nil
		}
	})
	sub_46B120(root, nil)
	sub_46C690(root)
	nox_xxx_wndShowModalMB_46A8C0(root)
	nox_xxx_wndSetWindowProc_46B300(root, C.sub_4BDDA0)
	nox_xxx_windowFocus_46B500(root)
	return sub_4BDC70(settings)
}

func setAdvancedRadio(win *nox_window, selected bool) { setOptionRadio(asWindow(win), selected) }

func applyAdvancedFilters(settings *server.Settings2) {
	sub_453F70((*C.nox_cgo_const_void)(unsafe.Pointer(&settings.Field24)))
	sub_4535E0((*C.int)(unsafe.Pointer(&settings.Field44[0])))
	sub_4535F0(C.int(settings.Field48))
}

//export sub_4BDC70
func sub_4BDC70(settings *C.int) C.int {
	root := advancedServerWindow
	if settings == nil || root == nil {
		return 0
	}
	if noxflags.HasGame(noxflags.GameHost) {
		setAdvancedRadio(g2ServerChild(root, 10167), true)
		advancedServerTabIndex = 0
	} else {
		setAdvancedRadio(g2ServerChild(root, 10164), true)
		if rules := g2ServerChild(root, 10167); rules != nil {
			g2ServerEnabled(rules, false)
		}
		advancedServerTabIndex = 1
	}
	applyAdvancedFilters((*server.Settings2)(unsafe.Pointer(settings)))
	return sub_4BDD10()
}

//export sub_4BDD10
func sub_4BDD10() C.int {
	root := advancedServerWindow
	if root == nil {
		return 0
	}
	var tab *nox_window
	switch advancedServerTabIndex {
	case 0:
		tab = sub_4CEBA0(root, sub_4165B0())
	case 1:
		tab = nox_xxx_guiSpelllistLoad_453850(root)
	case 2:
		tab = nox_xxx_guiObjlistLoad_4530C0(root, 0x1000000)
	case 3:
		tab = nox_xxx_guiObjlistLoad_4530C0(root, 0x2000000)
	default:
		return 0
	}
	advancedServerTab = tab
	if tab == nil {
		return 0
	}
	return C.int(nox_xxx_windowFocus_46B500(tab))
}

//export sub_4BDDA0
func sub_4BDDA0(win *nox_window, event C.int, control *nox_window, eventArg C.uintptr_t) C.int {
	return 1
}

//export nox_xxx_windowAdvancedServProc_4BDDB0
func nox_xxx_windowAdvancedServProc_4BDDB0(win *nox_window, event C.int, control *nox_window, eventArg C.uintptr_t) C.int {
	if event != 16391 || control == nil {
		return 1
	}
	id := int(nox_xxx_wndGetID_46B0A0(control))
	nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	if id == 10148 {
		if settings := (*server.Settings2)(unsafe.Pointer(sub_4165B0())); settings != nil {
			settings.Field24 = *(*server.Settings3)(unsafe.Pointer(sub_453F90()))
			settings.Field44 = *(*[4]byte)(unsafe.Pointer(sub_453600()))
			settings.Field48 = uint32(sub_453610())
		}
		sub_4BDF30()
		return 1
	}
	if id < 10164 || id > 10167 {
		return 1
	}
	if tab := advancedServerTab; tab != nil {
		nox_xxx_windowDestroyMB_46C4E0(tab)
		advancedServerTab = nil
	}
	advancedServerTabIndex = uint32((id - 10163) % 4)
	sub_4BDD10()
	return 1
}

//export sub_4BDF30
func sub_4BDF30() C.int {
	root := advancedServerWindow
	if root == nil {
		return 0
	}
	nox_xxx_wnd_46C6E0(root)
	nox_xxx_windowDestroyMB_46C4E0(root)
	advancedServerWindow = nil
	advancedServerTab = nil
	return C.int(nox_xxx_windowFocus_46B500(nil))
}

//export sub_4BDF70
func sub_4BDF70(settings *C.int) C.int {
	if advancedServerWindow == nil {
		return 0
	}
	return sub_4BDF90(settings)
}

//export sub_4BDF90
func sub_4BDF90(settings *C.int) C.int {
	if settings == nil {
		return 0
	}
	applyAdvancedFilters((*server.Settings2)(unsafe.Pointer(settings)))
	switch advancedServerTabIndex {
	case 1:
		return sub_454120()
	case 2, 3:
		return sub_453750()
	default:
		return 0
	}
}

func init() {
	serverPerformanceProcC = C.sub_4BE330
	serverPerformanceClickC = C.sub_4BE320
}

//export sub_4BDFD0
func sub_4BDFD0() C.int { return C.int(openServerPerformance()) }

//export sub_4BE120
func sub_4BE120(ptr unsafe.Pointer) C.int { return C.int(refreshServerPerformance(ptr)) }

//export sub_4BE320
func sub_4BE320(win *nox_window, event C.int, arg1, arg2 C.uintptr_t) C.int {
	return 1
}

//export sub_4BE330
func sub_4BE330(win *nox_window, event C.int, first, second C.uintptr_t) C.int {
	return C.int(handleServerPerformanceEvent(int32(event), uintptr(first), uintptr(second)))
}

//export sub_4BE610
func sub_4BE610() C.int {
	closeServerPerformanceWindow()
	return 0
}

//export sub_4BE800
func sub_4BE800(value C.int) C.int {
	return C.int(setPlasmaColor(int32(value)))
}

//export sub_4BE810
func sub_4BE810(a, b, c C.int, d C.char) C.char {
	return C.char(setPlasmaHalo(int32(a), int32(b), int32(c), byte(d)))
}
