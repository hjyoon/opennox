package legacy

/*
#include "GAME5.h"
*/
import "C"

//export nox_xxx_collideTrigger_54FCD0_go
func nox_xxx_collideTrigger_54FCD0_go(trigger, candidate *nox_object_t) {
	triggerCollideCall54FCD0(asObjectS(trigger), asObjectS(candidate), nil)
}
