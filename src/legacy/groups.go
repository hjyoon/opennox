package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_server_getFirstMapGroup_57C080
func nox_server_getFirstMapGroup_57C080() unsafe.Pointer {
	return GetServer().S().MapGroups.GetFirstMapGroup().C()
}

//export nox_server_getNextMapGroup_57C090
func nox_server_getNextMapGroup_57C090(group unsafe.Pointer) unsafe.Pointer {
	return mapGroupNext57C090((*server.MapGroup)(group)).C()
}

func mapGroupNext57C090(group *server.MapGroup) *server.MapGroup {
	if group == nil {
		return nil
	}
	return group.Next()
}

//export nox_server_scriptGetGroup_57C0A0
func nox_server_scriptGetGroup_57C0A0(groupIndex int32) unsafe.Pointer {
	return GetServer().S().MapGroups.GroupByIndex_57C0A0(int(groupIndex)).C()
}

//export sub_504600
func sub_504600(name *C.char, ind uint32, typ uint8) {
	GetServer().S().MapGroups.StageMapGroup_504600(GoString(name), ind, typ)
}

//export sub_57C130
func sub_57C130(d *uint32, ind uint32) int32 {
	var arg []uint32
	if d != nil {
		arg = unsafe.Slice(d, 2)
	}
	return GetServer().S().MapGroups.AddMapGroupItem_57C130(arg, ind)
}

//export sub_5046A0
func sub_5046A0(d *uint32, ind uint32) int32 {
	var arg []uint32
	if d != nil {
		arg = unsafe.Slice(d, 2)
	}
	return int32(GetServer().S().MapGroups.AddStagedMapGroupItem_5046A0(arg, ind))
}

//export sub_4CFFE0
func sub_4CFFE0(sid_cgo int32) *nox_object_t {
	sid := int(sid_cgo)
	return asObjectC(GetServer().S().Objs.PendingByScriptID(sid))
}

//export sub_579C60
func sub_579C60(id uint32) *nox_waypoint_t {
	return asWaypointC(GetServer().S().WPs.PendingByOriginalIndex(id))
}

//export nox_server_mapLoadAddGroup_57C0C0
func nox_server_mapLoadAddGroup_57C0C0(name *C.char, ind uint32, typ byte) int32 {
	return GetServer().S().MapGroups.MapLoadAddGroup57C0C0(GoString(name), ind, typ)
}

//export sub_504720
func sub_504720(deltaX, deltaY uint32) int32 {
	return GetServer().PublishStagedMapGroups_504720(deltaX, deltaY)
}
