package legacy

/*
#include "drop_owned_crowns_4ed050.h"
*/
import "C"

//export sub_4ED050
func sub_4ED050(owner, target *C.nox_object_t) {
	s := GetServer().S()
	s.DropOwnedCrowns4ED050(
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(target)),
		dropOwnedCrownsRuntime4ED050(s),
	)
}
