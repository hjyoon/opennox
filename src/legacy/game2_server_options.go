package legacy

/*
#include "cgo_const.h"
#include "game2_server_bridge.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func serverOptionsNameInputC() *nox_window { return (*nox_window)(serverOptionsNameEntry.C()) }

func g2ServerAt(p *C.char, off uintptr) unsafe.Pointer { return unsafe.Add(unsafe.Pointer(p), off) }
func g2ServerMode(p *C.char) uint16                    { return *(*uint16)(g2ServerAt(p, 52)) }

//export sub_457460
func sub_457460(p *C.nox_cgo_const_char) C.int {
	return C.int(applyServerOptionLimits((*server.Settings2)(unsafe.Pointer(p))))
}

//export nox_xxx_guiServerOptionsTryHide_4574D0
func nox_xxx_guiServerOptionsTryHide_4574D0() C.int {
	return C.int(Nox_xxx_guiServerOptionsTryHide_4574D0())
}

//export sub_457B60
func sub_457B60(input *C.char) C.int {
	return C.int(refreshServerOptionControls((*server.Settings2)(unsafe.Pointer(input))))
}

//export sub_457F30
func sub_457F30(value C.int) C.int {
	return C.int(showServerOptionQuestControls(int32(value)))
}

//export nox_xxx_windowServerOptionsDrawProc_458500
func nox_xxx_windowServerOptionsDrawProc_458500(w *C.nox_window, unused1 C.int) C.int {
	return C.int(drawServerOptionsFrame(asWindow(w), nil))
}

//export nox_xxx_guiServerOptionsProc_458590
func nox_xxx_guiServerOptionsProc_458590(unused1 *C.nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(serverOptionWindowKey(int(event), uintptr(a), uintptr(b)))
}

//export sub_459150
func sub_459150() C.char { return C.char(finishServerOptionApply()) }

//export sub_4593B0
func sub_4593B0(tab C.int) C.int { return C.int(selectServerOptionTab(int32(tab))) }

//export sub_459560
func sub_459560(id C.int) C.int { return C.int(orderServerOptionTabs(int32(id))) }

//export sub_459700
func sub_459700() C.int { return C.int(resetSelectedServerRules()) }

//export nox_xxx_guiServerOptionsHide_4597E0
func nox_xxx_guiServerOptionsHide_4597E0(save C.int) *C.int {
	return (*C.int)(unsafe.Pointer(closeServerOptionsWindow(save != 0)))
}

//export sub_459870
func sub_459870() *C.char { return (*C.char)(unsafe.Pointer(serverOptionsRules)) }

//export sub_459A40
func sub_459A40(name *C.char) C.int {
	return C.int(setServerOptionName((*byte)(unsafe.Pointer(name))))
}

//export sub_459AA0
func sub_459AA0(output unsafe.Pointer) C.int {
	return C.int(game2ServerApply459AA0(output))
}

//export sub_459C30
func sub_459C30() C.int {
	data := C.nox_xxx_cliGamedataGet_416590(1)
	sub_453F70((*C.nox_cgo_const_void)(g2ServerAt(data, 24)))
	sub_4535E0((*C.int)(unsafe.Add(unsafe.Pointer(data), 44)))
	sub_4535F0(C.int(*(*uint32)(unsafe.Add(unsafe.Pointer(data), 48))))
	if serverSharedWindows.options == nil {
		return 0
	}
	sub_459880(data)
	C.sub_4BDF70((*C.int)(unsafe.Pointer(data)))
	nox_client_guiserv_updateMapList_458230(C.int(*(*uint16)(unsafe.Add(unsafe.Pointer(data), 52))), data, false)
	sub_457460(data)
	name := nox_xxx_guiServerOptionsGetGametypeName_4573C0(C.short(*(*uint16)(unsafe.Add(unsafe.Pointer(data), 52))))
	return C.int(g2ServerText(g2ServerChild(serverSharedWindows.options, 10119), 16385, unsafe.Pointer(name), 0))
}

//export sub_459D50
func sub_459D50(v C.int) C.int { Sub_459D50(int(v)); return v }

//export sub_459D60
func sub_459D60() C.int { return C.int(Sub_459D60()) }

//export sub_459D80
func sub_459D80(hidden C.int) C.int {
	return C.int(setServerOptionsHidden(hidden != 0))
}

//export sub_459DA0
func sub_459DA0() C.int { return C.int(Sub_459DA0()) }
