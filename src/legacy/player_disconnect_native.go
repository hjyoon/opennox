package legacy

/*
#include "GAME3_2.h"
*/
import "C"

//export nox_xxx_playerForceDisconnect_4DE7C0
func nox_xxx_playerForceDisconnect_4DE7C0(playerIndex C.int) {
	releaseDisconnectedPlayer_4DE7C0(int32(playerIndex))
}
