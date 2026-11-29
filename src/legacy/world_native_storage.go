package legacy

/*
#include "world_native_storage.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var archiveAndMapgenStorage, _ = alloc.New(C.nox_archive_mapgen_state_t{})

//export nox_archive_mapgen_storage
func nox_archive_mapgen_storage() *C.nox_archive_mapgen_state_t { return archiveAndMapgenStorage }

//export nox_world_owner_storage
func nox_world_owner_storage() *C.nox_world_owner_state_t {
	return (*C.nox_world_owner_state_t)(unsafe.Pointer(worldOwnerStorage))
}

//export nox_world_word_storage
func nox_world_word_storage() *C.nox_world_word_state_t {
	return (*C.nox_world_word_state_t)(unsafe.Pointer(worldWordStorage))
}

var (
	_ [C.NOX_WORLD_TILE_CAPACITY - worldTileCapacity]struct{}
	_ [worldTileCapacity - C.NOX_WORLD_TILE_CAPACITY]struct{}
	_ [C.sizeof_nox_world_owner_state_t - unsafe.Sizeof(worldOwnerState{})]struct{}
	_ [unsafe.Sizeof(worldOwnerState{}) - C.sizeof_nox_world_owner_state_t]struct{}
	_ [C.sizeof_nox_world_word_state_t - unsafe.Sizeof(worldWordState{})]struct{}
	_ [unsafe.Sizeof(worldWordState{}) - C.sizeof_nox_world_word_state_t]struct{}
)
