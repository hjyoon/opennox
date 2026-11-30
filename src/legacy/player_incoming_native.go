package legacy

/*
#include "GAME3_2.h"
*/
import "C"

//export nox_xxx_netPlayerIncomingServ_4DDF60
func nox_xxx_netPlayerIncomingServ_4DDF60(index C.int) C.int {
	return C.int(receiveIncomingPlayer4DDF60(int32(index)))
}

//export nox_xxx_sendAllPlayerIDs_4DE270
func nox_xxx_sendAllPlayerIDs_4DE270(player *nox_playerInfo) C.int {
	return C.int(GetServer().S().SendIncomingCampingMarkers4DE270(asPlayerS(player)))
}
