package legacy

/*
#include "game4_list_vote_native.h"
*/
import "C"

import (
	"github.com/opennox/libs/types"
	"unsafe"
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
	return (*C.nox_map_wall_list_node_504290)(unsafe.Pointer(mapStageWall(int8(x), int8(y))))
}

//export nox_xxx_cliWallGet_5042F0
func nox_xxx_cliWallGet_5042F0(x, y C.int32_t) *C.nox_map_wall_list_node_504290 {
	return (*C.nox_map_wall_list_node_504290)(unsafe.Pointer(mapStagedWallAt(int32(x), int32(y))))
}

//export sub_504330
func sub_504330(deltaX, deltaY C.int32_t) C.int32_t {
	for node := game4WallHead(); node != nil; node = node.next {
		source := node.wall
		// Both operands remain signed DWORDs before truncating division.
		x := (int32(deltaX) + 23*int32(source.x)) / 23
		y := (int32(deltaY) + 23*int32(source.y)) / 23
		wall := (*C.nox_map_wall_504290)(C.nox_server_getWallAtGrid_410580(C.int(x), C.int(y)))
		if wall != nil {
			if archiveAndMapgenStorage.merge_walls != 0 {
				wall.dir = nox_xxx_wall_42A6C0(wall.dir, source.dir)
			} else {
				wall.dir = source.dir
			}
		} else {
			wall = (*C.nox_map_wall_504290)(C.nox_xxx_wallCreateAt_410250(C.int(x), C.int(y)))
			if wall == nil {
				return 0
			}
			wall.dir = source.dir
		}
		wall.tile, wall.variation, wall.health = source.tile, source.variation, source.health
		if source.flags&0x80 != 0 {
			wall.flags |= 0x80
		}
		if wall.variation >= C.nox_xxx_mapWallMaxVariation_410DD0(C.int(wall.tile), C.int(wall.dir), 0) {
			wall.variation = 0
		}
		if wall.flags&0x04 != 0 {
			C.sub_4107A0(wall.data)
			wall.flags &^= 0x04
			wall.data = nil
		}
		if source.flags&0x04 != 0 {
			C.nox_server_wallAttachSecret(unsafe.Pointer(wall), source.data, source.field_10)
			C.nox_xxx_wallSecretBlock_410760((*C.nox_secret_wall_t)(source.data))
			source.data = nil
		}
		if source.flags&0x08 != 0 && wall.flags&0x08 == 0 {
			wall.flags |= 0x08
			C.nox_xxx_wallBreackableListAdd_410840(unsafe.Pointer(wall))
		}
		if source.flags&0x40 != 0 {
			wall.flags |= 0x40
		}
	}
	return 1
}

//export sub_5044B0
func sub_5044B0(index C.int32_t, x, y C.float) *C.nox_map_waypoint_list_node_5044B0 {
	node := mapStageWaypoint(int32(index), types.Ptf(float32(x), float32(y)))
	return (*C.nox_map_waypoint_list_node_5044B0)(unsafe.Pointer(node))
}

//export sub_504560
func sub_504560(deltaX, deltaY C.int32_t) C.int32_t {
	x, y := C.float(deltaX), C.float(deltaY)
	for node := game4WaypointHead(); node != nil; node = node.next {
		node.waypoint.pos.field_0 += x
		node.waypoint.pos.field_4 += y
		GetServer().S().Sub_579E90(asWaypointS(node.waypoint))
	}
	return 1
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
	for entry := game4Mapgen.tile_head; entry != nil; {
		next := entry.prev
		if entry.layer != nil {
			C.nox_xxx_tileFreeTile_422200(&entry.layer.subtiles)
			game4SupportFree(unsafe.Pointer(entry.layer))
		}
		game4SupportFree(unsafe.Pointer(entry))
		entry = next
	}
	game4Mapgen.tile_head = nil
}

//export nox_mapgen_free_wall_list_503F40
func nox_mapgen_free_wall_list_503F40(freePayloads C.int32_t) {
	FreeMapgenWallList503F40(freePayloads != 0)
}

//export nox_mapgen_adjust_waypoint_506260
func nox_mapgen_adjust_waypoint_506260(bounds unsafe.Pointer, position *C.float2) {
	if bounds == nil || position == nil {
		return
	}
	pos := mapAdjustStagedWaypoint((*[8]int32)(bounds), types.Ptf(float32(position.field_0), float32(position.field_4)))
	position.field_0, position.field_4 = C.float(pos.X), C.float(pos.Y)
}
