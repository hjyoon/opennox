package legacy

/*
#include "inventory_detach_4ed0c0.h"
#include "GAME3_2.h"
*/
import "C"

//export sub_4ED0C0
func sub_4ED0C0(owner, item *C.nox_object_t) {
	detachInventoryItem_4ED0C0(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(item)),
	)
}
