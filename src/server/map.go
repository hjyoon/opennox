package server

import (
	"image"
	"math"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const MapSize = WallGridSize * common.GridStep

type MapTraceFlags byte

func (f MapTraceFlags) Has(f2 MapTraceFlags) bool {
	return f&f2 != 0
}

const (
	MapTraceIncludeDoors                MapTraceFlags = 0x01 // GAME.EXE 0057CA3E enables doors and 0057CA66 selects the door-aware lookup.
	MapTraceIgnoreWindows               MapTraceFlags = 0x04 // GAME.EXE 0057CA2B clears the window bit in the direction query.
	MapTraceIgnoreNearbyWindows         MapTraceFlags = 0x08 // GAME.EXE 0057CA24 ignores windows within 60 world pixels of the start.
	MapTraceSightBlockingWallsOnly      MapTraceFlags = 0x40 // GAME.EXE 0057CAB9 requires the sight-blocking wall definition bit.
	MapTraceIgnoreTouchActivatedSecrets MapTraceFlags = 0x80 // GAME.EXE 0057CA7D checks whether the secret wall opens on touch.
)

const (
	// GAME.EXE 00535250 passes bits 1, 4 and 5 through to 0057C9A0.
	// The per-cell trace ignores these three bits.
	MapTraceFlag2 = MapTraceFlags(0x02)
	MapTraceFlag5 = MapTraceFlags(0x10)
	MapTraceFlag6 = MapTraceFlags(0x20)

	// Deprecated: Use MapTraceIncludeDoors.
	MapTraceFlag1 = MapTraceIncludeDoors
	// Deprecated: Use MapTraceIgnoreWindows.
	MapTraceFlag3 = MapTraceIgnoreWindows
	// Deprecated: Use MapTraceIgnoreNearbyWindows.
	MapTraceFlag4 = MapTraceIgnoreNearbyWindows
	// Deprecated: Use MapTraceSightBlockingWallsOnly.
	MapTraceFlag7 = MapTraceSightBlockingWallsOnly
	// Deprecated: Use MapTraceIgnoreTouchActivatedSecrets.
	MapTraceFlag8 = MapTraceIgnoreTouchActivatedSecrets
)

type mapIndexBucket struct {
	PositionNodes            *ObjectIndex // PE32 +0x00. 0051795A updates the head for objects positioned in this cell.
	OverlapNodes             *ObjectIndex // PE32 +0x04. 0051791A updates the head for objects overlapping this cell.
	Waypoints                *Waypoint
	WaypointSearchGeneration uint32 // PE32 +0x0C. 005185E7 reads the visit stamp of this spatial bucket.
}

// GAME.EXE 00517C18 allows an outer rectangle query and one nested query.
const maxRectQueryDepth = 2

type serverMap struct {
	Debug serverMapDebug

	indexSize   int
	bucketByPos [][]mapIndexBucket
	objectIndex map[*Object]*objectIndexState

	rectQueryDepthIndex  int                       // PE32 0x5C3D54. Depth index stored at 00517C39.
	rectQueryGenerations [maxRectQueryDepth]uint32 // PE32 0x81B1A8. Current generation stored at 00517C3F.
}

// objectIndexState stores the PE32 object index records at native pointer width.
type objectIndexState struct {
	PositionNode ObjectIndex    // Object PE32 +0x100. 0051787D passes this node to the unlinker.
	OverlapNodes [4]ObjectIndex // Object PE32 +0x110. 005178A3 loads the first overlap node.
	OverlapCount uint32         // Object PE32 +0x150. 005178C5 clears the original byte count.
}

func (s *serverMap) Init() {
	s.rectQueryDepthIndex = -1
	s.indexSize = 70
	s.bucketByPos = make([][]mapIndexBucket, s.indexSize)
	s.objectIndex = make(map[*Object]*objectIndexState)
	for i := range s.bucketByPos {
		s.bucketByPos[i] = make([]mapIndexBucket, s.indexSize)
	}
}

func (s *serverMap) Free() {
	s.bucketByPos = nil
	s.objectIndex = nil
}

func (s *serverMap) Center() types.Pointf {
	return types.Pointf{X: MapSize / 2, Y: MapSize / 2}
}

// GAME.EXE 00517780 (PE32 offset 0x117780) links a new position or overlap node.
func (s *serverMap) linkObjectIndexNode_517780(isOverlapNode bool, cell image.Point, indexedObject *Object) {
	if cell.X < 0 || cell.Y < 0 || cell.X >= s.indexSize || cell.Y >= s.indexSize { // see #403
		return
	}
	state := s.indexState(indexedObject)
	bucket := &s.bucketByPos[cell.X][cell.Y]
	newNode := &state.PositionNode
	listHead := &bucket.PositionNodes
	if isOverlapNode {
		if state.OverlapCount >= uint32(len(state.OverlapNodes)) {
			return
		}
		newNode = &state.OverlapNodes[state.OverlapCount]
		state.OverlapCount++
		listHead = &bucket.OverlapNodes
	}
	*newNode = ObjectIndex{
		X:      uint16(cell.X),
		Y:      uint16(cell.Y),
		Object: indexedObject,
	}
	newNode.Next = *listHead
	if previousHead := *listHead; previousHead != nil {
		previousHead.Prev = newNode
	}
	*listHead = newNode
}

func (s *serverMap) indexState(obj *Object) *objectIndexState {
	state := s.objectIndex[obj]
	if state == nil {
		state = new(objectIndexState)
		s.objectIndex[obj] = state
	}
	return state
}

func (s *serverMap) releaseIndexState(obj *Object) {
	if s.objectIndex == nil { // map teardown already discarded all sidecars
		return
	}
	s.RemoveObjectFromIndex(obj)
	delete(s.objectIndex, obj)
}

type DebugObjectIndex struct {
	Pos image.Point
	Obj *Object
}

type DebugMapIndex struct {
	List  []DebugObjectIndex
	Parts []DebugObjectIndex
}

func (s *serverMap) DebugIndex() map[image.Point]DebugMapIndex {
	m := make(map[image.Point]DebugMapIndex)
	for x := 0; x < len(s.bucketByPos); x++ {
		for y := 0; y < len(s.bucketByPos[x]); y++ {
			b := s.bucketByPos[x][y]
			if b.PositionNodes == nil && b.OverlapNodes == nil {
				continue
			}
			var d DebugMapIndex
			for it := b.PositionNodes; it != nil; it = it.Next {
				d.List = append(d.List, DebugObjectIndex{
					Pos: image.Point{X: int(it.X), Y: int(it.Y)},
					Obj: it.Object,
				})
			}
			for it := b.OverlapNodes; it != nil; it = it.Next {
				d.Parts = append(d.Parts, DebugObjectIndex{
					Pos: image.Point{X: int(it.X), Y: int(it.Y)},
					Obj: it.Object,
				})
			}
			m[image.Point{X: x, Y: y}] = d
		}
	}
	return m
}

// GAME.EXE 005178E0 (PE32 offset 0x1178E0) removes a position or overlap node.
func (s *serverMap) unlinkObjectIndexNode_5178E0(isOverlapNode bool, node *ObjectIndex) {
	if previousNode := node.Prev; previousNode != nil {
		previousNode.Next = node.Next
	} else {
		bucket := &s.bucketByPos[node.X][node.Y]
		if isOverlapNode {
			bucket.OverlapNodes = node.Next
		} else {
			bucket.PositionNodes = node.Next
		}
	}
	if nextNode := node.Next; nextNode != nil {
		nextNode.Prev = node.Prev
	}
}

// RemoveObjectFromIndex unlinks the object's nodes at GAME.EXE 00517870 (PE32 offset 0x117870).
func (s *serverMap) RemoveObjectFromIndex(indexedObject *Object) {
	if !indexedObject.Flags().Has(object.FlagPartitioned) {
		return
	}
	state := s.objectIndex[indexedObject]
	if state == nil {
		panic("partitioned object has no native map index state")
	}
	s.unlinkObjectIndexNode_5178E0(false, &state.PositionNode)
	if !indexedObject.Class().Has(object.ClassMissile) {
		for nodeIndex := range state.OverlapNodes[:state.OverlapCount] {
			s.unlinkObjectIndexNode_5178E0(true, &state.OverlapNodes[nodeIndex])
		}
		state.OverlapCount = 0
	}
	indexedObject.ObjFlags &^= object.FlagPartitioned
}

func (s *serverMap) RegisterWaypointInMap_5179B0(wp *Waypoint) {
	if wp.Flags&WaypointFlagInMapIndex != 0 {
		return
	}
	pos := wp.Pos()
	x := RoundCoord(pos.X)
	y := RoundCoord(pos.Y)
	wp.BucketColumn = uint16(int16(x))
	wp.BucketRow = uint16(int16(y))
	wp.Flags |= WaypointFlagInMapIndex
	wp.BucketPrev = nil
	wp2 := s.bucketByPos[x][y].Waypoints
	if wp2 != nil {
		wp2.BucketPrev = wp
	}
	wp.BucketNext = s.bucketByPos[x][y].Waypoints
	s.bucketByPos[x][y].Waypoints = wp
}

func (s *serverMap) UnregisterWaypointFromMap_517A70(wp *Waypoint) {
	if wp.Flags&WaypointFlagInMapIndex == 0 {
		return
	}
	if wp2 := wp.BucketPrev; wp2 != nil {
		wp2.BucketNext = wp.BucketNext
	} else {
		s.bucketByPos[wp.BucketColumn][wp.BucketRow].Waypoints = wp.BucketNext
	}
	if wp2 := wp.BucketNext; wp2 != nil {
		wp2.BucketPrev = wp.BucketPrev
	}
	wp.Flags &^= WaypointFlagInMapIndex
}

// EachObjectInMapCell_517B70 walks the parts list of the clamped cell that contains pos.
func (s *serverMap) EachObjectInMapCell_517B70(pos types.Pointf, visit func(*Object)) {
	if visit == nil {
		return
	}
	x := RoundCoord(pos.X)
	y := RoundCoord(pos.Y)
	if x < 0 {
		x = 0
	} else if x >= s.indexSize {
		x = s.indexSize - 1
	}
	if y < 0 {
		y = 0
	} else if y >= s.indexSize {
		y = s.indexSize - 1
	}
	for part := s.bucketByPos[x][y].OverlapNodes; part != nil; part = part.Next {
		visit(part.Object)
	}
}

func (s *serverMap) LastObjectOfClassInMapCell(pos types.Pointf, filter object.Class) *Object {
	var found *Object
	s.EachObjectInMapCell_517B70(pos, func(candidate *Object) {
		if candidate.Class().HasAny(filter) {
			found = candidate
		}
	})
	return found
}

func (s *serverMap) ValidIndexPos(p types.Pointf) bool {
	pi := RoundPos(p)
	return pi.X >= 0 && pi.X < s.indexSize && pi.Y >= 0 && pi.Y < s.indexSize
}

// AddObjectToIndex refreshes proposed-position bounds before adding the
// object to the map index. GAME.EXE PE32 file offset 0x117640.
func (s *serverMap) AddObjectToIndex(obj *Object) {
	if f := obj.Flags(); f.Has(object.FlagDestroyed) || f.Has(object.FlagPartitioned) || !f.Has(object.FlagActive) {
		return
	}
	if !obj.Class().Has(object.ClassMissile) {
		obj.UpdateColliderAtNextPosition_4E7350()
		minCell := RoundPos(obj.CollisionBoundsMin)
		maxCell := RoundPos(obj.CollisionBoundsMax)
		if minCell.X < 0 {
			minCell.X = 0
		}
		if minCell.Y < 0 {
			minCell.Y = 0
		}
		if maxCell.X >= s.indexSize {
			maxCell.X = s.indexSize - 1
		}
		if maxCell.Y >= s.indexSize {
			maxCell.Y = s.indexSize - 1
		}
		s.indexState(obj).OverlapCount = 0
		for y := minCell.Y; y <= maxCell.Y; y++ {
			for x := minCell.X; x <= maxCell.X; x++ {
				s.linkObjectIndexNode_517780(true, image.Pt(x, y), obj)
			}
		}
	}
	centerCell := RoundPos(obj.NextPosition)
	s.linkObjectIndexNode_517780(false, centerCell, obj)
	obj.ObjFlags |= object.FlagPartitioned
}

// EachObjInRect visits intersecting objects once per query. GAME.EXE PE32 file offset 0x117C10.
func (s *serverMap) EachObjInRect(rect types.Rectf, visit func(obj *Object) bool) {
	if s.rectQueryDepthIndex >= 1 {
		return
	}
	if visit == nil {
		return
	}
	s.rectQueryDepthIndex++
	s.rectQueryGenerations[s.rectQueryDepthIndex]++
	defer func() {
		s.rectQueryDepthIndex--
	}()
	sx := RoundCoord(rect.Min.X)
	sy := RoundCoord(rect.Min.Y)
	ex := RoundCoord(rect.Max.X)
	ey := RoundCoord(rect.Max.Y)
	if sx < 0 {
		sx = 0
	}
	if ex >= s.indexSize {
		ex = s.indexSize - 1
	}
	if sy < 0 {
		sy = 0
	}
	if ey >= s.indexSize {
		ey = s.indexSize - 1
	}
	for y := sy; y <= ey; y++ {
		for x := sx; x <= ex; x++ {
			bucket := &s.bucketByPos[x][y]
			for entry := bucket.OverlapNodes; entry != nil; entry = entry.Next {
				obj := entry.Object
				objectGeneration := &obj.RectVisitGenerations[s.rectQueryDepthIndex]
				queryGeneration := s.rectQueryGenerations[s.rectQueryDepthIndex]
				if *objectGeneration == queryGeneration {
					continue
				}
				*objectGeneration = queryGeneration
				if obj.CollisionBoundsMin.X < rect.Max.X && obj.CollisionBoundsMax.X > rect.Min.X &&
					obj.CollisionBoundsMin.Y < rect.Max.Y && obj.CollisionBoundsMax.Y > rect.Min.Y {
					if !visit(obj) {
						return
					}
				}
			}
		}
	}
}

func (s *serverMap) EachObjInCircle(pos types.Pointf, r float32, fnc func(it *Object) bool) {
	s.EachObjInCirclePtr517F90(&pos, r, fnc)
}

// EachObjInCirclePtr517F90 caches the search bounds but reads the center
// again for each candidate. GAME.EXE 00518000 uses a strict radius test.
func (s *serverMap) EachObjInCirclePtr517F90(center *types.Pointf, r float32, fnc func(*Object) bool) {
	if fnc == nil {
		return
	}
	add, spill := pointOnLineAddChop53_57C8A0, pointOnLineSpill57C8A0
	radius := float64(r)
	rect := types.Rectf{
		Min: types.Ptf(spill(add(float64(center.X), -radius)), spill(add(float64(center.Y), -radius))),
		Max: types.Ptf(spill(add(radius, float64(center.X))), spill(add(radius, float64(center.Y)))),
	}
	r2 := float64(spill(pointOnLineMulChop53_57C8A0(radius, radius)))
	s.EachObjInRect(rect, func(obj *Object) bool {
		if pointDistanceSquared53(*center, obj.Pos()) >= r2 {
			return true
		}
		return fnc(obj)
	})
}

func (s *serverMap) EachMissileInRect(rect types.Rectf, fnc func(it *Object) bool) {
	if fnc == nil {
		return
	}
	sx := RoundCoord(rect.Min.X)
	sy := RoundCoord(rect.Min.Y)
	ex := RoundCoord(rect.Max.X)
	ey := RoundCoord(rect.Max.Y)
	if sx < 0 {
		sx = 0
	}
	if ex >= s.indexSize {
		ex = s.indexSize - 1
	}
	if sy < 0 {
		sy = 0
	}
	if ey >= s.indexSize {
		ey = s.indexSize - 1
	}
	for y := sy; y <= ey; y++ {
		for x := sx; x <= ex; x++ {
			for it := s.bucketByPos[x][y].PositionNodes; it != nil; it = it.Next {
				obj := it.Object
				if obj.Class().Has(object.ClassMissile) {
					if !fnc(obj) {
						return
					}
				}
			}
		}
	}
}

func (s *serverMap) EachMissileInCircle(pos types.Pointf, r float32, fnc func(it *Object) bool) {
	s.EachMissileInCirclePtr518170(&pos, r, fnc)
}

func (s *serverMap) EachObjAndMissileInRect(rect types.Rectf, fnc func(it *Object) bool) {
	s.EachObjInRect(rect, fnc)
	s.EachMissileInRect(rect, fnc)
}

func (s *serverMap) EachObjAndMissileInCircle(pos types.Pointf, r float32, fnc func(it *Object) bool) {
	s.EachObjInCircle(pos, r, fnc)
	s.EachMissileInCircle(pos, r, fnc)
}

func (s *serverMap) VisitWaypointsInSearchRect_518550(rect image.Rectangle, linkMask byte, scanLinks bool, generation *uint32, visit func(it *Waypoint)) {
	if rect.Min.X < 0 {
		rect.Min.X = 0
	}
	if rect.Max.X >= s.indexSize {
		rect.Max.X = s.indexSize - 1
	}
	if rect.Min.Y < 0 {
		rect.Min.Y = 0
	}
	if rect.Max.Y >= s.indexSize {
		rect.Max.Y = s.indexSize - 1
	}
	for y := rect.Min.Y; y <= rect.Max.Y; y++ {
		for x := rect.Min.X; x <= rect.Max.X; x++ {
			p := &s.bucketByPos[x][y]
			if p.WaypointSearchGeneration != *generation {
				for it := p.Waypoints; it != nil; it = it.BucketNext {
					if it.IsEnabled() && it.HasAnyLinkFlag_579EE0(linkMask) {
						eligibleLinks := 0
						if scanLinks {
							for i := 0; i < int(it.LinkCount); i++ {
								pt := &it.Links[i]
								wp2 := pt.Waypoint
								if wp2.IsEnabled() && wp2.HasAnyLinkFlag_579EE0(linkMask) {
									eligibleLinks++
								}
							}
						}
						if eligibleLinks != 0 {
							visit(it)
						}
					}
				}
				s.bucketByPos[x][y].WaypointSearchGeneration = *generation
			}
		}
	}
}

// MapTraceVision uses the directed ray and the rectangular object query from
// GAME.EXE 00537110, PE32 file offset 0x137110.
func (s *Server) MapTraceVision(observer, target *Object) bool {
	const doorSightUsesMidpoint_537130 = object.SubClass(0x4)
	start := observer.Pos()
	end := target.Pos()
	if target.Class().Has(object.ClassDoor) && target.SubClass().Has(doorSightUsesMidpoint_537130) {
		doorOrientation := target.UpdateDataDoor().CurrentDirection
		end = openDoorSightEndpoint_537136(end, DoorSize(byte(doorOrientation)))
	}
	rect := types.RectFromPointsf(start, end)
	clear := true
	// 00537110 sorts only the object search bounds. The ray and each
	// door/box edge retain their directed endpoint pairs.
	line := types.Rectf{Min: start, Max: end}
	s.Map.EachObjInRect(rect, func(candidate *Object) bool {
		if candidate == observer || candidate == target {
			return true
		}
		if !candidate.Flags().Has(object.FlagShadow) {
			return true
		}
		if candidate.Class().Has(object.ClassDoor) {
			if !candidate.SubClass().Has(doorSightUsesMidpoint_537130) {
				doorOrientation := candidate.UpdateDataDoor().CurrentDirection
				edge := closedDoorSightEdge_537279(candidate.Pos(), DoorSize(byte(doorOrientation)))
				if TraceIntersectsEdge_427980(line, edge) {
					clear = false
					return false
				}
			}
			return true
		}
		switch candidate.Shape.Kind {
		case ShapeKindCircle:
			center := candidate.Pos()
			if nearestPoint, ok := PointOnTheLine(start, end, center); ok &&
				circleBlocksRay_50B68B(nearestPoint, center, candidate.Shape.Circle.RadiusSquared) {
				clear = false
				return false
			}
		case ShapeKindBox:
			p := candidate.Pos()
			box := &candidate.Shape.Box
			north := offsetSightPoint_53736F(p, float64(box.NorthX), float64(box.NorthY))
			west := offsetSightPoint_53736F(p, float64(box.WestX), float64(box.WestY))
			east := offsetSightPoint_53736F(p, float64(box.EastX), float64(box.EastY))
			south := offsetSightPoint_53736F(p, float64(box.SouthX), float64(box.SouthY))
			if TraceIntersectsEdge_427980(line, types.Rectf{Min: north, Max: west}) ||
				TraceIntersectsEdge_427980(line, types.Rectf{Min: north, Max: east}) ||
				TraceIntersectsEdge_427980(line, types.Rectf{Min: south, Max: east}) ||
				TraceIntersectsEdge_427980(line, types.Rectf{Min: south, Max: west}) {
				clear = false
				return false
			}
		}
		return true
	})
	if !clear {
		return false
	}
	return s.MapTraceRayThroughNearbyWindows_5374B0(start, end)
}

// openDoorSightEndpoint_537136 halves the signed direction DWORDs before
// adding them to the target position. GAME.EXE PE32 file offset 0x137136.
func openDoorSightEndpoint_537136(target types.Pointf, direction image.Point) types.Pointf {
	return offsetSightPoint_53736F(target, float64(direction.X/2), float64(direction.Y/2))
}

// closedDoorSightEdge_537279 reloads the spilled start coordinates before
// adding the full door vector and the endpoint padding. GAME.EXE PE32 file
// offset 0x137279.
func closedDoorSightEdge_537279(position types.Pointf, direction image.Point) types.Rectf {
	const padding_583D54 = 0.125 // GAME.EXE PE32 file offset 0x183D54.
	dx, dy := float64(direction.X), float64(direction.Y)
	paddingX, paddingY := dx*padding_583D54, dy*padding_583D54
	start := offsetSightPoint_53736F(position, -paddingX, -paddingY)
	endX := legacycrt.Add53TowardZero(dx, float64(start.X))
	endY := legacycrt.Add53TowardZero(dy, float64(start.Y))
	end := types.Ptf(
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(endX, paddingX)),
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(endY, paddingY)),
	)
	return types.Rectf{Min: start, Max: end}
}

// offsetSightPoint_53736F adds the corner offsets and spills each resulting
// coordinate as binary32. GAME.EXE PE32 file offset 0x13736F.
func offsetSightPoint_53736F(position types.Pointf, offsetX, offsetY float64) types.Pointf {
	return types.Ptf(
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(offsetX, float64(position.X))),
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(offsetY, float64(position.Y))),
	)
}

// TraceIntersectsEdge_427980 uses the directed endpoints and separate search bounds of GAME.EXE.
func TraceIntersectsEdge_427980(segment, edge types.Rectf) bool {
	segmentBounds, edgeBounds := segment.Canon(), edge.Canon()
	if segmentBounds.Max.X < edgeBounds.Min.X || segmentBounds.Min.X > edgeBounds.Max.X ||
		segmentBounds.Max.Y < edgeBounds.Min.Y || segmentBounds.Min.Y > edgeBounds.Max.Y {
		return false
	}
	if segment.Min.Y == segment.Max.Y && edge.Min.Y == edge.Max.Y {
		return true
	}
	segmentDX := segment.Max.X - segment.Min.X
	segmentDY := segment.Max.Y - segment.Min.Y
	edgeDX := edge.Max.X - edge.Min.X
	edgeDY := edge.Max.Y - edge.Min.Y
	startDeltaX := edge.Min.X - segment.Min.X
	startDeltaY := edge.Min.Y - segment.Min.Y
	// Original deltas and final differences are binary32 spills. The x87
	// products are not individually rounded before their subtraction.
	edgeOffsetNumerator := float32(float64(startDeltaY)*float64(segmentDX) - float64(startDeltaX)*float64(segmentDY))
	determinant := float32(float64(edgeDX)*float64(segmentDY) - float64(edgeDY)*float64(segmentDX))
	segmentOffsetNumerator := float32(float64(startDeltaY)*float64(edgeDX) - float64(startDeltaX)*float64(edgeDY))
	if edgeOffsetNumerator == 0.0 || determinant == 0.0 || edgeOffsetNumerator < 0.0 && determinant > 0.0 {
		return false
	}
	if float64(edgeOffsetNumerator) > 0.0 && float64(determinant) < 0.0 || fabs(determinant) < fabs(edgeOffsetNumerator) ||
		segmentOffsetNumerator < 0.0 && float64(determinant) > 0.0 ||
		segmentOffsetNumerator > 0.0 && float64(determinant) < 0.0 || fabs(determinant) < fabs(segmentOffsetNumerator) {
		return false
	}
	return true
}

// IntersectLines returns the line intersection when the ordered segments have
// overlapping bounds. GAME.EXE 0x497180, PE32 file offset 0x097180.
func IntersectLines(first, second types.Rectf) (types.Pointf, bool) {
	firstBounds := first.Canon()
	secondBounds := second.Canon()
	if firstBounds.Max.X < secondBounds.Min.X || firstBounds.Min.X > secondBounds.Max.X ||
		firstBounds.Max.Y < secondBounds.Min.Y || firstBounds.Min.Y > secondBounds.Max.Y {
		return types.Pointf{}, false
	}
	return intersectOverlappingLines_4278B0(first, second)
}

// intersectOverlappingLines_4278B0 uses the x87 stores of the original line
// solver at PE32 file offset 0x0278B0. The start Y delta stays in the x87
// register, as does the determinant for the zero and unordered test.
func intersectOverlappingLines_4278B0(first, second types.Rectf) (types.Pointf, bool) {
	storedDelta := func(end, start float32) float64 {
		delta := legacycrt.Add53TowardZero(float64(end), -float64(start))
		return float64(legacycrt.Float32TowardZero(delta))
	}
	firstDX := storedDelta(first.Max.X, first.Min.X)
	firstDY := storedDelta(first.Max.Y, first.Min.Y)
	secondDX := storedDelta(second.Max.X, second.Min.X)
	secondDY := storedDelta(second.Max.Y, second.Min.Y)
	startDeltaX := storedDelta(second.Min.X, first.Min.X)
	startDeltaY := legacycrt.Add53TowardZero(float64(second.Min.Y), -float64(first.Min.Y))

	numerator := legacycrt.Add53TowardZero(legacycrt.Mul53TowardZero(startDeltaY, firstDX), -startDeltaX*firstDY)
	storedNumerator := float64(legacycrt.Float32TowardZero(numerator))
	determinant := legacycrt.Add53TowardZero(secondDX*firstDY, -secondDY*firstDX)
	if determinant == 0 || math.IsNaN(determinant) {
		return types.Pointf{}, false
	}
	storedDeterminant := float64(legacycrt.Float32TowardZero(determinant))
	coordinate := func(start float32, delta float64) float32 {
		offset := legacycrt.Div53TowardZero(storedNumerator*delta, storedDeterminant)
		return legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(start), offset))
	}
	return types.Pointf{X: coordinate(second.Min.X, secondDX), Y: coordinate(second.Min.Y, secondDY)}, true
}
