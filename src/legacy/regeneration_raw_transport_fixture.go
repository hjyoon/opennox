package legacy

/*
#include <stdint.h>
#include "regeneration_raw_4e01d0.h"
typedef void (*regeneration_raw_transport_fn_4e01d0)(void*,nox_object_t*);
static uintptr_t regeneration_raw_transport_seen_4e01d0[2];
static void regeneration_raw_transport_stub_4e01d0(void* effect,nox_object_t* item) {
 regeneration_raw_transport_seen_4e01d0[0]=(uintptr_t)effect;
 regeneration_raw_transport_seen_4e01d0[1]=(uintptr_t)item;
}
static void regeneration_raw_transport_control_4e01d0(void* effect,nox_object_t* item) {
 regeneration_raw_transport_fn_4e01d0 fn=regeneration_raw_transport_stub_4e01d0;
 fn(effect,item);
}
static uintptr_t regeneration_raw_transport_get_4e01d0(int index) {
 return regeneration_raw_transport_seen_4e01d0[index];
}
*/
import "C"

import "unsafe"

func regenerationRawTransportControl4E01D0(effect, item unsafe.Pointer) (actual [2]uintptr) {
	C.regeneration_raw_transport_control_4e01d0(effect, (*C.nox_object_t)(item))
	for i := range actual {
		actual[i] = uintptr(C.regeneration_raw_transport_get_4e01d0(C.int(i)))
	}
	return
}
