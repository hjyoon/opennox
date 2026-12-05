package legacy

/*
#include "GAME2_3.h"
#include "memfile.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/binfile"
)

//export nox_parse_thing_light_dir
func nox_parse_thing_light_dir(thing *C.nox_thing, file *C.nox_memfile, attributeValue *C.char) C.bool {
	return C.bool(parseThingLightDirection_44B2D0((*client.ObjectType)(unsafe.Pointer(thing)), (*binfile.MemFile)(unsafe.Pointer(file)), (*byte)(unsafe.Pointer(attributeValue))))
}

//export nox_parse_thing_light_penumbra
func nox_parse_thing_light_penumbra(thing *C.nox_thing, file *C.nox_memfile, attributeValue *C.char) C.bool {
	return C.bool(parseThingLightPenumbra_44B330((*client.ObjectType)(unsafe.Pointer(thing)), (*binfile.MemFile)(unsafe.Pointer(file)), (*byte)(unsafe.Pointer(attributeValue))))
}

//export nox_parse_thing_client_update
func nox_parse_thing_client_update(thing *C.nox_thing, f *C.nox_memfile, attr *C.char) C.bool {
	return C.bool(parseThingClientUpdate((*client.ObjectType)(unsafe.Pointer(thing)), (*binfile.MemFile)(unsafe.Pointer(f)), (*byte)(unsafe.Pointer(attr))))
}

//export nox_parse_thing_pretty_image
func nox_parse_thing_pretty_image(thing *C.nox_thing, f *C.nox_memfile, attr *C.char) C.bool {
	return C.bool(parseThingPrettyImage((*client.ObjectType)(unsafe.Pointer(thing)), (*binfile.MemFile)(unsafe.Pointer(f)), (*byte)(unsafe.Pointer(attr))))
}
