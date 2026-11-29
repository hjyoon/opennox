package legacy

/*
#include "floor_tile_storage.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var floorEditState, _ = alloc.New(C.nox_floor_edit_state_t{})

//export nox_floor_edit_storage
func nox_floor_edit_storage() *C.nox_floor_edit_state_t { return floorEditState }

//export nox_floor_tile_storage
func nox_floor_tile_storage() *C.nox_floor_tile_storage_t {
	return (*C.nox_floor_tile_storage_t)(unsafe.Pointer(floorTileStorage))
}

var (
	_ [C.sizeof_nox_floor_tile_storage_t - unsafe.Sizeof(floorTileState{})]struct{}
	_ [unsafe.Sizeof(floorTileState{}) - C.sizeof_nox_floor_tile_storage_t]struct{}
	_ [unsafe.Offsetof(C.nox_floor_tile_storage_t{}.definitions) - unsafe.Offsetof(floorTileState{}.definitions)]struct{}
	_ [unsafe.Offsetof(floorTileState{}.definitions) - unsafe.Offsetof(C.nox_floor_tile_storage_t{}.definitions)]struct{}
)
