package legacy

/*
#include "cgo_const.h"
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "client__gui__servopts__advserv.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_loadAdvancedWnd_4BDC10
func nox_xxx_loadAdvancedWnd_4BDC10(settings *C.int) C.int {
	return C.int(openAdvancedServerOptions((*server.GameSettingsRecord)(unsafe.Pointer(settings))))
}

//export sub_4BDC70
func sub_4BDC70(settings *C.int) C.int {
	return C.int(initializeAdvancedServerOptions_4BDC70((*server.GameSettingsRecord)(unsafe.Pointer(settings))))
}

//export sub_4BDD10
func sub_4BDD10() C.int { return C.int(openAdvancedServerTab_4BDD10()) }

//export sub_4BDDA0
func sub_4BDDA0(win *nox_window, event C.int, control *nox_window, eventArg C.uintptr_t) C.int {
	return C.int(gui.EventRespInt(consumeAdvancedServerTabInput_4BDDA0(asWindow(win), nil)))
}

//export nox_xxx_windowAdvancedServProc_4BDDB0
func nox_xxx_windowAdvancedServProc_4BDDB0(win *nox_window, event C.int, control *nox_window, eventArg C.uintptr_t) C.int {
	return C.int(handleAdvancedServerOptionsEvent_4BDDB0(int(event), asWindow(control)))
}

//export sub_4BDF30
func sub_4BDF30() C.int { return C.int(closeAdvancedServerOptions_4BDF30()) }

//export sub_4BDF70
func sub_4BDF70(settings *C.int) C.int {
	return C.int(refreshOpenAdvancedServerOptions_4BDF70((*server.GameSettingsRecord)(unsafe.Pointer(settings))))
}

//export sub_4BDF90
func sub_4BDF90(settings *C.int) C.int {
	return C.int(refreshAdvancedServerOptions_4BDF90((*server.GameSettingsRecord)(unsafe.Pointer(settings))))
}

func init() {
	advancedServerProcC = unsafe.Pointer(C.nox_xxx_windowAdvancedServProc_4BDDB0)
	advancedServerClickC = unsafe.Pointer(C.sub_4BDDA0)
	serverPerformanceProcC = C.sub_4BE330
	serverPerformanceClickC = C.sub_4BE320
}

//export sub_4BDFD0
func sub_4BDFD0() C.int { return C.int(openServerPerformanceOptions_4BDFD0()) }

//export sub_4BE120
func sub_4BE120(ptr unsafe.Pointer) C.int {
	return C.int(refreshServerPerformance_4BE120((*server.Settings)(ptr)))
}

//export sub_4BE320
func sub_4BE320(win *nox_window, event C.int, eventData, eventValue C.uintptr_t) C.int {
	return C.int(gui.EventRespInt(consumeServerPerformanceInput_4BE320(asWindow(win), nil)))
}

//export sub_4BE330
func sub_4BE330(win *nox_window, event C.int, first, second C.uintptr_t) C.int {
	return C.int(handleServerPerformanceEvent_4BE330(int32(event), uintptr(first), uintptr(second)))
}

//export sub_4BE610
func sub_4BE610() C.int {
	CloseServerPerformanceOptions_4BE610()
	return 0
}

//export sub_4BE800
func sub_4BE800(value C.int) C.int {
	return C.int(setPlasmaLineColor_4BE800(int32(value)))
}

//export sub_4BE810
func sub_4BE810(a, b, c C.int, d C.char) C.char {
	return C.char(setPlasmaHalo_4BE810(int32(a), int32(b), int32(c), byte(d)))
}
