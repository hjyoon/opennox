package legacy

/*
#include "GAME1.h"
#include "GAME1_2.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "client__shell__noxworld.h"
*/
import "C"
import (
	"unsafe"
)

func (s *Nox_gui_server_ent_t) C() *C.nox_gui_server_ent_t {
	return (*C.nox_gui_server_ent_t)(unsafe.Pointer(s))
}

//export nox_client_refreshServerList_4378B0
func nox_client_refreshServerList_4378B0() { RefreshLobbyServerList_4378B0() }

//export sub_438770_waitList
func sub_438770_waitList() { CollectLobbyDiscoveryResults_438770() }

//export nox_xxx_createSocketLocal_554B40
func nox_xxx_createSocketLocal_554B40(port uint16) int32 {
	if err := OpenLobbyDiscoverySocket_554B40(int(port)); err != nil {
		return int32(-1)
	}
	return int32(0)
}

//export sub_554D10
func sub_554D10() int32 { return int32(StopLobbyDiscovery_554D10()) }

//export sub_4373A0
func sub_4373A0() { BackFromServerBrowser_4373A0() }
