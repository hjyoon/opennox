package legacy

/*
#include "memfile.h"
#include "GAME1.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

var _ [unsafe.Sizeof(server.TileDef{})]byte = [C.sizeof_nox_tileDef_t]byte{}

//export nox_thing_read_FLOR_411540
func nox_thing_read_FLOR_411540(file *nox_memfile, scratch *C.uchar) C.int {
	return C.int(readFloorDefinition_411540((*binfile.MemFile)(unsafe.Pointer(file)), unsafe.Pointer(scratch)))
}

//export nox_thing_read_EDGE_411850
func nox_thing_read_EDGE_411850(file *nox_memfile, scratch *C.uchar) C.int {
	return C.int(readFloorEdgeDefinition_411850((*binfile.MemFile)(unsafe.Pointer(file)), unsafe.Pointer(scratch)))
}

//export nox_thing_skip_AUD_414D40
func nox_thing_skip_AUD_414D40(file *nox_memfile) C.int {
	return C.int(skipAudioDefinitions_414D40((*binfile.MemFile)(unsafe.Pointer(file))))
}

//export nox_thing_read_FLOR_414DB0
func nox_thing_read_FLOR_414DB0(file *nox_memfile) C.int {
	return C.int(skipFloorDefinition_414DB0((*binfile.MemFile)(unsafe.Pointer(file))))
}

//export nox_thing_read_EDGE_414E70
func nox_thing_read_EDGE_414E70(file *nox_memfile, scratch unsafe.Pointer) C.int {
	return C.int(skipFloorEdgeDefinition_414E70((*binfile.MemFile)(unsafe.Pointer(file)), scratch))
}

//export nox_thing_read_WALL_414F60
func nox_thing_read_WALL_414F60(file *nox_memfile, scratch unsafe.Pointer) C.int {
	return C.int(skipWallDefinition_414F60((*binfile.MemFile)(unsafe.Pointer(file)), scratch))
}

//export nox_thing_skip_spells_415100
func nox_thing_skip_spells_415100(file *nox_memfile) C.int {
	return C.int(skipSpellDefinitions_415100((*binfile.MemFile)(unsafe.Pointer(file))))
}

//export nox_thing_read_image_415240
func nox_thing_read_image_415240(file *nox_memfile) C.int {
	return C.int(skipImageResources_415240((*binfile.MemFile)(unsafe.Pointer(file))))
}

//export nox_thing_read_ability_415320
func nox_thing_read_ability_415320(file *nox_memfile) C.int {
	return C.int(skipAbilityDefinitions_415320((*binfile.MemFile)(unsafe.Pointer(file))))
}

//export nox_thing_read_audio_415660
func nox_thing_read_audio_415660(file *nox_memfile, scratch *C.char) C.int {
	return C.int(readAudioDefinitions_415660((*binfile.MemFile)(unsafe.Pointer(file)), unsafe.Pointer(scratch)))
}
