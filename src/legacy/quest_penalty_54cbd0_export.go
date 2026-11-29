package legacy

/*
#include "GAME5.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func questPenaltyCEntry54CBD0(unit *server.Object) { C.sub_54CBD0(asObjectC(unit)) }

//export nox_server_questPenalty_native_54CBD0
func nox_server_questPenalty_native_54CBD0(unit *nox_object_t) { questPenalty54CBD0(asObjectS(unit)) }
