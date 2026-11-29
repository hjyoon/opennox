package legacy

/*
#include "defs.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

//export nox_xxx_updateSpark_53ADC0
func nox_xxx_updateSpark_53ADC0(source *nox_object_t) {
	server.SparkUpdateRaw53ADC0(asObjectS(source), sparkTrailPushRawRuntime().DelayedDelete)
}

//export nox_xxx_updateProjTrail_53AEC0
func nox_xxx_updateProjTrail_53AEC0(source *nox_object_t) *nox_object_t {
	return asObjectC(server.ProjectileTrailUpdateRaw53AEC0(asObjectS(source), sparkTrailPushRawRuntime().Trail))
}

//export nox_xxx_updatePush_53B030
func nox_xxx_updatePush_53B030(source *nox_object_t) {
	server.PushUpdateRaw53B030(asObjectS(source), sparkTrailPushRawRuntime().PushUnits)
}
