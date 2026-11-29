package legacy

/*
#include "GAME3_3.h"
#include "GAME5_2.h"
typedef intptr_t (*unit_set_hp_entry)(nox_object_t* obj, unsigned short amount);
_Static_assert(_Generic(&nox_xxx_unitSetHP_4E4560, unit_set_hp_entry: 1, default: 0), "unit set HP ABI");
*/
import "C"

import "github.com/opennox/opennox/v1/server"

//export nox_xxx_unitSetHP_4E4560
func nox_xxx_unitSetHP_4E4560(obj *nox_object_t, amount C.ushort) C.intptr_t {
	return C.intptr_t(unitSetHPNative4E4560(asObjectS(obj), uint16(amount)))
}

func unitSetHPCEntry4E4560(obj *server.Object, amount uint16) uintptr {
	return uintptr(C.nox_xxx_unitSetHP_4E4560(asObjectC(obj), C.ushort(amount)))
}
