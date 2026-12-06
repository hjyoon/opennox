package server

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const aiMapIndexSize = WallGridSize

const aiPathDangerousMargin50B2C0 = float32(11.5)

var aiPathReconstructionInset50C320 = math.Float32frombits(0x40133333)

type AIVisitNode struct {
	CellX          uint16       // PE32 offset 0x00.
	CellY          uint16       // PE32 offset 0x02.
	Parent         *AIVisitNode // PE32 offset 0x04.
	Next           *AIVisitNode // PE32 offset 0x08.
	TraversalFlags byte         // PE32 offset 0x0C. 0050BD9A writes this byte.
	ReservedAt0D   byte         // PE32 offset 0x0D. Tail of the 16-byte slot allocated at 0050AB9C.
	ReservedAt0E   uint16       // PE32 offset 0x0E. Tail of the same visit-node slot.
}

type AIMapIndexFlags uint16

const (
	AIIndexOccupied      = AIMapIndexFlags(0x1)
	AIIndexOccupiedTall  = AIMapIndexFlags(0x2)
	AIIndexElevator      = AIMapIndexFlags(0x4)
	AIIndexElevatorShaft = AIMapIndexFlags(0x8)
	AIIndexHole          = AIMapIndexFlags(0x10)
	AIIndexTransporter   = AIMapIndexFlags(0x20)
	AIIndexWaypoint      = AIMapIndexFlags(0x40)
	AIIndexObject        = AIMapIndexFlags(0x100)
	AIIndexObjectTall    = AIMapIndexFlags(0x200)
	AIIndexFire          = AIMapIndexFlags(0x400)
)

// pathCellSampleOffsets_5C0278 is the literal 3x3 probe table at GAME.EXE
// 005C0278. The high sample is intentionally one ULP below the Go float32
// conversion of decimal 20.7, so preserve the executable's raw value.
var pathCellSampleOffsets_5C0278 = [...]types.Pointf{
	{X: math.Float32frombits(0x40133333), Y: math.Float32frombits(0x40133333)},
	{X: math.Float32frombits(0x41380000), Y: math.Float32frombits(0x40133333)},
	{X: math.Float32frombits(0x41a59999), Y: math.Float32frombits(0x40133333)},
	{X: math.Float32frombits(0x40133333), Y: math.Float32frombits(0x41380000)},
	{X: math.Float32frombits(0x41380000), Y: math.Float32frombits(0x41380000)},
	{X: math.Float32frombits(0x41a59999), Y: math.Float32frombits(0x41380000)},
	{X: math.Float32frombits(0x40133333), Y: math.Float32frombits(0x41a59999)},
	{X: math.Float32frombits(0x41380000), Y: math.Float32frombits(0x41a59999)},
	{X: math.Float32frombits(0x41a59999), Y: math.Float32frombits(0x41a59999)},
}

type AIMapIndexNode struct {
	VisitedGeneration  uint32          // PE32 offset 0x00.
	ObstacleGeneration uint32          // PE32 offset 0x04.
	Flags              AIMapIndexFlags // PE32 offset 0x08. 0050AB77 reads this word.
	ReservedAt0A       uint16          // PE32 offset 0x0A. Tail of the 12-byte cell cleared at 0050AFBC.
}

type serverAIPaths struct {
	s                         *Server
	mapIndex                  [aiMapIndexSize][aiMapIndexSize]AIMapIndexNode
	VisitGeneration_81AE84    uint32
	obstacleGeneration_81AE88 uint32

	allocVisit                  alloc.ClassT[AIVisitNode]
	workingPathPoints_81AE94    []types.Pointf // GAME.EXE 0050CB10 returns the working point buffer.
	workingPointCount_81AE98    int            // GAME.EXE 0050CB00 returns the number of working points.
	DetailedSearchResult_75AE74 int            // GAME.EXE 0050CAF0 returns the last detailed search result.
	lastFrame                   uint32         // GAME.EXE 0081AE90.
	calculated                  bool           // GAME.EXE 0081AE8C.
}

func (s *serverAIPaths) Valid() bool {
	return s.allocVisit.Class != nil
}

func (s *serverAIPaths) ResetVisitNodes() {
	s.allocVisit.FreeAllObjects()
}

func (s *serverAIPaths) NewVisitNode() *AIVisitNode {
	return s.allocVisit.NewObject()
}

func (s *serverAIPaths) ResetIndex() {
	s.VisitGeneration_81AE84 = 0
	s.obstacleGeneration_81AE88 = 0
	s.mapIndex = [aiMapIndexSize][aiMapIndexSize]AIMapIndexNode{}
}

func (s *serverAIPaths) ReadDetailedSearchResult_50CAF0() int {
	return s.DetailedSearchResult_75AE74
}

func (s *serverAIPaths) MapIndex(x, y int) *AIMapIndexNode {
	if x < 0 || x >= aiMapIndexSize || y < 0 || y >= aiMapIndexSize {
		return nil
	}
	return &s.mapIndex[y][x]
}

// MapIndexFlags implements GAME.EXE sub_50AB50. The map record is a fixed
// 12-byte value on every host, while the accessor keeps the original
// out-of-range zero result without exposing the backing array to legacy C.
func (s *serverAIPaths) MapIndexFlags(x, y int) AIMapIndexFlags {
	p := s.MapIndex(x, y)
	if p == nil {
		return 0
	}
	return p.Flags
}

// CellHasStaticObstacle_50B950 implements GAME.EXE 0050B950. Ground objects use the low
// occupancy bit, while airborne objects use the adjacent tall-occupancy bit;
// the later hole bit is unrelated to either height.
func (s *serverAIPaths) CellHasStaticObstacle_50B950(obj *Object, x, y int) bool {
	p := s.MapIndex(x, y)
	if obj.Flags().Has(object.FlagAirborne) {
		return p.Flags&AIIndexOccupiedTall != 0
	}
	return p.Flags&AIIndexOccupied != 0
}

func (s *serverAIPaths) ResetWorkingPath() {
	s.workingPointCount_81AE98 = 0
}

func (s *serverAIPaths) appendPoint(p types.Pointf) bool {
	if s.workingPointCount_81AE98 >= len(s.workingPathPoints_81AE94) {
		return false
	}
	s.workingPathPoints_81AE94[s.workingPointCount_81AE98] = p
	s.workingPointCount_81AE98++
	return true
}

func (s *serverAIPaths) swapPoints() {
	for i := 0; i < s.workingPointCount_81AE98/2; i++ {
		p1 := &s.workingPathPoints_81AE94[i]
		p2 := &s.workingPathPoints_81AE94[s.workingPointCount_81AE98-i-1]
		*p1, *p2 = *p2, *p1
	}
}

func (s *serverAIPaths) WorkingPathPoints_50CB10() []types.Pointf {
	return s.workingPathPoints_81AE94[:s.workingPointCount_81AE98]
}

// CopyDetailedSearchPath applies the capacity check at 0050B9D3 and 0050CA36
// before copying the result into the caller's path buffer.
func (s *serverAIPaths) CopyDetailedSearchPath(destination []types.Pointf) int {
	if s.workingPointCount_81AE98 > len(destination) && s.DetailedSearchResult_75AE74 == DetailedPathComplete {
		s.DetailedSearchResult_75AE74 = DetailedPathRetry
	}
	return s.copyDetailedSearchPath_50C990(destination, 0)
}

func (s *serverAIPaths) copyDetailedSearchPath_50C990(destination []types.Pointf, startIndex int) int {
	sourceIndex := 0
	if s.workingPointCount_81AE98 <= 0 {
		return startIndex
	}
	writeIndex := startIndex
	remaining := destination[startIndex:]
	for {
		if writeIndex == len(destination)-1 {
			if noxflags.HasEngine(noxflags.EngineShowAI) {
				ai.Log.Printf("appendWorkPath: Path truncated.\n")
			}
			return writeIndex
		}
		writeIndex++
		point := s.workingPathPoints_81AE94[sourceIndex]
		sourceIndex++
		remaining[0] = point
		remaining = remaining[1:]
		if sourceIndex >= s.workingPointCount_81AE98 {
			return writeIndex
		}
	}
}

// Init implements the storage setup from GAME.EXE 0050AB90. Visit nodes use
// native pointer fields, so the allocation class deliberately uses the host
// size of AIVisitNode instead of the original PE32 size of 16 bytes.
func (s *serverAIPaths) Init(srv *Server) {
	s.init(srv, false)
}

// InitHigh requests high foreign addresses for this path-storage owner only.
func (s *serverAIPaths) InitHigh(srv *Server) {
	s.init(srv, true)
}

func (s *serverAIPaths) init(srv *Server, highAddresses bool) {
	s.s = srv
	if highAddresses {
		s.allocVisit = alloc.NewClassTHigh("VisitNodes", AIVisitNode{}, 1024)
	} else {
		s.allocVisit = alloc.NewClassT("VisitNodes", AIVisitNode{}, 1024)
	}
	s.workingPathPoints_81AE94, _ = serverNativeMake(highAddresses, []types.Pointf{}, 1024)
	s.lastFrame = 0
}
func (s *serverAIPaths) ClearPathCalculated_50B500() {
	s.calculated = false
}
func (s *serverAIPaths) ResetPathCalculation_50B510() {
	s.calculated = false
	s.lastFrame = 0
}

// Free implements GAME.EXE 0050ABF0. In particular, clear the typed allocator
// handle after releasing it: ClassT.Free has a value receiver and therefore
// cannot clear this owner field by itself.
func (s *serverAIPaths) Free() {
	if s.workingPathPoints_81AE94 != nil {
		alloc.FreeSlice(s.workingPathPoints_81AE94)
	}
	s.workingPathPoints_81AE94 = nil
	s.allocVisit.Free()
	s.allocVisit = alloc.ClassT[AIVisitNode]{}
}

// cellHasDynamicObstacle_50B8E0 implements the current-generation dynamic object and fire check
// from GAME.EXE 0050B8E0.
func (s *serverAIPaths) cellHasDynamicObstacle_50B8E0(obj *Object, x, y int) uint32 {
	p := s.MapIndex(x, y)
	if p.ObstacleGeneration != s.obstacleGeneration_81AE88 {
		return 0
	}
	if obj.Flags().Has(object.FlagAirborne) {
		return uint32((p.Flags & AIIndexObjectTall) >> 9)
	}
	if p.Flags&AIIndexObject != 0 {
		return 1
	}
	if (obj.ObjSubClass>>10)&1 != 0 || p.Flags&AIIndexFire == 0 {
		return 0
	}
	return 1
}

func (s *serverAIPaths) PathCellIsPassable_50B8A0(obj *Object, x, y int) bool {
	if s.CellHasStaticObstacle_50B950(obj, x, y) {
		return false
	}
	return s.cellHasDynamicObstacle_50B8E0(obj, x, y) == 0
}

func (s *serverAIPaths) MaybeIndexObjects() {
	if s.calculated {
		return
	}
	s.IndexObjects()
}

func (s *serverAIPaths) IndexObjects() {
	frame := s.s.Frame()
	if (frame - s.lastFrame) < 15 {
		return
	}
	s.lastFrame = frame
	s.obstacleGeneration_81AE88++
	for it := s.s.Objs.List; it != nil; it = it.Next() {
		s.IndexObject(it)
	}
	s.calculated = true
}

// aiPathGridBounds50AFA0 intersects a collider's original rounded bounds with
// the finite AI grid. Keep an empty intersection empty: clamping both ends to
// the same edge would turn a wholly outside object into a border candidate.
// Every nonempty loop stays in [0, aiMapIndexSize), so int32 increments cannot
// wrap even when an object has extreme or invalid map-transition coordinates.
func aiPathGridBounds50AFA0(p1, p2 types.Pointf) (minX, minY, maxX, maxY int32) {
	minX = max(aiPathGridCell50AFA0(p1.X), 0)
	minY = max(aiPathGridCell50AFA0(p1.Y), 0)
	maxX = min(aiPathGridCell50AFA0(p2.X), int32(aiMapIndexSize-1))
	maxY = min(aiPathGridCell50AFA0(p2.Y), int32(aiMapIndexSize-1))
	return
}

func (s *serverAIPaths) IndexObject(obj *Object) {
	class := obj.Class()
	flags := obj.Flags()
	dangerous := class.Has(object.ClassDangerous)
	if class.HasAny(object.ClassDoor | object.ClassElevator | object.ClassElevatorShaft) {
		return
	}
	if !class.Has(object.ClassFire) && flags.HasAny(object.FlagBelow|object.FlagAllowOverlap|object.FlagNoCollide) {
		return
	}
	if !class.HasAny(object.ClassFire|object.ClassObstacle) && !flags.Has(object.FlagNoUpdate) {
		return
	}

	var (
		savedShape     Shape
		savedHeightMin float32
		savedHeightMax float32
	)
	if dangerous {
		// GAME.EXE copies exactly Shape plus the two Z-size words (60 bytes).
		// A raw +172 copy is valid only for PE32 and corrupts the native object
		// layout once pointers widen, so keep the same fields by type instead.
		savedShape, savedHeightMin, savedHeightMax = obj.Shape, obj.CollisionHeightMin, obj.CollisionHeightMax
		aiPathExpandDangerousShape50B2C0(&obj.Shape)
		obj.UpdateColliderAtCurrentPosition_4E7290()
	}

	minX, minY, maxX, maxY := aiPathGridBounds50AFA0(obj.CollisionBoundsMin, obj.CollisionBoundsMax)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			cell := s.MapIndex(int(x), int(y))
			for _, sample := range pathCellSampleOffsets_5C0278 {
				point := types.Pointf{
					X: float32(x)*23 + sample.X,
					Y: float32(y)*23 + sample.Y,
				}
				if !obj.PointInShapeNative547DB0(&point) {
					continue
				}
				cell.ObstacleGeneration = s.obstacleGeneration_81AE88
				class = obj.Class()
				flags = obj.Flags()
				if class.Has(object.ClassObstacle) || flags.Has(object.FlagNoUpdate) {
					cell.Flags |= AIIndexObject
					if !flags.Has(object.FlagShort) {
						cell.Flags |= AIIndexObjectTall
					}
				} else if class.Has(object.ClassFire) {
					cell.Flags |= AIIndexFire
				}
				break
			}
		}
	}

	if dangerous {
		obj.Shape, obj.CollisionHeightMin, obj.CollisionHeightMax = savedShape, savedHeightMin, savedHeightMax
		obj.UpdateColliderAtCurrentPosition_4E7290()
	}
}

func aiPathExpandDangerousShape50B2C0(shape *Shape) {
	switch shape.Kind {
	case ShapeKindCircle:
		// 50B35B stores the radius but retains the unspilled, 53-bit
		// toward-zero sum for its square. Keep both arithmetic boundaries
		// and binary32 stores without changing the host rounding mode.
		radius := monsterMoveToRunAddChop53_544434(float64(shape.Circle.Radius), float64(aiPathDangerousMargin50B2C0))
		shape.Circle.Radius = shapeBoxSpill428270(radius)
		shape.Circle.RadiusSquared = shapeBoxSpill428270(monsterMoveToRunSquareChop53_544434(radius))
	case ShapeKindBox:
		margin := float64(2 * aiPathDangerousMargin50B2C0)
		shape.Box.Width = shapeBoxSpill428270(monsterMoveToRunAddChop53_544434(float64(shape.Box.Width), margin))
		shape.Box.Height = shapeBoxSpill428270(monsterMoveToRunAddChop53_544434(float64(shape.Box.Height), margin))
		shape.Box.Calc()
	}
}

func (s *serverAIPaths) traversalObjectAtNode_50AEA0(node *AIVisitNode, outPos *types.Pointf, outNetCode *uint32) bool {
	x := int32(node.CellX)
	y := int32(node.CellY)
	p := s.MapIndex(int(x), int(y))
	if (p.Flags & 0x3C) == 0 {
		return false
	}
	var filter object.Class
	if p.Flags&AIIndexHole != 0 {
		filter = object.ClassHole
	} else if p.Flags&AIIndexTransporter != 0 {
		filter = object.ClassTransporter
	} else if p.Flags&AIIndexElevator != 0 {
		filter = object.ClassElevator
	} else if p.Flags&AIIndexElevatorShaft != 0 {
		filter = object.ClassElevatorShaft
	}
	var pos types.Pointf
	pos.X = float32(float64(x) * 23.0)
	pos.Y = float32(float64(y) * 23.0)
	obj := s.s.Map.LastObjectOfClassInMapCell(pos, filter)
	if obj == nil || !obj.Flags().Has(object.FlagEnabled) {
		return false
	}
	*outPos = obj.WorldPosition
	*outNetCode = obj.NetCode
	return true
}

func (s *serverAIPaths) ReconstructPath_50C320(obj *Object, node *AIVisitNode, start *types.Pointf) {
	ud := obj.UpdateDataMonster()
	s.ResetWorkingPath()
	if node == nil {
		return
	}
	if start != nil {
		s.appendPoint(*start)
	} else {
		var (
			netCode uint32
			out     types.Pointf
		)
		if node.TraversalFlags&0x2 != 0 && s.traversalObjectAtNode_50AEA0(node, &out, &netCode) {
			s.appendPoint(out)
			if int(ud.PathTraversalCount) < len(ud.PathTraversalNetCodes) {
				ud.PathTraversalNetCodes[ud.PathTraversalCount] = netCode
				ud.PathTraversalCount++
			}
		} else {
			s.appendPoint(types.Pointf{
				X: float32(float64(node.CellX)*23.0 + 11.5),
				Y: float32(float64(node.CellY)*23.0 + 11.5),
			})
		}
	}
	prev := node
	for it := node.Parent; it != nil; it, prev = it.Parent, it {
		dx := int32(it.CellX) - int32(prev.CellX)
		dy := int32(it.CellY) - int32(prev.CellY)
		if it.TraversalFlags&0x2 != 0 {
			var (
				netCode uint32
				out     types.Pointf
			)
			if s.traversalObjectAtNode_50AEA0(it, &out, &netCode) {
				s.appendPoint(out)
				if int32(ud.PathTraversalCount) < 8 {
					if dx*dx+dy*dy > 4761 {
						ud.PathTraversalNetCodes[ud.PathTraversalCount] = netCode
						ud.PathTraversalCount++
					} else {
						var ppa, ppb types.Pointf
						ppa.X = float32(int32(it.CellX)*23 + 11)
						ppa.Y = float32(int32(it.CellY)*23 + 11)
						ppb.X = float32(int32(prev.CellX)*23 + 11)
						ppb.Y = float32(int32(prev.CellY)*23 + 11)
						if !s.s.MapTraceRayAt(ppa, ppb, nil, nil, MapTraceIncludeDoors) {
							ud.PathTraversalNetCodes[ud.PathTraversalCount] = netCode
							ud.PathTraversalCount++
						}
					}
				}
				continue
			}
		}
		if dx < 0 {
			if dy > 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.CellX)*23.0 + 23.0 - float64(aiPathReconstructionInset50C320)),
					Y: float32(float64(it.CellY)*23.0 + float64(aiPathReconstructionInset50C320)),
				})
			} else if dy < 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.CellX)*23.0 + 23.0 - float64(aiPathReconstructionInset50C320)),
					Y: float32(float64(it.CellY)*23.0 + 23.0 - float64(aiPathReconstructionInset50C320)),
				})
			} else {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.CellX)*23.0 + 23.0 - float64(aiPathReconstructionInset50C320)),
					Y: float32(float64(it.CellY)*23.0 + 11.5),
				})
			}
		} else if dx == 0 {
			if dy > 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.CellX)*23.0 + 11.5),
					Y: float32(float64(it.CellY)*23.0 + float64(aiPathReconstructionInset50C320)),
				})
			} else if dy < 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.CellX)*23.0 + 11.5),
					Y: float32(float64(it.CellY)*23.0 + 23.0 - float64(aiPathReconstructionInset50C320)),
				})
			} else if s.workingPointCount_81AE98 < len(s.workingPathPoints_81AE94) {
				// GAME.EXE increments the point index even when a special link
				// resolves to the same grid cell. Preserve the existing slot so
				// the final count and reversal match that degenerate path.
				s.workingPointCount_81AE98++
			}
		} else {
			if dy < 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.CellX)*23.0 + float64(aiPathReconstructionInset50C320)),
					Y: float32(float64(it.CellY)*23.0 + 23.0 - float64(aiPathReconstructionInset50C320)),
				})
			} else if dy == 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.CellX)*23.0 + float64(aiPathReconstructionInset50C320)),
					Y: float32(float64(it.CellY)*23.0 + 11.5),
				})
			} else {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.CellX)*23.0 + float64(aiPathReconstructionInset50C320)),
					Y: float32(float64(it.CellY)*23.0 + float64(aiPathReconstructionInset50C320)),
				})
			}
		}
	}
	s.swapPoints()
}

func (s *serverAIPaths) HasNoEnemiesAround(obj *Object, x, y int) bool {
	return aiPathHasNoEnemiesAround50CA60(obj, x, y, aiPathEnemySearchHooks50CA60[*Object]{
		eachInCircle: s.s.Map.EachObjInCircle,
		isEnemyTo:    s.s.IsEnemyTo,
	})
}

type aiPathEnemySearchHooks50CA60[O any] struct {
	eachInCircle func(types.Pointf, float32, func(O) bool)
	isEnemyTo    func(O, O) bool
}

// aiPathHasNoEnemiesAround50CA60 implements GAME.EXE 0050CA60 and its
// 0050CAC0 callback without the original PE32 int object arguments. The
// iterator must keep running after the first enemy so its visitation state is
// updated exactly as in nox_xxx_unitsGetInCircle_517F90; only the enemy test
// itself is skipped once the shared found flag is set.
func aiPathHasNoEnemiesAround50CA60[O any](obj O, x, y int, hooks aiPathEnemySearchHooks50CA60[O]) bool {
	found := false
	pos := types.Pointf{
		X: float32(float64(x)*23.0 + 11.5),
		Y: float32(float64(y)*23.0 + 11.5),
	}
	hooks.eachInCircle(pos, 100.0, func(it O) bool {
		if !found && hooks.isEnemyTo(obj, it) {
			found = true
		}
		return true
	})
	return !found
}

// RebuildPathMapIndex_50AFA0 resets the path grid and indexes object occupancy,
// traversal objects and waypoints with a teleport link mask.
func (s *serverAIPaths) RebuildPathMapIndex_50AFA0() {
	s.ResetIndex()
	for it := s.s.Objs.List; it != nil; it = it.Next() {
		s.IndexObject(it)

		class := it.Class()
		if class.Has(object.ClassDoor) {
			continue
		}
		x := aiPathGridCell50AFA0(it.WorldPosition.X)
		y := aiPathGridCell50AFA0(it.WorldPosition.Y)
		switch {
		case class.Has(object.ClassHole):
			if cell := s.MapIndex(int(x), int(y)); cell != nil {
				cell.Flags |= AIIndexHole
			}
		case class.Has(object.ClassTransporter):
			if cell := s.MapIndex(int(x), int(y)); cell != nil {
				cell.Flags |= AIIndexTransporter
			}
		case class.Has(object.ClassElevator):
			if cell := s.MapIndex(int(x), int(y)); cell != nil {
				cell.Flags |= AIIndexElevator
			}
		case class.Has(object.ClassElevatorShaft):
			if cell := s.MapIndex(int(x), int(y)); cell != nil {
				cell.Flags |= AIIndexElevatorShaft
			}
		case class.Has(object.ClassImmobile):
			flags := it.Flags()
			if flags.HasAny(object.FlagBelow | object.FlagAllowOverlap | object.FlagNoCollide) {
				continue
			}
			minX, minY, maxX, maxY := aiPathGridBounds50AFA0(it.CollisionBoundsMin, it.CollisionBoundsMax)
			for cy := minY; cy <= maxY; cy++ {
				for cx := minX; cx <= maxX; cx++ {
					cell := s.MapIndex(int(cx), int(cy))
					for _, sample := range pathCellSampleOffsets_5C0278 {
						point := types.Pointf{
							X: float32(cx)*23 + sample.X,
							Y: float32(cy)*23 + sample.Y,
						}
						if !it.PointInShapeNative547DB0(&point) {
							continue
						}
						cell.Flags |= AIIndexOccupied
						if !flags.Has(object.FlagShort) {
							cell.Flags |= AIIndexOccupiedTall
						}
						break
					}
				}
			}
		}
	}
	for wp := s.s.WPs.First(); wp != nil; wp = wp.WpNext {
		if wp.HasAnyLinkFlag_579EE0(WaypointLinkTeleport) {
			x := aiPathGridCell50AFA0(wp.WorldPosition.X)
			y := aiPathGridCell50AFA0(wp.WorldPosition.Y)
			if cell := s.MapIndex(int(x), int(y)); cell != nil {
				cell.Flags |= AIIndexWaypoint
			}
		}
	}
}

const aiPathGridInverse50AC20 = float32(1.0 / 23.0)

// aiPathHoleDestinationValid50AC20 preserves the wrapped PE32 check at
// GAME.EXE 0050ACCD. The original adds DestinationX's offset to CollideData
// and rejects the result only when that pointer-width addition becomes zero.
func aiPathHoleDestinationValid50AC20(data uintptr) bool {
	return data+unsafe.Offsetof(HoleCollideData{}.DestinationX) != 0
}

// aiPathFloatToInt419A70 models x87 FISTP under the default nearest-even
// mode. Gameplay path-grid calls use the directed conversion below instead.
func aiPathFloatToInt419A70(value float32) int32 {
	if math.IsNaN(float64(value)) || value >= 2147483648 || value < -2147483648 {
		return math.MinInt32
	}
	return int32(math.RoundToEven(float64(value)))
}

func aiPathGridCell50AFA0(value float32) int32 {
	// 0043E2C1 selects round-toward-zero before simulation. Both the
	// reciprocal-product FSTP and 00419A70's FISTP inherit that mode.
	// Two binary32 factors multiply exactly at precision 53; retain that
	// product until the directed binary32 spill, including near cell edges.
	product := monsterMoveToRunSpill544440(float64(value) * float64(aiPathGridInverse50AC20))
	if math.IsNaN(product) || product >= 2147483648 || product < -2147483648 {
		return math.MinInt32
	}
	return int32(product)
}

// GridCell50B810 converts a world position to the path-grid coordinates used
// by GAME.EXE 0050B810. Both products are spilled to binary32 before the
// shared 00419A70 x87 conversion under gameplay's round-toward-zero mode.
func (s *serverAIPaths) GridCell50B810(pos *types.Pointf) (int, int) {
	return int(aiPathGridCell50AFA0(pos.X)), int(aiPathGridCell50AFA0(pos.Y))
}

func aiPathTargetCell50AC20(value float32) uint16 {
	return uint16(aiPathGridCell50AFA0(value))
}

func (s *serverAIPaths) TraversalTargetCell_50AC20(node *AIVisitNode, out *[2]uint16) int32 {
	x := int32(node.CellX)
	y := int32(node.CellY)
	p := s.MapIndex(int(x), int(y))
	if (p.Flags & 0x3C) == 0 {
		return 0
	}
	var pos types.Pointf
	pos.X = float32(float64(x) * 23.0)
	pos.Y = float32(float64(y) * 23.0)
	if p.Flags&AIIndexHole != 0 {
		obj := s.s.Map.LastObjectOfClassInMapCell(pos, object.ClassHole)
		if obj == nil {
			return 0
		}
		if !aiPathHoleDestinationValid50AC20(uintptr(obj.CollideData)) {
			return 0
		}
		if obj.Flags().Has(object.FlagEnabled) {
			data := (*HoleCollideData)(obj.CollideData)
			out[0] = uint16(data.DestinationX / 23)
			out[1] = uint16(data.DestinationY / 23)
			return 1
		}
		return 0
	} else if p.Flags&AIIndexTransporter != 0 {
		obj := s.s.Map.LastObjectOfClassInMapCell(pos, object.ClassTransporter)
		if obj == nil {
			return 0
		}
		targ := obj.TransporterTarget()
		if targ != nil && obj.Flags().Has(object.FlagEnabled) {
			out[0] = aiPathTargetCell50AC20(targ.WorldPosition.X)
			out[1] = aiPathTargetCell50AC20(targ.WorldPosition.Y)
			return 1
		}
		return 0
	} else if p.Flags&AIIndexElevator != 0 {
		obj := s.s.Map.LastObjectOfClassInMapCell(pos, object.ClassElevator)
		if obj == nil {
			return 0
		}
		targ := obj.ElevatorLink()
		if targ != nil && obj.Flags().Has(object.FlagEnabled) {
			out[0] = aiPathTargetCell50AC20(targ.WorldPosition.X)
			out[1] = aiPathTargetCell50AC20(targ.WorldPosition.Y)
			return 1
		}
		return 0
	} else if p.Flags&AIIndexElevatorShaft != 0 {
		obj := s.s.Map.LastObjectOfClassInMapCell(pos, object.ClassElevatorShaft)
		if obj == nil {
			return 0
		}
		targ := obj.ElevatorLink()
		if targ != nil && obj.Flags().Has(object.FlagEnabled) {
			out[0] = aiPathTargetCell50AC20(targ.WorldPosition.X)
			out[1] = aiPathTargetCell50AC20(targ.WorldPosition.Y)
			return 1
		}
		return 0
	} else {
		return 0
	}
}
