package legacy

/*
#include "GAME2_3.h"
#include "cgo_const.h"

*/
import "C"
import (
	"unsafe"
)

type nox_thing = C.nox_thing

//export nox_xxx_getTTByNameSpriteMB_44CFC0
func nox_xxx_getTTByNameSpriteMB_44CFC0(name *C.nox_cgo_const_char) int32 {
	if name == nil {
		return 0
	}
	id := GoString(name)
	return int32(GetClient().Cli().Things.IndByID(id))
}

//export sub_44D330
func sub_44D330(name *C.char) *nox_thing {
	if name == nil {
		return nil
	}
	id := GoString(name)
	return (*C.nox_thing)(GetClient().Cli().Things.TypeByID(id).C())
}

//export nox_get_thing_name
func nox_get_thing_name(i_cgo int32) *C.char {
	i := int(i_cgo)
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return nil
	}
	return (*C.char)(unsafe.Pointer(t.Name))
}

//export nox_get_thing
func nox_get_thing(i_cgo int32) *nox_thing {
	i := int(i_cgo)
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return nil
	}
	return (*nox_thing)(t.C())
}

//export nox_get_thing_pretty_name
func nox_get_thing_pretty_name(i_cgo int32) *wchar2_t {
	i := int(i_cgo)
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return nil
	}
	return (*wchar2_t)(unsafe.Pointer(t.PrettyName))
}

//export nox_get_thing_desc
func nox_get_thing_desc(i_cgo int32) *wchar2_t {
	i := int(i_cgo)
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return nil
	}
	return (*wchar2_t)(unsafe.Pointer(t.Desc))
}

//export nox_get_thing_pretty_image
func nox_get_thing_pretty_image(i_cgo int32) int32 {
	i := int(i_cgo)
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return int32(0)
	}
	return int32(int(t.PrettyImage))
}

//export nox_drawable_link_thing
func nox_drawable_link_thing(a1c *nox_drawable, i_cgo int32) int32 {
	i := int(i_cgo)
	return int32(GetClient().Cli().LinkDrawableThing_44D0C0(asDrawable(a1c), i))
}
