package legacy

/*
#include "game4_list_vote_native.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
)

func game4WallHead() *C.nox_map_wall_list_node_504290 {
	return game4Mapgen.wall_head
}
func game4SetWallHead(node *C.nox_map_wall_list_node_504290) {
	game4Mapgen.wall_head = node
}
func game4WaypointHead() *C.nox_map_waypoint_list_node_5044B0 {
	return game4Mapgen.waypoint_head
}
func game4SetWaypointHead(node *C.nox_map_waypoint_list_node_5044B0) {
	game4Mapgen.waypoint_head = node
}

//export sub_504290
func sub_504290(x, y C.int8_t) *C.nox_map_wall_list_node_504290 {
	return (*C.nox_map_wall_list_node_504290)(unsafe.Pointer(mapStageWall504290(int8(x), int8(y))))
}

//export nox_xxx_cliWallGet_5042F0
func nox_xxx_cliWallGet_5042F0(x, y C.int32_t) *C.nox_map_wall_list_node_504290 {
	return (*C.nox_map_wall_list_node_504290)(unsafe.Pointer(mapStagedWallAt5042F0(int32(x), int32(y))))
}

//export sub_504330
func sub_504330(deltaX, deltaY C.int32_t) C.int32_t {
	return C.int32_t(placeMapgenStagedWalls(int32(deltaX), int32(deltaY), nil))
}

//export sub_5044B0
func sub_5044B0(index C.int32_t, x, y C.float) *C.nox_map_waypoint_list_node_5044B0 {
	node := mapStageWaypoint5044B0(int32(index), types.Ptf(float32(x), float32(y)), allocateMapgenWaypoint_579E70)
	return (*C.nox_map_waypoint_list_node_5044B0)(unsafe.Pointer(node))
}

//export sub_504560
func sub_504560(deltaX, deltaY C.int32_t) C.int32_t {
	return C.int32_t(placeMapgenStagedWaypoints(int32(deltaX), int32(deltaY)))
}

//export nox_map_wall_list_value_504290
func nox_map_wall_list_value_504290(node *C.nox_map_wall_list_node_504290) *C.nox_map_wall_504290 {
	if node == nil {
		return nil
	}
	return node.wall
}

//export nox_map_waypoint_list_value_5044B0
func nox_map_waypoint_list_value_5044B0(node *C.nox_map_waypoint_list_node_5044B0) *C.nox_waypoint_t {
	if node == nil {
		return nil
	}
	return node.waypoint
}

//export nox_mapgen_free_waypoint_list_503F40
func nox_mapgen_free_waypoint_list_503F40(freePayloads C.int32_t) {
	FreeMapgenWaypointList503F40(freePayloads != 0)
}

//export nox_mapgen_free_tile_list_503F40
func nox_mapgen_free_tile_list_503F40() {
	FreeMapgenTileList503F40()
}

//export nox_mapgen_free_wall_list_503F40
func nox_mapgen_free_wall_list_503F40(freePayloads C.int32_t) {
	FreeMapgenWallList503F40(freePayloads != 0)
}

var _ [C.sizeof_float2]byte = [unsafe.Sizeof(types.Pointf{})]byte{}
var _ [4]byte = [unsafe.Offsetof(types.Pointf{}.Y)]byte{}

//export nox_mapgen_adjust_waypoint_506260
func nox_mapgen_adjust_waypoint_506260(bounds unsafe.Pointer, position *C.float2) {
	if bounds == nil || position == nil {
		return
	}
	adjustMapWaypointPosition_50651D((*ntype.MapRegionCorners)(bounds), (*types.Pointf)(unsafe.Pointer(position)))
}
