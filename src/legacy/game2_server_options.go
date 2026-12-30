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

func serverOptionsNameInputC() *nox_window { return (*nox_window)(serverOptionsNameEntry_6D3D84.C()) }

func g2ServerMode(p *C.char) uint16 {
	return *(*uint16)(unsafe.Add(unsafe.Pointer(p), server.SettingsModeFlagsOffset))
}

//export sub_457460
func sub_457460(p *C.nox_cgo_const_char) C.int {
	return C.int(applyServerOptionLimits_457460((*server.GameSettingsRecord)(unsafe.Pointer(p))))
}

//export nox_xxx_guiServerOptionsTryHide_4574D0
func nox_xxx_guiServerOptionsTryHide_4574D0() C.int {
	return C.int(Nox_xxx_guiServerOptionsTryHide_4574D0())
}

//export sub_457B60
func sub_457B60(input *C.char) C.int {
	return C.int(refreshServerOptionControls_457B60((*server.GameSettingsRecord)(unsafe.Pointer(input))))
}

//export sub_457F30
func sub_457F30(value C.int) C.int {
	return C.int(showServerOptionQuestControls_457F30(int32(value)))
}

//export nox_xxx_windowServerOptionsDrawProc_458500
func nox_xxx_windowServerOptionsDrawProc_458500(w *C.nox_window, unused1 C.int) C.int {
	return C.int(drawServerOptionsFrame_458500(asWindow(w), nil))
}

//export nox_xxx_guiServerOptionsProc_458590
func nox_xxx_guiServerOptionsProc_458590(unused1 *C.nox_window, event C.int, a, b C.uintptr_t) C.int {
	return C.int(serverOptionWindowKey_458590(int(event), uintptr(a), uintptr(b)))
}

//export sub_459150
func sub_459150() C.char { return C.char(finishServerOptionApply_459150()) }

//export sub_4593B0
func sub_4593B0(tab C.int) C.int { return C.int(selectServerOptionTab_4593B0(int32(tab))) }

//export sub_459560
func sub_459560(id C.int) C.int { return C.int(orderServerOptionTabs_459560(int32(id))) }

//export sub_459700
func sub_459700() C.int { return C.int(resetSelectedServerMapRules_459700()) }

//export nox_xxx_guiServerOptionsHide_4597E0
func nox_xxx_guiServerOptionsHide_4597E0(save C.int) *C.int {
	return (*C.int)(unsafe.Pointer(closeServerOptionsWindow_4597E0(save != 0)))
}

//export sub_459870
func sub_459870() *C.char { return (*C.char)(unsafe.Pointer(serverOptionsRuleNotes_6D3B58)) }

//export sub_459A40
func sub_459A40(name *C.char) C.int {
	return C.int(setServerOptionName_459A40((*byte)(unsafe.Pointer(name))))
}

//export sub_459AA0
func sub_459AA0(output unsafe.Pointer) C.int {
	return C.int(readServerGUISettings_459AA0((*server.GameSettingsRecord)(output)))
}

//export sub_459C30
func sub_459C30() C.int { return C.int(refreshServerOptionsFromRecord_459C30()) }

//export sub_459D50
func sub_459D50(v C.int) C.int { SetServerOptionsDirty_459D50(int(v)); return v }

//export sub_459D60
func sub_459D60() C.int { return C.int(ServerOptionsDirty_459D60()) }

//export sub_459D80
func sub_459D80(hidden C.int) C.int {
	return C.int(setServerOptionsHidden_459D80(hidden != 0))
}

//export sub_459DA0
func sub_459DA0() C.int { return C.int(ServerOptionsOpen_459DA0()) }
