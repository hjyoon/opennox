package legacy

/*
#include "GAME3_2.h"

void nullsub_39(void);
void nox_xxx_drainMEffect_4E0740(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, int32_t* damage);
void nox_xxx_vampirismEffect_4E07C0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, int32_t* damage);
void nox_xxx_poisonEffect_4E0850(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, void* context);
void nox_xxx_sympathyEffect_4E08E0(void* effect, nox_object_t* weapon, nox_object_t* owner, nox_object_t* target, int32_t* damage);
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

var itemPreDamageIDs = [...]unsafe.Pointer{
	C.nox_xxx_drainMEffect_4E0740,
	C.nox_xxx_vampirismEffect_4E07C0,
	C.nox_xxx_poisonEffect_4E0850,
	C.nullsub_39,
	C.nox_xxx_sympathyEffect_4E08E0,
}

func supportsLegacyDamageCallbacks() bool { return unsafe.Sizeof(uintptr(0)) == 4 }

func callForeignLateDefend4E1320(fnc unsafe.Pointer, effect *server.ModifierEff, item, target, weapon, source *server.Object, context *[2]int32) {
	ccall.CallVoidPtr6(fnc, effect.C(), item.CObj(), target.CObj(), weapon.CObj(), source.CObj(), unsafe.Pointer(context))
}
