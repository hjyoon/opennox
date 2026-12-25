package legacy

import (
	"image"
	"math"
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Observer handling is checked by the caller before any production helper.
// The service calls share the implementations used by the C entry points.
func wallAttachNativeServiceDefault410390(world *server.Server, site uint32, args []wallAttachNativeArg410390) wallAttachNativeReply410390 {
	defer func() { runtime.KeepAlive(args) }()
	switch site {
	case 0x4103a0, 0x4103b0:
		if world == nil {
			world = GetServer().S()
		}
		grid := image.Pt(int(int32(args[0].Word)), int(int32(args[1].Word)))
		if site == 0x4103a0 {
			return wallAttachNativeReply410390{Pointer: world.Walls.GetWallAtGridIncludingDoors_4105E0(grid).C()}
		}
		return wallAttachNativeReply410390{Pointer: world.Walls.CreateAtGrid(grid).C()}
	case 0x4103e3:
		return wallAttachNativeReply410390{Pointer: unsafe.Pointer(mapPolygonsInWorld(world).findAt((*[2]int32)(args[0].Pointer), args[1].Word, false))}
	case 0x4103fa:
		return wallAttachNativeReply410390{Pointer: unsafe.Pointer(mapPolygonsInWorld(world).findNear((*[2]int32)(args[0].Pointer), math.Float32frombits(args[1].Word), args[2].Word))}
	default:
		panic("unknown wall-attach410390 service site")
	}
}
