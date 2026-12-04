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
func nox_thing_read_FLOR_411540(f *nox_memfile, p *C.uchar) C.int {
	return C.int(readFloorDefinition_411540((*binfile.MemFile)(unsafe.Pointer(f)), unsafe.Pointer(p)))
}

//export nox_thing_read_EDGE_411850
func nox_thing_read_EDGE_411850(f *nox_memfile, p *C.uchar) C.int {
	return C.int(thingReadEdgeNative411850((*binfile.MemFile)(unsafe.Pointer(f)), unsafe.Pointer(p)))
}

//export nox_thing_skip_AUD_414D40
func nox_thing_skip_AUD_414D40(f *nox_memfile) C.int {
	return C.int(thingSkipAudioNative414D40((*binfile.MemFile)(unsafe.Pointer(f))))
}

//export nox_thing_read_FLOR_414DB0
func nox_thing_read_FLOR_414DB0(f *nox_memfile) C.int {
	return C.int(thingReadFloorNative414DB0((*binfile.MemFile)(unsafe.Pointer(f))))
}

//export nox_thing_read_EDGE_414E70
func nox_thing_read_EDGE_414E70(f *nox_memfile, p unsafe.Pointer) C.int {
	return C.int(thingReadEdgeNative414E70((*binfile.MemFile)(unsafe.Pointer(f)), p))
}

//export nox_thing_read_WALL_414F60
func nox_thing_read_WALL_414F60(f *nox_memfile, p unsafe.Pointer) C.int {
	return C.int(thingReadWallNative414F60((*binfile.MemFile)(unsafe.Pointer(f)), p))
}

//export nox_thing_skip_spells_415100
func nox_thing_skip_spells_415100(f *nox_memfile) C.int {
	return C.int(thingSkipSpellsNative415100((*binfile.MemFile)(unsafe.Pointer(f))))
}

//export nox_thing_read_image_415240
func nox_thing_read_image_415240(f *nox_memfile) C.int {
	return C.int(thingReadImageNative415240((*binfile.MemFile)(unsafe.Pointer(f))))
}

//export nox_thing_read_ability_415320
func nox_thing_read_ability_415320(f *nox_memfile) C.int {
	return C.int(thingReadAbilityNative415320((*binfile.MemFile)(unsafe.Pointer(f))))
}

//export nox_thing_read_audio_415660
func nox_thing_read_audio_415660(f *nox_memfile, p *C.char) C.int {
	return C.int(thingReadAudioNative415660((*binfile.MemFile)(unsafe.Pointer(f)), unsafe.Pointer(p)))
}
