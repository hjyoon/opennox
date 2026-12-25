package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func AudioEventZoneRuntimeInWorld_501C00(world *server.Server) server.AudioEventZoneRuntime501C00 {
	polygons := mapPolygonsInWorld(world)
	return server.AudioEventZoneRuntime501C00{
		PolygonByID: func(id uint32) unsafe.Pointer {
			if id >= mapPolygonCapacity {
				return nil
			}
			return unsafe.Pointer(polygons.record(id))
		},
		PolygonAtPoint: func(point [2]int32, previous uint32) unsafe.Pointer {
			return unsafe.Pointer(polygons.findAt(&point, previous, false))
		},
		PolygonZone: func(polygon unsafe.Pointer) uint8 {
			return (*mapPolygonRecord)(polygon).AudioZone
		},
	}
}

var audioEventZoneCall501C00 = func(position *types.Pointf, object *server.Object) uint8 {
	world := GetServer().S()
	return world.AudioEventZone501C00(position, object, AudioEventZoneRuntimeInWorld_501C00(world))
}

func AudioEventZoneAt_501C00(position types.Pointf, object *server.Object) int {
	return int(audioEventZoneCall501C00(&position, object))
}
