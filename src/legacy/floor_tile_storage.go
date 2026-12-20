package legacy

/*
#include "floor_tile_storage.h"
*/
import "C"

import (
	"unsafe"
)

var floorEditState = (*C.nox_floor_edit_state_t)(unsafe.Pointer(floorEditorState))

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

const (
	worldUpperFloorFieldsOffset = unsafe.Offsetof(worldTileCell411160{}.upper)
	worldLowerFloorFieldsOffset = unsafe.Offsetof(worldTileCell411160{}.lower)
)

var (
	_ [unsafe.Sizeof(floorEditStorage{})]byte                                            = [C.sizeof_nox_floor_edit_state_t]byte{}
	_ [unsafe.Sizeof(mapStagedFloorTile{})]byte                                          = [C.sizeof_nox_tile_coord_entry_t]byte{}
	_ [unsafe.Sizeof(mapStagedFloorLayer{})]byte                                         = [C.sizeof_nox_tile_layer_t]byte{}
	_ [unsafe.Sizeof(tileListNativeNode411350{})]byte                                    = [C.sizeof_nox_tile_list_node_t]byte{}
	_ [unsafe.Sizeof(worldTileCell411160{})]byte                                         = [C.sizeof_obj_5D4594_2650668_t]byte{}
	_ [unsafe.Offsetof(mapStagedFloorTile{}.next)]byte                                   = [unsafe.Offsetof(C.nox_tile_coord_entry_t{}.next)]byte{}
	_ [unsafe.Offsetof(worldTileCell411160{}.UpperEdges)]byte                            = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_5)]byte{}
	_ [unsafe.Offsetof(worldTileCell411160{}.LowerEdges)]byte                            = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_10)]byte{}
	_ [unsafe.Offsetof(mapStagedFloorLayer{}.subtiles)]byte                              = [unsafe.Offsetof(C.nox_tile_layer_t{}.subtiles)]byte{}
	_ [worldUpperFloorFieldsOffset + unsafe.Offsetof(floorTileFields{}.tileIndex)]byte   = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_1)]byte{}
	_ [worldUpperFloorFieldsOffset + unsafe.Offsetof(floorTileFields{}.tileVariant)]byte = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_2)]byte{}
	_ [worldUpperFloorFieldsOffset + unsafe.Offsetof(floorTileFields{}.edgeIndex)]byte   = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_3)]byte{}
	_ [worldUpperFloorFieldsOffset + unsafe.Offsetof(floorTileFields{}.edgeVariant)]byte = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_4)]byte{}
	_ [worldLowerFloorFieldsOffset + unsafe.Offsetof(floorTileFields{}.tileIndex)]byte   = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_6)]byte{}
	_ [worldLowerFloorFieldsOffset + unsafe.Offsetof(floorTileFields{}.tileVariant)]byte = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_7)]byte{}
	_ [worldLowerFloorFieldsOffset + unsafe.Offsetof(floorTileFields{}.edgeIndex)]byte   = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_8)]byte{}
	_ [worldLowerFloorFieldsOffset + unsafe.Offsetof(floorTileFields{}.edgeVariant)]byte = [unsafe.Offsetof(C.obj_5D4594_2650668_t{}.field_9)]byte{}
)
