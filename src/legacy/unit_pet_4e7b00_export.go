package legacy

/*
#include "GAME3_3.h"
*/
import "C"

//export nox_xxx_unitBecomePet_4E7B00
func nox_xxx_unitBecomePet_4E7B00(owner, pet *nox_object_t) {
	unitBecomePetRuntime4E7B00(asObjectS(owner), asObjectS(pet))
}

//export nox_xxx_monsterRemoveMonitors_4E7B60
func nox_xxx_monsterRemoveMonitors_4E7B60(owner, pet *nox_object_t) {
	unitBecomeEnemyRuntime4E7B60(asObjectS(owner), asObjectS(pet))
}
