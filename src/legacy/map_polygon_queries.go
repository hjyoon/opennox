package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func (t mapPolygonTable) visitEdges(polygon *mapPolygonRecord, index uint32, visit func(*[4]int32) bool) bool {
	if polygon == nil || polygon.VertexCount == 0 {
		return false
	}
	vertices := t.vertexIndices(polygon, index)
	if len(vertices) < int(polygon.VertexCount) {
		return false
	}
	vertices = vertices[:polygon.VertexCount]
	coords := func(i int) (int32, int32) {
		a := t.vertex(vertices[i])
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
	return (mapPolygonTable{}).containsPoint(point, polygon, 0)
}

func (t mapPolygonTable) containsPoint(point *[2]int32, polygon *mapPolygonRecord, index uint32) bool {
	if polygon == nil {
		return false
	}
	var raySequence *uint32
	if t.state == nil {
		raySequence = memmap.PtrUint32(0x5D4594, mapPolygonRaySequenceOffset_663EC4)
	} else {
		raySequence = &t.state.RaySequence
	}
	ray := [4]int32{point[0], point[1], int32((*raySequence & 2) * 0xb80)}
	*raySequence++
	ray[3] = int32((*raySequence & 2) * 0xb80)
	inside := false
	t.visitEdges(polygon, index, func(edge *[4]int32) bool {
		if mapSegmentsIntersect(&ray, edge) {
			inside = !inside
		}
		return false
	})
	return inside
}

func mapPolygonNearPoint_421880(point *[2]int32, polygon *mapPolygonRecord, radius float32) bool {
	return (mapPolygonTable{}).nearPoint(point, polygon, 0, radius)
}

func (t mapPolygonTable) nearPoint(point *[2]int32, polygon *mapPolygonRecord, index uint32, radius float32) bool {
	return t.visitEdges(polygon, index, func(edge *[4]int32) bool {
		return projectMapPointOntoSegment_427DF0(point, edge, radius)
	})
}

func (t mapPolygonTable) find(previous uint32, accepts func(*mapPolygonRecord, uint32) bool) *mapPolygonRecord {
	if previous != 0 && previous != 0xdeadface {
		polygon := t.record(previous)
		if polygon != nil && polygon.Active != 0 && accepts(polygon, previous) {
			return polygon
		}
	}
	for index := uint32(1); index < t.recordLimit(); index++ {
		polygon := t.record(index)
		if polygon.Active != 0 && polygon.Index != previous && accepts(polygon, index) {
			return polygon
		}
	}
	return nil
}

func findMapPolygonAt(point *[2]int32, previous uint32, withHandlers bool) *mapPolygonRecord {
	return (mapPolygonTable{}).findAt(point, previous, withHandlers)
}

func (t mapPolygonTable) findAt(point *[2]int32, previous uint32, withHandlers bool) *mapPolygonRecord {
	return t.find(previous, func(polygon *mapPolygonRecord, index uint32) bool {
		if withHandlers && polygon.Handlers[0].Func == -1 && polygon.Handlers[1].Func == -1 {
			return false
		}
		if point[0] < polygon.Bounds[0] || point[0] > polygon.Bounds[2] ||
			point[1] < polygon.Bounds[1] || point[1] > polygon.Bounds[3] {
			return false
		}
		return t.containsPoint(point, polygon, index)
	})
}

func findMapPolygonNearPoint_421990(point *[2]int32, radius float32, previous uint32) *mapPolygonRecord {
	return (mapPolygonTable{}).findNear(point, radius, previous)
}

func (t mapPolygonTable) findNear(point *[2]int32, radius float32, previous uint32) *mapPolygonRecord {
	return t.find(previous, func(polygon *mapPolygonRecord, index uint32) bool {
		return t.nearPoint(point, polygon, index, radius)
	})
}
