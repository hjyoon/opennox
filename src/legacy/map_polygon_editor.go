package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	polygonDraftVerticesOffset_656EB8 = 534820 // GAME.EXE 00420E35 appends a draft vertex index.
	polygonDraftCapacity              = (mapPolygonVertexTableOffset_6572B8 - polygonDraftVerticesOffset_656EB8) / 4
)

func findUnusedMapPolygonVertexIndex_420D10() uint32 {
	limit := legacyWords.nextMapPolygonVertexIndex_595BC4
	for index := uint32(1); index < uint32(limit); index++ {
		if mapPolygonVertexByIndex(index).Active == 0 {
			return index
		}
	}
	legacyWords.nextMapPolygonVertexIndex_595BC4++
	return uint32(limit)
}

func appendMapPolygonDraftVertex_420DA0(x, y float32) *uint32 {
	count := memmap.PtrUint16(0x5D4594, polygonDraftVertexCountOffset_663EBC)
	if *count >= polygonDraftCapacity {
		return nil
	}
	if noxflags.HasGame(noxflags.GameMapEditor) {
		if existing := NearestMapPolygonVertex_420E80(x, y, 900); existing != nil {
			if !mapPolygonDraftContainsVertex_421B40(&existing.Index) {
				*memmap.PtrUint32(0x5D4594, polygonDraftVerticesOffset_656EB8+4*uintptr(*count)) = existing.Index
				*count++
			}
			return nil
		}
		point := [2]int32{server.X87TruncateSignedDWORD419A70(x), server.X87TruncateSignedDWORD419A70(y)}
		if findMapPolygonAt(&point, 0, false) != nil {
			return nil
		}
	}
	index := findUnusedMapPolygonVertexIndex_420D10()
	if int32(index) >= mapPolygonVertexCapacity {
		legacyWords.nextMapPolygonVertexIndex_595BC4 = legacyUint32(index)
		return nil
	}
	vertex := SetMapPolygonVertex_420D40(x, y, index, 0)
	*memmap.PtrUint32(0x5D4594, polygonDraftVerticesOffset_656EB8+4*uintptr(*count)) = vertex.Index
	*count++
	return &vertex.Index
}

func loadMapPolygonEditorFields_4211D0(polygon *mapPolygonRecord) {
	name := memmap.PtrT[[100]byte](0x587000, polygonEditorNameOffset_595BCC)
	alloc.StrCopy(name[:], alloc.GoStringS(polygon.Name[:]))
	*memmap.PtrT[[3]byte](0x587000, polygonEditorColorOffset_595C30) = polygon.Color
	*memmap.PtrUint8(0x587000, polygonEditorZoneOffset_595C4A) = polygon.AudioZone
	polygon.Flags, polygon.VisitedPlayers = 0, 0
}

func commitMapPolygonDraft_4214D0() {
	count := memmap.PtrUint16(0x5D4594, polygonDraftVertexCountOffset_663EBC)
	if *count < 3 || *count > polygonDraftCapacity {
		return
	}
	vertices := memmap.PtrT[[polygonDraftCapacity]uint32](0x5D4594, polygonDraftVerticesOffset_656EB8)
	bounds, err := (mapPolygonTable{}).bounds(vertices[:*count])
	if err != nil {
		return
	}
	data, release := alloc.Calloc(int(*count), 4)
	if data == nil {
		return
	}
	polygon := newMapPolygon_421230()
	if polygon == nil {
		release()
		return
	}
	setMapPolygonVertices(unsafe.Pointer(polygon), (*uint32)(data))
	copy(unsafe.Slice((*uint32)(data), *count), vertices[:*count])
	polygon.VertexCount, polygon.Bounds = *count, bounds
	*count = 0
}

func mapPolygonDraftContainsVertex_421B40(index *uint32) bool {
	count := memmap.Uint16(0x5D4594, polygonDraftVertexCountOffset_663EBC)
	for i := range count {
		if memmap.Uint32(0x5D4594, polygonDraftVerticesOffset_656EB8+4*uintptr(i)) == *index {
			return true
		}
	}
	return false
}
