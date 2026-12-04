package legacy

import (
	"strconv"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func mapAngleNext(index uint32) *Nox_polygon_angle_data {
	for limit := uint32(legacyWords.nox_xxx_polygonNextAngle_587000_60356); index < limit; index++ {
		angle := mapAngleByIndex(index)
		if angle.Active != 0 {
			return angle
		}
	}
	return nil
}

func mapPolygonNext(index uint32) *mapPolygonRecord {
	for limit := uint32(worldWordStorage.next_polygon_index); index < limit; index++ {
		polygon := mapPolygonByIndex(index)
		if polygon.Active != 0 {
			return polygon
		}
	}
	return nil
}

func setMapPolygonScriptData(polygon, data unsafe.Pointer) {
	if index, ok := mapPolygonIndex(polygon); ok {
		mapPolygonScriptData[index] = data
		(*mapPolygonRecord)(polygon).DataMarker = 0
	}
}

func setMapPolygonVertices(polygon unsafe.Pointer, vertices *uint32) {
	if index, ok := mapPolygonIndex(polygon); ok {
		mapPolygonVertexData[index] = vertices
		(*mapPolygonRecord)(polygon).VertexMarker = 0
	}
}

func mapPolygonScript(polygon unsafe.Pointer) unsafe.Pointer {
	if index, ok := mapPolygonIndex(polygon); ok {
		return mapPolygonScriptData[index]
	}
	return nil
}

func Nox_xxx_polygonSetAngle_420D40(x, y float32, index, remap uint32) *Nox_polygon_angle_data {
	if remap != 0 {
		addMapAngleRemap(uint32(index), uint32(remap))
	}
	angle := mapAngleByIndex(uint32(index))
	angle.Index, angle.Active = uint32(index), 1
	angle.X, angle.Y = x, y
	if legacyUint32(index) >= legacyWords.nox_xxx_polygonNextAngle_587000_60356 {
		legacyWords.nox_xxx_polygonNextAngle_587000_60356 = legacyUint32(index) + 1
	}
	return angle
}

func remapMapPolygonVertices(polygon unsafe.Pointer) {
	data := mapPolygonVertices(polygon)
	if data == nil {
		return
	}
	vertices := unsafe.Slice(data, (*mapPolygonRecord)(polygon).VertexCount)
	for i, index := range vertices {
		for p := mapAngleRemapHead; p != nil; p = p.next {
			if uint32(index) == p.original {
				vertices[i] = p.index
				break
			}
		}
	}
}

func nextUnusedMapPolygon() uint32 {
	limit := worldWordStorage.next_polygon_index
	for index := uint32(1); index < uint32(limit); index++ {
		if mapPolygonByIndex(index).Active == 0 {
			return uint32(index)
		}
	}
	worldWordStorage.next_polygon_index++
	return uint32(limit)
}

func Sub_420E80(x, y, limit float32) *Nox_polygon_angle_data {
	var best *Nox_polygon_angle_data
	for index := uint32(1); index < uint32(legacyWords.nox_xxx_polygonNextAngle_587000_60356); index++ {
		angle := mapAngleByIndex(index)
		if angle.Active == 0 {
			continue
		}
		dx := float32(angle.X - float32(x))
		dy := float64(float32(angle.Y - float32(y)))
		distance := dy*dy + float64(float32(dx*dx))
		if distance < float64(limit) {
			limit = float32(distance)
			best = angle
		}
	}
	return best
}

func mapPolygonDefaultFields(polygon *mapPolygonRecord) {
	name := memmap.PtrT[[100]byte](0x587000, 60364)
	alloc.StrCopy(polygon.Name[:], alloc.GoStringS(name[:]))
	polygon.Color = *memmap.PtrT[[3]byte](0x587000, 60464)
	polygon.AudioZone = memmap.Uint8(0x587000, 60490)
	polygon.Flags, polygon.Visited = 0, 0
}

func newMapPolygon() *mapPolygonRecord {
	index := nextUnusedMapPolygon()
	if index >= mapPolygonCapacity {
		worldWordStorage.next_polygon_index = uint32(index)
		return nil
	}
	polygon := mapPolygonByIndex(index)
	raw := unsafe.Pointer(polygon)
	setMapPolygonScriptData(raw, nil)
	setMapPolygonVertices(raw, nil)
	if noxflags.HasGame(noxflags.GameFlag22) {
		data, _ := alloc.Calloc(1, 256)
		if data == nil {
			return nil
		}
		setMapPolygonScriptData(raw, data)
	}
	polygon.Index = index
	digits := strconv.AppendUint(polygon.Name[:0], uint64(index), 10)
	polygon.Name[len(digits)] = 0
	mapPolygonDefaultFields(polygon)
	polygon.Active = 1
	return polygon
}

func Nox_xxx_polygonIsPlayerInPolygon_4217B0(a1 unsafe.Pointer, a2 int) *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(findMapPolygonAt((*[2]int32)(a1), uint32(a2), false)))
}

func Nox_xxx_polygonGetNext_4210A0() *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(mapPolygonNext(1)))
}

func Sub_4210E0(polygon *Nox_player_polygon_check_data) *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(mapPolygonNext((*mapPolygonRecord)(unsafe.Pointer(polygon)).Index + 1)))
}

func Nox_xxx_polygonGetVertexIndicesNative(polygon *Nox_player_polygon_check_data) *uint32 {
	return mapPolygonVertices(unsafe.Pointer(polygon))
}

func Nox_xxx_polygonGetDataNative(polygon *Nox_player_polygon_check_data) unsafe.Pointer {
	return mapPolygonScript(unsafe.Pointer(polygon))
}

func Nox_xxx_polygonGetAngle_421030(index uint32) *Nox_polygon_angle_data {
	return mapAngleByIndex(index)
}

func FindScriptedPolygonAt_421F10(point unsafe.Pointer, previousID int) *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(findMapPolygonAt((*[2]int32)(point), uint32(previousID), true)))
}
