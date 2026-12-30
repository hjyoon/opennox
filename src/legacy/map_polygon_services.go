package legacy

import (
	"strconv"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	polygonEditorNameOffset_595BCC  = 60364 // GAME.EXE 00421163 reads the active polygon name.
	polygonEditorColorOffset_595C30 = 60464 // GAME.EXE 0042118C reads the current RGB color.
	polygonEditorZoneOffset_595C4A  = 60490 // GAME.EXE 004211A7 reads the current audio zone.
)

func nextMapPolygonVertex(index uint32) *Nox_polygon_angle_data {
	for limit := uint32(legacyWords.nextMapPolygonVertexIndex_595BC4); index < limit; index++ {
		angle := mapPolygonVertexByIndex(index)
		if angle.Active != 0 {
			return angle
		}
	}
	return nil
}

func mapPolygonNext(index uint32) *mapPolygonRecord {
	for limit := uint32(worldWordStorage.nextMapPolygonIndex_595BC0); index < limit; index++ {
		polygon := mapPolygonByIndex(index)
		if polygon.Active != 0 {
			return polygon
		}
	}
	return nil
}

func setMapPolygonScriptData(polygon unsafe.Pointer, data *mapPolygonScriptNames) {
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

func mapPolygonScript(polygon unsafe.Pointer) *mapPolygonScriptNames {
	if index, ok := mapPolygonIndex(polygon); ok {
		return mapPolygonScriptData[index]
	}
	return nil
}

func SetMapPolygonVertex_420D40(x, y float32, index, originalIndex uint32) *Nox_polygon_angle_data {
	if originalIndex != 0 {
		addMapPolygonVertexRemap_420C40(uint32(index), uint32(originalIndex))
	}
	angle := mapPolygonVertexByIndex(uint32(index))
	angle.Index, angle.Active = uint32(index), 1
	angle.X, angle.Y = x, y
	if legacyUint32(index) >= legacyWords.nextMapPolygonVertexIndex_595BC4 {
		legacyWords.nextMapPolygonVertexIndex_595BC4 = legacyUint32(index) + 1
	}
	return angle
}

func remapMapPolygonVertices_421040(polygon unsafe.Pointer) {
	data := mapPolygonVertices(polygon)
	if data == nil {
		return
	}
	vertices := unsafe.Slice(data, (*mapPolygonRecord)(polygon).VertexCount)
	for i, index := range vertices {
		for p := mapPolygonVertexRemapHead_663EB8; p != nil; p = p.next {
			if uint32(index) == p.original {
				vertices[i] = p.index
				break
			}
		}
	}
}

func findUnusedMapPolygonIndex_421130() uint32 {
	limit := worldWordStorage.nextMapPolygonIndex_595BC0
	for index := uint32(1); index < uint32(limit); index++ {
		if mapPolygonByIndex(index).Active == 0 {
			return uint32(index)
		}
	}
	worldWordStorage.nextMapPolygonIndex_595BC0++
	return uint32(limit)
}

func NearestMapPolygonVertex_420E80(x, y, maxDistanceSquared float32) *Nox_polygon_angle_data {
	var best *Nox_polygon_angle_data
	for index := uint32(1); index < uint32(legacyWords.nextMapPolygonVertexIndex_595BC4); index++ {
		angle := mapPolygonVertexByIndex(index)
		if angle.Active == 0 {
			continue
		}
		dx := float32(angle.X - float32(x))
		dy := float64(float32(angle.Y - float32(y)))
		distance := dy*dy + float64(float32(dx*dx))
		if distance < float64(maxDistanceSquared) {
			maxDistanceSquared = float32(distance)
			best = angle
		}
	}
	return best
}

func resetMapPolygonFields_421160(polygon *mapPolygonRecord) {
	name := memmap.PtrT[[100]byte](0x587000, polygonEditorNameOffset_595BCC)
	alloc.StrCopy(polygon.Name[:], alloc.GoStringS(name[:]))
	polygon.Color = *memmap.PtrT[[3]byte](0x587000, polygonEditorColorOffset_595C30)
	polygon.AudioZone = memmap.Uint8(0x587000, polygonEditorZoneOffset_595C4A)
	polygon.Flags, polygon.VisitedPlayers = 0, 0
}

func newMapPolygon_421230() *mapPolygonRecord {
	index := findUnusedMapPolygonIndex_421130()
	if index >= mapPolygonCapacity {
		worldWordStorage.nextMapPolygonIndex_595BC0 = uint32(index)
		return nil
	}
	polygon := mapPolygonByIndex(index)
	raw := unsafe.Pointer(polygon)
	setMapPolygonScriptData(raw, nil)
	setMapPolygonVertices(raw, nil)
	if noxflags.HasGame(noxflags.GameMapEditor) {
		data, _ := alloc.Calloc(1, unsafe.Sizeof(mapPolygonScriptNames{}))
		if data == nil {
			return nil
		}
		setMapPolygonScriptData(raw, (*mapPolygonScriptNames)(data))
	}
	initializeMapPolygon(polygon, index)
	return polygon
}

func initializeMapPolygon(polygon *mapPolygonRecord, index uint32) {
	polygon.Index = index
	digits := strconv.AppendUint(polygon.Name[:0], uint64(index), 10)
	polygon.Name[len(digits)] = 0
	resetMapPolygonFields_421160(polygon)
	polygon.Active = 1
}

func FindMapPolygonAt_4217B0(point unsafe.Pointer, previousID int) *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(findMapPolygonAt((*[2]int32)(point), uint32(previousID), false)))
}

func FirstActiveMapPolygon_4210A0() *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(mapPolygonNext(1)))
}

func NextActiveMapPolygon_4210E0(polygon *Nox_player_polygon_check_data) *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(mapPolygonNext((*mapPolygonRecord)(unsafe.Pointer(polygon)).Index + 1)))
}

func Nox_xxx_polygonGetVertexIndicesNative(polygon *Nox_player_polygon_check_data) *uint32 {
	return mapPolygonVertices(unsafe.Pointer(polygon))
}

func Nox_xxx_polygonGetDataNative(polygon *Nox_player_polygon_check_data) unsafe.Pointer {
	return unsafe.Pointer(mapPolygonScript(unsafe.Pointer(polygon)))
}

func MapPolygonVertex_421030(index uint32) *Nox_polygon_angle_data {
	return mapPolygonVertexByIndex(index)
}

func FindScriptedPolygonAt_421F10(point unsafe.Pointer, previousID int) *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(findMapPolygonAt((*[2]int32)(point), uint32(previousID), true)))
}
