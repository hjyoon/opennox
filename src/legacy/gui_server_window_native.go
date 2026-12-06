package legacy

/*
#include "game2_server_bridge.h"

*/
import "C"

import "unsafe"

func init() {
	serverOptionProcC = unsafe.Pointer(C.nox_xxx_guiServerOptionsProcPre_4585D0)
	serverOptionKeyC = unsafe.Pointer(C.nox_xxx_guiServerOptionsProc_458590)
	serverOptionDrawC = unsafe.Pointer(C.nox_xxx_windowServerOptionsDrawProc_458500)
	serverOptionsAutoAssignTipC = unsafe.Pointer(C.nox_xxx_options_457AA0)
	serverOptionsTeamDamageTipC = unsafe.Pointer(C.nox_xxx_options_457B00)
}

type serverOptionsChildWindows struct {
	mapList_6D3D74                 *nox_window
	mapListPanel_6D3D78            *nox_window
	matchSettingsPanel_6D3D7C      *nox_window
	teamSettingsPanel_6D3D80       *nox_window
	scoreLimitEntry_6D3D88         *nox_window
	timeLimitEntry_6D3D8C          *nox_window
	gamePanel_6D3D90               *nox_window
	accessTab                      *nox_window
	playersTab                     *nox_window
	generalGameOptionsPanel_6D3D9C *nox_window
	generalTab                     *nox_window
}

var serverOptionsChildren = (*serverOptionsChildWindows)(unsafe.Pointer(&serverOptionChildren))

var _ [unsafe.Sizeof(serverOptionWindowChildren{})]byte = [unsafe.Sizeof(serverOptionsChildWindows{})]byte{}

var serverSharedWindows = (*C.nox_game2_server_windows_t)(unsafe.Pointer(serverWindows))

var (
	_ [C.sizeof_nox_game2_server_windows_t - unsafe.Sizeof(serverWindowState{})]struct{}
	_ [unsafe.Sizeof(serverWindowState{}) - C.sizeof_nox_game2_server_windows_t]struct{}
	_ [unsafe.Offsetof(C.nox_game2_server_windows_t{}.spell_names) - unsafe.Offsetof(serverWindowState{}.spellNames)]struct{}
	_ [unsafe.Offsetof(serverWindowState{}.spellNames) - unsafe.Offsetof(C.nox_game2_server_windows_t{}.spell_names)]struct{}
)

//export nox_game2_server_windows_storage
func nox_game2_server_windows_storage() *C.nox_game2_server_windows_t { return serverSharedWindows }

//export nox_xxx_guiServerOptsLoad_457500
func nox_xxx_guiServerOptsLoad_457500() C.int { return C.int(openServerOptionsWindow_457500()) }
