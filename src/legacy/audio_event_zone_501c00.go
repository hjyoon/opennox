package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	audioEventZoneUninitializedPolygon501C00  = uint32(0xDEADFACE)
	audioEventZonePolygonCount501C00          = uint32(255)
	audioEventZonePolygonRecordSize501C00     = uintptr(140)
	audioEventZonePolygonRecordsOffset_65B2B8 = uintptr(552228)
)

func audioEventZoneRuntime501C00() server.AudioEventZoneRuntime501C00 {
	return server.AudioEventZoneRuntime501C00{
		PolygonByID: func(id uint32) unsafe.Pointer {
			if id == audioEventZoneUninitializedPolygon501C00 || id >= audioEventZonePolygonCount501C00 {
				return nil
			}
			return memmap.PtrOff(
				0x5D4594,
				audioEventZonePolygonRecordsOffset_65B2B8+audioEventZonePolygonRecordSize501C00*uintptr(id),
			)
		},
		PolygonAtPoint: func(point [2]int32, previous uint32) unsafe.Pointer {
			return unsafe.Pointer(FindMapPolygonAt_4217B0(
				unsafe.Pointer(&point[0]),
				int(int32(previous)),
			))
		},
		PolygonZone: func(polygon unsafe.Pointer) uint8 {
			return uint8((*Nox_player_polygon_check_data)(polygon).Words[MapPolygonVertexCountAndZoneWord] >> MapPolygonAudioZoneShift)
		},
	}
}

var audioEventZoneCall501C00 = func(position *types.Pointf, object *server.Object) uint8 {
	return GetServer().S().AudioEventZone501C00(position, object, audioEventZoneRuntime501C00())
}

func AudioEventZoneAt_501C00(position types.Pointf, object *server.Object) int {
	return int(audioEventZoneCall501C00(&position, object))
}
