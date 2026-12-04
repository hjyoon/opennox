package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func mapPolygonVisitEdges(polygon *mapPolygonRecord, visit func(*[4]int32) bool) bool {
	data := mapPolygonVertices(unsafe.Pointer(polygon))
	if data == nil || polygon.VertexCount == 0 {
		return false
	}
	vertices := unsafe.Slice(data, polygon.VertexCount)
	coords := func(i int) (int32, int32) {
		a := mapPolygonVertexByIndex(uint32(vertices[i]))
		return server.X87TruncateSignedDWORD419A70(a.X),
			server.X87TruncateSignedDWORD419A70(a.Y)
	}
	var edge [4]int32
	edge[0], edge[1] = coords(0)
	for i := 1; i <= len(vertices); i++ {
		x, y := coords(i % len(vertices))
		if i&1 != 0 {
			edge[2], edge[3] = x, y
		} else {
			edge[0], edge[1] = x, y
		}
		if visit(&edge) {
			return true
		}
	}
	return false
}

// GAME.EXE 0042169F advances the sequence used to vary the point-in-polygon ray.
const mapPolygonRaySequenceOffset_663EC4 = 588080

func mapPolygonContainsPoint(point *[2]int32, polygon *mapPolygonRecord) bool {
	if polygon == nil {
		return false
	}
	raySequence := memmap.PtrUint32(0x5D4594, mapPolygonRaySequenceOffset_663EC4)
	ray := [4]int32{point[0], point[1], int32((*raySequence & 2) * 0xb80)}
	*raySequence++
	ray[3] = int32((*raySequence & 2) * 0xb80)
	inside := false
	mapPolygonVisitEdges(polygon, func(edge *[4]int32) bool {
		if mapSegmentsIntersect(&ray, edge) {
			inside = !inside
		}
		return false
	})
	return inside
}

func mapPolygonNearPoint(point *[2]int32, polygon *mapPolygonRecord, radius float32) bool {
	return mapPolygonVisitEdges(polygon, func(edge *[4]int32) bool {
		return projectMapPointOntoSegment(point, edge, radius)
	})
}

func findMapPolygon(previous uint32, accepts func(*mapPolygonRecord) bool) *mapPolygonRecord {
	if previous != 0 && previous != 0xdeadface {
		polygon := mapPolygonByIndex(previous)
		if polygon.Active != 0 && accepts(polygon) {
			return polygon
		}
	}
	for index := uint32(1); index < uint32(worldWordStorage.nextMapPolygonIndex_595BC0); index++ {
		polygon := mapPolygonByIndex(index)
		if polygon.Active != 0 && polygon.Index != previous && accepts(polygon) {
			return polygon
		}
	}
	return nil
}

func findMapPolygonAt(point *[2]int32, previous uint32, withHandlers bool) *mapPolygonRecord {
	return findMapPolygon(previous, func(polygon *mapPolygonRecord) bool {
		if withHandlers && polygon.Handlers[0].Func == -1 && polygon.Handlers[1].Func == -1 {
			return false
		}
		if point[0] < polygon.Bounds[0] || point[0] > polygon.Bounds[2] ||
			point[1] < polygon.Bounds[1] || point[1] > polygon.Bounds[3] {
			return false
		}
		return mapPolygonContainsPoint(point, polygon)
	})
}

func findMapPolygonNearPoint(point *[2]int32, radius float32, previous uint32) *mapPolygonRecord {
	return findMapPolygon(previous, func(polygon *mapPolygonRecord) bool {
		return mapPolygonNearPoint(point, polygon, radius)
	})
}
