package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

var (
	_ = [1]struct{}{}[unsafe.Sizeof(C.nox_waypoint_t{})-unsafe.Sizeof(server.Waypoint{})]
	_ = [1]struct{}{}[unsafe.Sizeof(C.nox_waypoint_t{})-unsafe.Sizeof(nox_waypoint_t{})]
)

type nox_waypoint_t = C.nox_waypoint_t

func asWaypointS(p *nox_waypoint_t) *server.Waypoint {
	return (*server.Waypoint)(unsafe.Pointer(p))
}

func asWaypointC(p *server.Waypoint) *nox_waypoint_t {
	return (*nox_waypoint_t)(p.C())
}

//export nox_server_getWaypointById_579C40
func nox_server_getWaypointById_579C40(waypointIndex int32) *nox_waypoint_t {
	return asWaypointC(GetServer().S().WPs.ByInd(int(waypointIndex)))
}

//export nox_xxx_waypointGetList_579860
func nox_xxx_waypointGetList_579860() *nox_waypoint_t {
	return asWaypointC(GetServer().S().WPs.First())
}

//export nox_xxx_waypointNext_579870
func nox_xxx_waypointNext_579870(wp *nox_waypoint_t) *nox_waypoint_t {
	return asWaypointC(waypointNext579870(asWaypointS(wp)))
}

//export sub_5798A0
func sub_5798A0(wp *nox_waypoint_t) *nox_waypoint_t {
	return asWaypointC(asWaypointS(wp).NextPendingWaypoint_5798A0())
}

//export sub_579890
func sub_579890() *nox_waypoint_t {
	return asWaypointC(GetServer().S().WPs.FirstPendingWaypoint_579890())
}

//export nox_xxx_waypoint_579F00
func nox_xxx_waypoint_579F00(destination *C.float2, unit *nox_object_t) int32 {
	return int32(GetServer().S().SelectTeleportWaypoint_579F00((*types.Pointf)(unsafe.Pointer(destination)), asObjectS(unit)))
}

//export sub_579C80
func sub_579C80(waypointIndex uint32) *nox_waypoint_t {
	return asWaypointC(GetServer().S().WPs.FindPendingWaypointByIndex_579C80(int(waypointIndex)))
}

//export sub_579E70
func sub_579E70() *nox_waypoint_t {
	return asWaypointC(allocateMapgenWaypoint_579E70())
}

//export nox_xxx_waypointNew_5798F0
func nox_xxx_waypointNew_5798F0(x, y float32) *nox_waypoint_t {
	return asWaypointC(GetServer().S().NewWaypoint(types.Ptf(x, y)))
}

//export sub_579AD0
func sub_579AD0(x, y float32) *nox_waypoint_t {
	return asWaypointC(GetServer().S().WPs.FindWaypointNear_579AD0(types.Ptf(x, y)))
}

//export nox_xxx_waypointNewNotMap_579970
func nox_xxx_waypointNewNotMap_579970(ind_cgo int32, x, y float32) *nox_waypoint_t {
	ind := int(ind_cgo)
	return asWaypointC(GetServer().S().WPs.AllocatePendingWaypoint_579970(ind, types.Ptf(x, y)))
}

//export sub_579D20
func sub_579D20() C.int32_t {
	return C.int32_t(GetServer().S().WPs.RenumberAndLinkPendingWaypoints_579D20())
}

//export nox_xxx_waypoint_5799C0
func nox_xxx_waypoint_5799C0() {
	GetServer().S().PublishPendingWaypoints_5799C0()
}

//export sub_579E90
func sub_579E90(wp *nox_waypoint_t) {
	GetServer().S().StageWaypoint_579E90(asWaypointS(wp))
}
