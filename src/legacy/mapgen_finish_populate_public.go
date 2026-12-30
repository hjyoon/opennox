package legacy

/*
#include "GAME2_1.h"
#include "GAME3_2.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "server__mapgen__generate__populate.h"
*/
import "C"

import (
	"math"
	"unsafe"
)

//export sub_4D42C0
func sub_4D42C0() C.int {
	archive := (*mapArchiveState)(unsafe.Pointer(archiveAndMapgenStorage))
	return C.int(archive.mapgenStartingRoomToken_4D42C0())
}

//export sub_5259D0
func sub_5259D0() C.double {
	return C.double(math.Float32frombits(uint32(legacyWords.mapgenMaximumRoomDistanceBits_833AB0)))
}

//export sub_5259E0
func sub_5259E0() C.int {
	return C.int(archiveAndMapgenStorage.farthest_room)
}

//export nox_mapgenFinishPopulateNative_5228B0
func nox_mapgenFinishPopulateNative_5228B0(theme *C.uint8_t) {
	legacyMapgenLayout.finishPopulation((*mapgenThemeRecord)(unsafe.Pointer(theme)), nil)
}

//export nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate
func nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate(themeToken C.int) {
	theme := resolveMapgenPointer(uintptr(uint32(themeToken)))
	nox_mapgenFinishPopulateNative_5228B0((*C.uint8_t)(theme))
}
