package legacy

/*
#include "GAME2_3.h"
#include "common/alloc/classes/alloc_class.h"

*/
import "C"

import "unsafe"

var (
	_ [unsafe.Sizeof(clientHealthChange{}) - C.sizeof_nox_health_change]struct{}
	_ [C.sizeof_nox_health_change - unsafe.Sizeof(clientHealthChange{})]struct{}
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_health_change{}.next)-unsafe.Offsetof(clientHealthChange{}.next)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_health_change{}.prev)-unsafe.Offsetof(clientHealthChange{}.prev)]
)

//export nox_xxx_allocArrayHealthChanges_49A5F0
func nox_xxx_allocArrayHealthChanges_49A5F0() C.int {
	return C.int(Nox_xxx_allocArrayHealthChanges_49A5F0())
}

//export sub_49A630
func sub_49A630() { resetHealthChanges() }

//export nox_xxx_cliAddHealthChange_49A650
func nox_xxx_cliAddHealthChange_49A650(code C.int, delta C.short) *C.nox_health_change {
	return (*C.nox_health_change)(unsafe.Pointer(addHealthChange(uint32(code), int16(delta))))
}

//export sub_49A6A0
func sub_49A6A0(view *nox_draw_viewport_t, drawable *nox_drawable) {
	drawHealthChanges(asViewport(view), asDrawable(drawable))
}

//export sub_49A880
func sub_49A880(change *C.nox_health_change) {
	releaseHealthChange_49A880((*clientHealthChange)(unsafe.Pointer(change)))
}

//export sub_49A8C0
func sub_49A8C0() C.int {
	FreeHealthChangeIndicators_49A8C0()
	return 0
}
