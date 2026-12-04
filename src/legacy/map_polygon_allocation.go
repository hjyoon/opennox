package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type mapPolygonVertexRemap struct {
	index, original uint32
	next            *mapPolygonVertexRemap
}

// GAME.EXE 00420C64 prepends a saved vertex index mapping to this list.
var mapPolygonVertexRemapHead_663EB8 *mapPolygonVertexRemap

func addMapPolygonVertexRemap_420C40(index, original uint32) *mapPolygonVertexRemap {
	ptr, _ := alloc.Calloc(1, unsafe.Sizeof(mapPolygonVertexRemap{}))
	if ptr == nil {
		return nil
	}
	p := (*mapPolygonVertexRemap)(ptr)
	*p = mapPolygonVertexRemap{index: index, original: original, next: mapPolygonVertexRemapHead_663EB8}
	mapPolygonVertexRemapHead_663EB8 = p
	return p
}

func clearMapPolygonVertexRemaps_420C70() *mapPolygonVertexRemap {
	head := mapPolygonVertexRemapHead_663EB8
	for p := head; p != nil; {
		next := p.next
		alloc.Free(p)
		p = next
	}
	mapPolygonVertexRemapHead_663EB8 = nil
	return head
}
