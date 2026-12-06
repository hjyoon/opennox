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
	return C.bool(parseThingLightDirection_44B2D0((*client.ObjectType)(unsafe.Pointer(thing)), nil, GoString(attributeValue), nil) == nil)
}

//export nox_parse_thing_light_penumbra
func nox_parse_thing_light_penumbra(thing *C.nox_thing, file *C.nox_memfile, attributeValue *C.char) C.bool {
	return C.bool(parseThingLightPenumbra_44B330((*client.ObjectType)(unsafe.Pointer(thing)), nil, GoString(attributeValue), nil) == nil)
}

//export nox_parse_thing_client_update
func nox_parse_thing_client_update(thing *C.nox_thing, file *C.nox_memfile, attributeValue *C.char) C.bool {
	value := GoString(attributeValue)
	_, end := thingClientUpdateToken(value)
	if end < len(value) {
		*(*C.char)(unsafe.Add(unsafe.Pointer(attributeValue), end)) = 0
	}
	return C.bool(parseThingClientUpdate_4B5C40((*client.ObjectType)(unsafe.Pointer(thing)), nil, value[:end], nil) == nil)
}

//export nox_parse_thing_pretty_image
func nox_parse_thing_pretty_image(thing *C.nox_thing, file *C.nox_memfile, attributeValue *C.char) C.bool {
	return C.bool(parseThingPrettyImage_44C500((*client.ObjectType)(unsafe.Pointer(thing)), (*binfile.MemFile)(unsafe.Pointer(file)), "", nil) == nil)
}
