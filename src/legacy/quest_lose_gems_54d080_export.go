package legacy

/*
#include "GAME5.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/server"
)

func questLoseGemsCEntry54D080(unit *server.Object) { C.sub_54D080(asObjectC(unit)) }

//export nox_server_questLoseGems_native_54D080
func nox_server_questLoseGems_native_54D080(unit *nox_object_t) { questLoseGems54D080(asObjectS(unit)) }
