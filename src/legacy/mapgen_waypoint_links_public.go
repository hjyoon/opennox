package legacy

/*
#include "GAME4_1.h"
#include "GAME4_2.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export sub_51D0F0
func sub_51D0F0(kind C.char) C.int {
	setMapgenWaypointKind(byte(kind))
	return 1
}

//export sub_51D100
func sub_51D100(mode C.int) C.int { return C.int(setMapgenWaypointAutoLink(int32(mode))) }

//export sub_51D120
func sub_51D120(position *C.float2) *C.nox_waypoint_t {
	return asWaypointC(createMapgenWaypoint_51D120(asMapgenWaypointPoint(position)))
}

//export sub_51D1A0
func sub_51D1A0(position *C.float2) *C.nox_waypoint_t {
	return asWaypointC(findMapgenWaypoint_51D1A0(asMapgenWaypointPoint(position)))
}

//export sub_51D3F0
func sub_51D3F0(from, to *C.float2) C.int {
	return C.int(bool2int(linkMapgenWaypointPositions_51D3F0(asMapgenWaypointPoint(from), asMapgenWaypointPoint(to))))
}

//export sub_522C80
func sub_522C80(position *C.float2) *C.nox_waypoint_t {
	return asWaypointC(ensureMapgenWaypoint_522C80(asMapgenWaypointPoint(position)))
}

//export nox_mapgenWaypointLinkNative_51D300
func nox_mapgenWaypointLinkNative_51D300(from, to *C.nox_waypoint_t, kind C.uchar) C.int {
	return C.int(bool2int(appendMapgenWaypointLink_51D300(asWaypointS(from), asWaypointS(to), byte(kind))))
}

//export sub_51D2C0
func sub_51D2C0(from, to C.int) C.int {
	return sub_51D300(from, to, C.char(memmap.Uint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C)))
}

//export sub_51D300
func sub_51D300(from, to C.int, kind C.char) C.int {
	source := (*server.Waypoint)(resolveMapgenPointer(uintptr(uint32(from))))
	target := (*server.Waypoint)(resolveMapgenPointer(uintptr(uint32(to))))
	return C.int(bool2int(appendMapgenWaypointLink_51D300(source, target, byte(kind))))
}
