package legacy

/*
#include "client__draw__drawrays.h"
#include "client__draw__fx.h"
#include "cgo_const.h"
typedef const nox_drawable nox_transient_const_drawable;
*/
import "C"

import "unsafe"

var _ = [1]struct{}{}[C.NOX_CLIENT_TRANSIENT_RAY_CAPACITY-transientRayCapacity]

//export nox_client_transient_ray_add
func nox_client_transient_ray_add(dr *nox_drawable) C.bool {
	return C.bool(addTransientRay(asDrawable(dr)))
}

//export nox_client_transient_ray_at
func nox_client_transient_ray_at(index C.size_t) *nox_drawable {
	if index >= C.size_t(transientRays.count) {
		return nil
	}
	return (*nox_drawable)(transientRays.drawables[index].C())
}

//export nox_client_transient_ray_contains
func nox_client_transient_ray_contains(dr *C.nox_transient_const_drawable) C.int {
	return C.int(bool2int(ClientTransientRayContains(AsDrawableP(unsafe.Pointer(dr)))))
}

//export nox_client_transient_ray_count
func nox_client_transient_ray_count() C.size_t {
	return C.size_t(clientTransientRayCount49BDD0())
}

//export nox_client_transient_ray_clear
func nox_client_transient_ray_clear() {
	clientTransientRayClear49BDD0()
}

//export nox_client_transient_ray_set_payload
func nox_client_transient_ray_set_payload(dr *nox_drawable, endpoints *C.nox_cgo_const_uchar) {
	setTransientRayPayload(asDrawable(dr), (*[8]byte)(unsafe.Pointer(endpoints)))
}

//export nox_xxx_netDrawRays_49BDD0
func nox_xxx_netDrawRays_49BDD0(data *C.uchar) *nox_drawable {
	if data == nil {
		return nil
	}
	return (*nox_drawable)(drawTransientRay49BDD0((*[9]byte)(unsafe.Pointer(data))).C())
}
