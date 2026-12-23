package legacy

/*
#include <stdlib.h>
#include "game2_server_bridge.h"
#include "client__gui__servopts__playrlst.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func init() {
	serverRosterProcC = unsafe.Pointer(C.sub_4567C0)
	serverRosterDrawC = unsafe.Pointer(C.sub_456640)
}

func attachServerListScrollbar(root, list *nox_window, thumbID, upID, downID int32, slider, lit unsafe.Pointer) {
	configureServerListScrollbar(asWindow(root), asWindow(list), uint(thumbID), uint(upID), uint(downID),
		noxrender.ImageHandle(slider), noxrender.ImageHandle(lit))
}

//export nox_xxx_guiServerPlayersLoad_456270
func nox_xxx_guiServerPlayersLoad_456270(parent *C.nox_window) *C.nox_window {
	return (*C.nox_window)(openServerRoster(asWindow(parent)).C())
}

//export sub_4567C0
func sub_4567C0(unusedWindow *C.nox_window, event C.int, window *C.nox_window, unusedArg C.uintptr_t) C.int {
	handleServerRosterEvent_4567C0(int(event), asWindow(window))
	return 0
}

//export sub_457010
func sub_457010(team *C.nox_team_t, name *C.wchar2_t) C.int {
	return C.int(updateServerRosterTeamName_457010(asTeam(team), (*uint16)(unsafe.Pointer(name))))
}

//export sub_457230
func sub_457230(name *C.wchar2_t) C.uintptr_t {
	return C.uintptr_t(addServerRosterTeam_457230((*uint16)(unsafe.Pointer(name))))
}
