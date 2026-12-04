package legacy

/*
#include <stdlib.h>
#include "client__io__win95__focus.h"

enum {
    nox_focus_field_offset = offsetof(obj_5D4594_754088_t, field_4),
    nox_focus_name_offset = offsetof(obj_5D4594_754088_t, name)
};
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var (
	_ [C.sizeof_obj_5D4594_754088_t - unsafe.Sizeof(focusRecord{})]struct{}
	_ [unsafe.Sizeof(focusRecord{}) - C.sizeof_obj_5D4594_754088_t]struct{}
	_ [C.nox_focus_field_offset - unsafe.Offsetof(focusRecord{}.argument)]struct{}
	_ [unsafe.Offsetof(focusRecord{}.argument) - C.nox_focus_field_offset]struct{}
	_ [C.nox_focus_name_offset - unsafe.Offsetof(focusRecord{}.label)]struct{}
	_ [unsafe.Offsetof(focusRecord{}.label) - C.nox_focus_name_offset]struct{}
)

func wrapForeignFocusCallback(callback unsafe.Pointer) func(int32) {
	return func(argument int32) { ccall.CallVoidInt(callback, int(argument)) }
}

func focusRegistrationAbort() { C.abort() }

//export sub_42EDC0
func sub_42EDC0() { resetFocusCallbacks_42EDC0() }

//export sub_42EBB0
func sub_42EBB0(kind C.uint, callback C.nox_focus_callback, field C.int, name *C.nox_focus_name) {
	registerFocusCallback_42EBB0(uint32(kind), unsafe.Pointer(callback), int32(field), (*byte)(unsafe.Pointer(name)))
}
