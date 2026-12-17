package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func aiPathCircleObject50AFA0(class object.Class, flags object.Flags, cellX, cellY int32) *Object {
	base := types.Ptf(float32(cellX)*23, float32(cellY)*23)
	center := types.Ptf(base.X+11.5, base.Y+11.5)
	obj := &Object{
		ObjClass:           class,
		ObjFlags:           flags,
		WorldPosition:      center,
		NextPosition:       center,
		CollisionBoundsMin: base,
		CollisionBoundsMax: base,
	}
	obj.Shape.Kind = ShapeKindCircle
	obj.Shape.Circle.Radius = 1
	obj.Shape.Circle.RadiusSquared = 1
	return obj
}

func TestAIPathCellSamples50AFA0MatchExecutableBits(t *testing.T) {
	want := [9][2]uint32{
		{0x40133333, 0x40133333},
		{0x41380000, 0x40133333},
		{0x41a59999, 0x40133333},
		{0x40133333, 0x41380000},
		{0x41380000, 0x41380000},
		{0x41a59999, 0x41380000},
		{0x40133333, 0x41a59999},
		{0x41380000, 0x41a59999},
		{0x41a59999, 0x41a59999},
	}
	for i, sample := range pathCellSampleOffsets_5C0278 {
		got := [2]uint32{math.Float32bits(sample.X), math.Float32bits(sample.Y)}
		if got != want[i] {
			t.Errorf("sample %d bits = %#x/%#x, want %#x/%#x",
				i, got[0], got[1], want[i][0], want[i][1])
		}
	}
	if got := math.Float32bits(aiPathDangerousMargin50B2C0); got != 0x41380000 {
		t.Fatalf("dangerous margin bits = %#08x, want 0x41380000", got)
	}
}

func TestAIPathGridCell50AFA0UsesX87Rounding(t *testing.T) {
	tests := []struct {
		value float32
		want  int32
	}{
		{11.5, 0},
		{34.5, 1},
		{57.5, 2},
		{80.5, 3},
		{-34.5, -1},
		{float32(math.Inf(1)), math.MinInt32},
		{float32(math.NaN()), math.MinInt32},
	}
	for _, test := range tests {
		if got := aiPathGridCell50AFA0(test.value); got != test.want {
			t.Errorf("cell(%v) = %d, want %d", test.value, got, test.want)
		}
	}
}

func TestAIPathRebuild50AFA0SpecialPriorityAndWaypointRounding(t *testing.T) {
	s := newElevatorStateServer(t)
	paths := &serverAIPaths{s: s}

	hole := &Object{ObjClass: object.ClassHole | object.ClassTransporter, WorldPosition: types.Ptf(34.5, 80.5)}
	transporter := &Object{ObjClass: object.ClassTransporter, WorldPosition: types.Ptf(103.5, 126.5)}
	elevator := &Object{ObjClass: object.ClassElevator, WorldPosition: types.Ptf(149.5, 172.5)}
	shaft := &Object{ObjClass: object.ClassElevatorShaft, WorldPosition: types.Ptf(195.5, 218.5)}
	doorHole := &Object{ObjClass: object.ClassDoor | object.ClassHole, WorldPosition: types.Ptf(241.5, 241.5)}
	hole.ObjNext = transporter
	transporter.ObjNext = elevator
	elevator.ObjNext = shaft
	shaft.ObjNext = doorHole
	s.Objs.List = hole
	s.WPs.List = &Waypoint{WorldPosition: types.Ptf(264.5, 287.5), LinkFlags: 0x80}

	paths.RebuildPathMapIndex_50AFA0()

	tests := []struct {
		x, y int
		want AIMapIndexFlags
	}{
		{1, 3, AIIndexHole},
		{4, 5, AIIndexTransporter},
		{6, 7, AIIndexElevator},
		{8, 9, AIIndexElevatorShaft},
		{10, 10, 0},
		{11, 12, AIIndexWaypoint},
	}
	for _, test := range tests {
		if got := paths.MapIndex(test.x, test.y).Flags; got != test.want {
			t.Errorf("cell (%d,%d) flags = %#x, want %#x", test.x, test.y, got, test.want)
		}
	}
}

func TestAIPathRebuild50AFA0ReadsNativeObjectFlags(t *testing.T) {
	wantOffset := uintptr(16)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantOffset = 20
	}
	if got := unsafe.Offsetof(Object{}.ObjFlags); got != wantOffset {
		t.Fatalf("native ObjFlags offset = %d, want %d", got, wantOffset)
	}
	s := newElevatorStateServer(t)
	paths := &serverAIPaths{s: s}

	skipped := aiPathCircleObject50AFA0(object.ClassImmobile, object.FlagNoCollide, 20, 20)
	skipped.ObjSubClass = 0
	short := aiPathCircleObject50AFA0(object.ClassImmobile, object.FlagShort, 22, 22)
	short.ObjSubClass = 0
	skipped.ObjNext = short
	s.Objs.List = skipped

	paths.RebuildPathMapIndex_50AFA0()

	if got := paths.MapIndex(20, 20).Flags; got != 0 {
		t.Fatalf("no-collide object flags = %#x, want 0", got)
	}
	if got := paths.MapIndex(22, 22).Flags; got != AIIndexOccupied {
		t.Fatalf("short object flags = %#x, want %#x", got, AIIndexOccupied)
	}
}

func TestAIPathIndexObject50B2C0NativeFlagsAndClasses(t *testing.T) {
	paths := &serverAIPaths{obstacleGeneration_81AE88: 77}

	obstacle := aiPathCircleObject50AFA0(object.ClassObstacle, 0, 30, 30)
	paths.IndexObject(obstacle)
	cell := paths.MapIndex(30, 30)
	if cell.ObstacleGeneration != 77 || cell.Flags != AIIndexObject|AIIndexObjectTall {
		t.Fatalf("obstacle generation/flags = %d/%#x, want 77/%#x",
			cell.ObstacleGeneration, cell.Flags, AIIndexObject|AIIndexObjectTall)
	}

	short := aiPathCircleObject50AFA0(object.ClassObstacle, object.FlagShort, 32, 32)
	short.ObjSubClass = 0
	paths.IndexObject(short)
	if got := paths.MapIndex(32, 32).Flags; got != AIIndexObject {
		t.Fatalf("short obstacle flags = %#x, want %#x", got, AIIndexObject)
	}

	skipped := aiPathCircleObject50AFA0(object.ClassObstacle, object.FlagNoCollide, 34, 34)
	skipped.ObjSubClass = 0
	paths.IndexObject(skipped)
	if got := paths.MapIndex(34, 34).Flags; got != 0 {
		t.Fatalf("no-collide obstacle flags = %#x, want 0", got)
	}

	fire := aiPathCircleObject50AFA0(object.ClassFire, object.FlagBelow, 36, 36)
	paths.IndexObject(fire)
	if got := paths.MapIndex(36, 36).Flags; got != AIIndexFire {
		t.Fatalf("fire flags = %#x, want %#x", got, AIIndexFire)
	}
}

func TestAIPathObstacleProbes50AFA0And50B2C0(t *testing.T) {
	s := newElevatorStateServer(t)
	paths := &serverAIPaths{s: s}
	for _, tc := range []struct {
		name       string
		x, y       int32
		centerBits [2]uint32
		occupied   bool
	}{
		{"sample on circle perimeter", 20, 41, [2]uint32{0x43efd999, 0x4470eccc}, true},
		{"sample outside circle perimeter", 21, 208, [2]uint32{0x43f6c000, 0x4596259a}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			obj := aiPathCircleObject50AFA0(object.ClassObstacle, 0, tc.x, tc.y)
			center := types.Ptf(math.Float32frombits(tc.centerBits[0]), math.Float32frombits(tc.centerBits[1]))
			obj.WorldPosition, obj.NextPosition = center, center
			obj.UpdateColliderAtCurrentPosition_4E7290()

			cell := paths.MapIndex(int(tc.x), int(tc.y))
			paths.obstacleGeneration_81AE88 = 73
			*cell = AIMapIndexNode{VisitedGeneration: 41, ObstacleGeneration: 61, Flags: AIIndexWaypoint}
			want := *cell
			if tc.occupied {
				want.ObstacleGeneration = 73
				want.Flags |= AIIndexObject | AIIndexObjectTall
			}
			paths.IndexObject(obj)
			if *cell != want {
				t.Fatalf("dynamic path cell = %+v, GAME.EXE %+v", *cell, want)
			}

			obj.ObjClass = object.ClassImmobile
			s.Objs.List = obj
			paths.RebuildPathMapIndex_50AFA0()
			want = AIMapIndexNode{}
			if tc.occupied {
				want.Flags = AIIndexOccupied | AIIndexOccupiedTall
			}
			if *cell != want {
				t.Fatalf("rebuilt path cell = %+v, GAME.EXE %+v", *cell, want)
			}
		})
	}
}

func TestAIPathIndexObject50B2C0RestoresNativeDangerousGeometry(t *testing.T) {
	paths := &serverAIPaths{obstacleGeneration_81AE88: 91}
	obj := aiPathCircleObject50AFA0(object.ClassObstacle|object.ClassDangerous, 0, 40, 40)
	obj.Shape.Circle.Radius = 2.25
	obj.Shape.Circle.RadiusSquared = 2.25 * 2.25
	obj.CollisionHeightMin = math.Float32frombits(0x41234567)
	obj.CollisionHeightMax = math.Float32frombits(0x42345678)
	obj.UpdateColliderAtCurrentPosition_4E7290()
	wantShape := obj.Shape
	wantZ1, wantZ2 := obj.CollisionHeightMin, obj.CollisionHeightMax
	wantP1, wantP2 := obj.CollisionBoundsMin, obj.CollisionBoundsMax

	paths.IndexObject(obj)

	if obj.Shape != wantShape || math.Float32bits(obj.CollisionHeightMin) != math.Float32bits(wantZ1) ||
		math.Float32bits(obj.CollisionHeightMax) != math.Float32bits(wantZ2) {
		t.Fatalf("dangerous geometry was not restored: shape=%+v z=%#x/%#x",
			obj.Shape, math.Float32bits(obj.CollisionHeightMin), math.Float32bits(obj.CollisionHeightMax))
	}
	if obj.CollisionBoundsMin != wantP1 || obj.CollisionBoundsMax != wantP2 {
		t.Fatalf("restored collider = %v..%v, want %v..%v",
			obj.CollisionBoundsMin, obj.CollisionBoundsMax, wantP1, wantP2)
	}
	if got := paths.MapIndex(40, 40); got.ObstacleGeneration != 91 || got.Flags&AIIndexObject == 0 {
		t.Fatalf("dangerous cell generation/flags = %d/%#x, want generation 91 and object bit",
			got.ObstacleGeneration, got.Flags)
	}
}

func TestAIPathExpandDangerousShape50B2C0MatchesX87CirclePrecision(t *testing.T) {
	shape := Shape{Kind: ShapeKindCircle}
	shape.Circle.Radius = math.Float32frombits(0x3f000006)

	aiPathExpandDangerousShape50B2C0(&shape)

	if got := math.Float32bits(shape.Circle.Radius); got != 0x41400000 {
		t.Fatalf("expanded radius bits = %#08x, want 0x41400000", got)
	}
	if got := math.Float32bits(shape.Circle.RadiusSquared); got != 0x43100000 {
		t.Fatalf("expanded radius squared bits = %#08x, want x87 result 0x43100000", got)
	}
	// The original toward-zero result above no longer distinguishes a
	// retained sum from its rounded radius. Also retain the independently
	// executed original cancellation witness: its squared value differs
	// from squaring the stored binary32 radius.
	shape = Shape{Kind: ShapeKindCircle}
	shape.Circle.Radius = math.Float32frombits(0x80000001)
	aiPathExpandDangerousShape50B2C0(&shape)
	if got := math.Float32bits(shape.Circle.Radius); got != 0x4137ffff {
		t.Fatalf("expanded cancellation radius = %08x, want original 4137ffff", got)
	}
	if got := math.Float32bits(shape.Circle.RadiusSquared); got != 0x43043fff {
		t.Fatalf("retained cancellation square = %08x, want original 43043fff", got)
	}
	spilled := shapeBoxSpill428270(monsterMoveToRunSquareChop53_544434(float64(shape.Circle.Radius)))
	if got := math.Float32bits(spilled); got != 0x43043ffe {
		t.Fatalf("spilled-radius square = %08x, want 43043ffe", got)
	}

}

func TestAIPathExpandDangerousShape50B2C0RecalculatesBox(t *testing.T) {
	shape := Shape{Kind: ShapeKindBox}
	shape.Box.Width = 13.25
	shape.Box.Height = 7.75
	shape.Box.Calc()
	want := shape
	want.Box.Width += 2 * aiPathDangerousMargin50B2C0
	want.Box.Height += 2 * aiPathDangerousMargin50B2C0
	want.Box.Calc()

	aiPathExpandDangerousShape50B2C0(&shape)

	if shape != want {
		t.Fatalf("expanded box = %+v, want recalculated %+v", shape.Box, want.Box)
	}
}
