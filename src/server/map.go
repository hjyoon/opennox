package server

import (
	"image"
	"math"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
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

// SoloMapRestoreState persists across the transition to a saved campaign map.
type SoloMapRestoreState struct {
	Pending_751F44                   int32
	UseSavedMap_751F48               int32
	SavedMapPath_75132C              string
	CleanupMigratingCreatures_751F6C uint32
	SaveLocationType_751F8C          uint32
	GlyphType_751F90                 uint32
}

// MapSelection records the filename and stem published for the next load.
type MapSelection struct {
	Filename string // GAME.EXE 0084EAC0.
	Name     string // GAME.EXE 0085B420.
	Set      bool   // Distinguishes an empty selection from the loaded filename.
}

const (
	MapCycleModes      = 6   // GAME.EXE 004D0A3A clears six mode counts.
	MapCycleMapLimit   = 25  // GAME.EXE 004D0B7B caps each mode at 25 maps.
	MapCycleEntryBytes = 128 // GAME.EXE 004D0C0E indexes the name slots in bytes.
)

type MapCycleEntry [MapCycleEntryBytes]byte

type MapCycle struct {
	Counts      [MapCycleModes]int32                            // GAME.EXE 0074E620.
	NextIndices [MapCycleModes]int32                            // GAME.EXE 0074E638.
	Entries     [MapCycleModes * MapCycleMapLimit]MapCycleEntry // GAME.EXE 00749B20.
}

type serverMap struct {
	Debug                  serverMapDebug
	Metadata               ntype.MapMetadataRecord
	AmbientColor           *[3]uint32
	WallOrigin             ntype.MapWallGridOrigin
	Polygons               MapPolygonState
	SourceFilename         string // Loaded map's filename, including its extension.
	Intro                  []byte
	CompiledScript         []byte // ScriptObject payload for a world with no shared nc.obj.
	PendingOwnership       PendingMapOwnershipQueue
	ObjectTypeCodes        ntype.MapObjectTypeCodes // Also used by the local host's drawable reader.
	CrownTypeIndex_748318  uint32
	FlagObjectCount_654D58 uint32

	PendingRoundStem_5D5310 string
	Cycle                   MapCycle
	CycleEnabled_74E658     int32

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
	s.ObjectTypeCodes = nil
	s.WallOrigin = ntype.MapWallGridOrigin{}
	s.Polygons = MapPolygonState{}
	s.SourceFilename = ""
	s.Intro = nil
	s.CompiledScript = nil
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

// RegisterWaypointInMap_5179B0 prepends a waypoint to its spatial cell.
// GAME.EXE PE32 file offset 0x1179B0.
func (s *serverMap) RegisterWaypointInMap_5179B0(waypoint *Waypoint) {
	if waypoint.Flags&WaypointFlagInMapIndex != 0 {
		return
	}
	cell := RoundPos(waypoint.Pos())
	bucket := &s.bucketByPos[cell.X][cell.Y]
	if previousHead := bucket.Waypoints; previousHead != nil {
		previousHead.BucketPrev = waypoint
	}
	waypoint.BucketPrev = nil
	waypoint.BucketNext = bucket.Waypoints
	bucket.Waypoints = waypoint
	// 00517A3D records the row and column after linking, then sets bit 1.
	waypoint.BucketRow = uint16(cell.Y)
	waypoint.BucketColumn = uint16(cell.X)
	waypoint.Flags |= WaypointFlagInMapIndex
}

// UnregisterWaypointFromMap_517A70 detaches a waypoint from its stored cell.
// GAME.EXE PE32 file offset 0x117A70.
func (s *serverMap) UnregisterWaypointFromMap_517A70(waypoint *Waypoint) {
	if waypoint.Flags&WaypointFlagInMapIndex == 0 {
		return
	}
	if previous := waypoint.BucketPrev; previous != nil {
		previous.BucketNext = waypoint.BucketNext
	} else {
		column, row := int(int16(waypoint.BucketColumn)), int(int16(waypoint.BucketRow))
		s.bucketByPos[column][row].Waypoints = waypoint.BucketNext
	}
	if following := waypoint.BucketNext; following != nil {
		following.BucketPrev = waypoint.BucketPrev
	}
	waypoint.Flags &^= WaypointFlagInMapIndex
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
	return s.PositionInsideObjectGrid_517590(p)
}

func (s *serverMap) PositionInsideObjectGrid_517590(p types.Pointf) bool {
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

func (s *serverMap) EachObjInCircle(pos types.Pointf, r float32, fnc func(it *Object) bool) {
	s.EachObjInCirclePtr517F90(&pos, r, fnc)
}

// VisitObjectsInCircle_517F90 visits every match using the caller's live center.
func (s *serverMap) VisitObjectsInCircle_517F90(center *types.Pointf, radius float32, visit func(*Object)) {
	if visit == nil {
		return
	}
	s.EachObjInCirclePtr517F90(center, radius, func(obj *Object) bool {
		visit(obj)
		return true
	})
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
			if p.WaypointSearchGeneration == *generation {
				continue
			}
			for it := p.Waypoints; it != nil; it = it.BucketNext {
				if !it.IsEnabled() || !it.HasAnyLinkFlag_579EE0(linkMask) {
					continue
				}
				// 00518626 goes directly to the candidate test when the
				// caller requests the waypoint's own link mask only.
				eligible := !scanLinks
				if scanLinks {
					for i := 0; i < int(it.LinkCount); i++ {
						linked := it.Links[i].Waypoint
						if linked.IsEnabled() && linked.HasAnyLinkFlag_579EE0(linkMask) {
							eligible = true
						}
					}
				}
				if eligible {
					visit(it)
				}
			}
			s.bucketByPos[x][y].WaypointSearchGeneration = *generation
		}
	}
}

func IntersectLines(first, second types.Rectf) (types.Pointf, bool) {
	return IntersectLines_497180(first, second)
}

// IntersectLines_497180 checks the segments' bounds before intersecting them.
func IntersectLines_497180(first, second types.Rectf) (types.Pointf, bool) {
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
	firstDX := storedTraceDelta_427AA3(first.Max.X, first.Min.X)
	firstDY := storedTraceDelta_427AA3(first.Max.Y, first.Min.Y)
	secondDX := storedTraceDelta_427AA3(second.Max.X, second.Min.X)
	secondDY := storedTraceDelta_427AA3(second.Max.Y, second.Min.Y)
	startDeltaX := storedTraceDelta_427AA3(second.Min.X, first.Min.X)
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
		value := legacycrt.Add53TowardZero(float64(start), offset)
		if math.IsNaN(value) {
			// NaN operands fail the determinant test above. An invalid
			// operation here stores the negative x87 indefinite word.
			return math.Float32frombits(0xffc00000)
		}
		return legacycrt.Float32TowardZero(value)
	}
	return types.Pointf{X: coordinate(second.Min.X, secondDX), Y: coordinate(second.Min.Y, secondDY)}, true
}
