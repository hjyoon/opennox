package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME3_2.h"
#include "native_callback_calls.h"
static uintptr_t modifier_predicate_transport_seen_4e03d0[6];
static int32_t modifier_predicate_transport_stub_4e03d0(void* effect,nox_object_t* item,uintptr_t context,nox_object_t* target,uintptr_t other,int32_t* out){
 uintptr_t values[6]={(uintptr_t)effect,(uintptr_t)item,context,(uintptr_t)target,other,(uintptr_t)out};
 for(int i=0;i<6;i++)modifier_predicate_transport_seen_4e03d0[i]=values[i];
 *out=INT32_C(0x13579bdf);return INT32_C(0x2468ace0);
}
static void* modifier_predicate_transport_pointer_4e03d0(void){return (void*)modifier_predicate_transport_stub_4e03d0;}
static uintptr_t modifier_predicate_transport_get_4e03d0(int index){return modifier_predicate_transport_seen_4e03d0[index];}
*/
import "C"

import "unsafe"

func modifierPredicateRootPointer4E03D0(which int) unsafe.Pointer {
	switch int32(which) {
	case 0, 1:
		return modifierPredicatesCallback4E03D0(which)
	default:
		return C.nox_xxx_unusedCheckGripEffect_4E03F0
	}
}

func modifierPredicatesTracedPublic4E03D0(which int, argument unsafe.Pointer, opaque [4]uint32, output unsafe.Pointer) int32 {
	var args [4]uintptr
	for i, value := range opaque {
		args[i] = uintptr(value)
	}
	fn := modifierPredicateRootPointer4E03D0(which)
	recordModifierPredicateCall4E03D0(fn, argument, output, args, 0, 0, 0, 0)
	result := modifierPredicatesPublic4E03D0(which, argument, opaque, output)
	recordModifierPredicateCall4E03D0(fn, argument, output, args, 1, 0, 0, result)
	return result
}

func init() {
	modifierPredicateForeignCall4E03D0 = callForeignModifierPredicate4E03D0
}

func callForeignModifierPredicate4E03D0(fn, effect unsafe.Pointer, opaque [4]uintptr, output *int32) int32 {
	return int32(C.nox_legacy_call_modifier_predicate(fn, effect,
		C.uintptr_t(opaque[0]), C.uintptr_t(opaque[1]), C.uintptr_t(opaque[2]), C.uintptr_t(opaque[3]),
		(*C.int32_t)(unsafe.Pointer(output))))
}

func modifierPredicateInvoke4E03D0(fn, effect unsafe.Pointer, opaque [4]uintptr, output *int32) int32 {
	return traceModifierPredicateCall4E03D0(fn, effect, opaque, output, callForeignModifierPredicate4E03D0)
}

func modifierPredicateTransportControl4E03D0(effect unsafe.Pointer, opaque [4]uintptr, output *int32) (result int32, actual [6]uintptr) {
	result = modifierPredicateInvoke4E03D0(C.modifier_predicate_transport_pointer_4e03d0(), effect, opaque, output)
	for i := range actual {
		actual[i] = uintptr(C.modifier_predicate_transport_get_4e03d0(C.int(i)))
	}
	return
}
