package legacy

// #include "game4_mapgen_state.h"
import "C"

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// The archive and list addresses are also used by native callers.
var game4Mapgen = (*C.nox_game4_mapgen_state)(unsafe.Pointer(mapStaging))

//export nox_game4_mapgen_storage
func nox_game4_mapgen_storage() *C.nox_game4_mapgen_state {
	return game4Mapgen
}

// Check the sizes and pointer slot offsets at build time on every cgo target.
var (
	_ [unsafe.Sizeof(mapStagingState{})]byte                = [C.sizeof_nox_game4_mapgen_state]byte{}
	_ [unsafe.Sizeof(mapStagedObject{})]byte                = [C.sizeof_nox_map_object_list_node_5048A0]byte{}
	_ [unsafe.Sizeof(mapStagedWall{})]byte                  = [C.sizeof_nox_map_wall_list_node_504290]byte{}
	_ [unsafe.Sizeof(mapStagedWaypoint{})]byte              = [C.sizeof_nox_map_waypoint_list_node_5044B0]byte{}
	_ [unsafe.Sizeof(server.Wall{})]byte                    = [C.sizeof_nox_map_wall_504290]byte{}
	_ [unsafe.Offsetof(mapStagingState{}.archivePath)]byte  = [unsafe.Offsetof(C.nox_game4_mapgen_state{}.archive_path)]byte{}
	_ [unsafe.Offsetof(mapStagingState{}.stagingPath)]byte  = [unsafe.Offsetof(C.nox_game4_mapgen_state{}.staging_path)]byte{}
	_ [unsafe.Offsetof(mapStagingState{}.objectHead)]byte   = [unsafe.Offsetof(C.nox_game4_mapgen_state{}.object_head)]byte{}
	_ [unsafe.Offsetof(mapStagingState{}.wallHead)]byte     = [unsafe.Offsetof(C.nox_game4_mapgen_state{}.wall_head)]byte{}
	_ [unsafe.Offsetof(mapStagingState{}.waypointHead)]byte = [unsafe.Offsetof(C.nox_game4_mapgen_state{}.waypoint_head)]byte{}
	_ [unsafe.Offsetof(mapStagingState{}.tileHead)]byte     = [unsafe.Offsetof(C.nox_game4_mapgen_state{}.tile_head)]byte{}
)
