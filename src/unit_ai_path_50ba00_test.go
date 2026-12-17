package opennox

import (
	"image"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func TestAIPathGridCell50BA00UsesBinary32X87Conversion(t *testing.T) {
	s := &Server{Server: new(server.Server)}
	tests := []struct {
		name string
		pos  types.Pointf
		want ntype.Point32
	}{
		{name: "positive ties", pos: types.Ptf(34.5, 57.5), want: ntype.Point32{X: 1, Y: 2}},
		{name: "negative ties", pos: types.Ptf(-34.5, -57.5), want: ntype.Point32{X: -1, Y: -2}},
		{name: "invalid", pos: types.Ptf(float32(math.NaN()), float32(math.Inf(1))), want: ntype.Point32{X: math.MinInt32, Y: math.MinInt32}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := s.aiPathGridCell50BA00(&test.pos)
			if got.X != test.want.X || got.Y != test.want.Y {
				t.Fatalf("grid(%v) = (%d, %d), want (%d, %d)", test.pos, got.X, got.Y, test.want.X, test.want.Y)
			}
		})
	}
}

func TestSetDetailedCreaturePath50D220RefreshAndStatusByte(t *testing.T) {
	s := &Server{Server: new(server.Server)}
	if s.Walls.Init() == 0 {
		t.Fatal("cannot initialize the wall grid")
	}
	t.Cleanup(s.Walls.Free)
	s.AI.Paths.Init(s.Server)
	t.Cleanup(s.AI.Paths.Free)
	oldTarget := types.Ptf(138, 161)
	destination := types.Ptf(200, 202)
	update := &server.MonsterUpdateData{
		DetailedPathCount:  1,
		DetailedPathIndex:  1,
		DetailedPathTarget: oldTarget,
		DetailedPathFrame:  92,
		DetailedPathStatus: 0x8b7c6d02,
		PathTraversalCount: 3,
	}
	update.DetailedPathPoints[0] = oldTarget
	creature := &server.Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(199, 201), UpdateData: unsafe.Pointer(update)}

	s.SetFrame(101)
	s.SetDetailedCreaturePath_50D220(creature, &destination)
	if update.DetailedPathIndex != 0 || update.DetailedPathCount != 0 || update.DetailedPathStatus != 0x8b7c6d01 {
		t.Fatalf("deferred path cursor, count and status = %d, %d, %#x", update.DetailedPathIndex, update.DetailedPathCount, update.DetailedPathStatus)
	}
	if update.DetailedPathFrame != 92 || update.DetailedPathTarget != oldTarget ||
		update.DetailedPathPoints[0] != oldTarget || update.PathTraversalCount != 3 {
		t.Fatal("the deferred path changed the previous target, frame, points, or traversal")
	}

	s.SetFrame(102)
	s.SetDetailedCreaturePath_50D220(creature, &destination)
	if update.DetailedPathFrame != 102 || update.DetailedPathTarget != destination ||
		update.DetailedPathCount != 1 || update.DetailedPathPoints[0] != destination || update.PathTraversalCount != 0 {
		t.Fatalf("refreshed path frame, target, count, point and traversal = %d, %v, %d, %v, %d",
			update.DetailedPathFrame, update.DetailedPathTarget, update.DetailedPathCount, update.DetailedPathPoints[0], update.PathTraversalCount)
	}
	if update.DetailedPathStatus != 0x8b7c6d00 || update.DetailedPathResult() != server.DetailedPathComplete {
		t.Fatalf("successful search wrote status word %#x", update.DetailedPathStatus)
	}
}

func TestAIPathDoorDirectionMask50BA00UsesNativeObjectFlags(t *testing.T) {
	obj := &server.Object{ObjSubClass: math.MaxUint32, ObjFlags: 0}
	if got := aiPathDoorDirectionMask50BA00(obj); got != 0xD8 {
		t.Fatalf("ground mask = %#x, want 0xd8", got)
	}

	obj.ObjSubClass = 0
	obj.ObjFlags = object.FlagAirborne
	if got := aiPathDoorDirectionMask50BA00(obj); got != 0x98 {
		t.Fatalf("airborne mask = %#x, want 0x98", got)
	}

	if unsafe.Sizeof(uintptr(0)) == 8 {
		if got, want := unsafe.Offsetof(obj.ObjSubClass), uintptr(16); got != want {
			t.Fatalf("native ObjSubClass offset = %d, want %d", got, want)
		}
		if got, want := unsafe.Offsetof(obj.ObjFlags), uintptr(20); got != want {
			t.Fatalf("native ObjFlags offset = %d, want %d", got, want)
		}
	}
}

func TestAIPathSearch50BA00UsesNativeEightNeighborTable(t *testing.T) {
	want := [...]ntype.Point32{
		{X: 1, Y: 0},
		{X: 0, Y: -1},
		{X: -1, Y: 0},
		{X: 0, Y: 1},
		{X: 1, Y: 1},
		{X: -1, Y: -1},
		{X: -1, Y: 1},
		{X: 1, Y: -1},
	}
	if pathNeighborOffsets_5C02E8 != want {
		t.Fatalf("AI path neighbor offsets = %v, want %v", pathNeighborOffsets_5C02E8, want)
	}
}

func TestAIPathSearch50BA00BlockedStartAndDiagonalWall(t *testing.T) {
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Close)
	if s.Walls.Init() == 0 {
		t.Fatal("cannot initialize the wall grid")
	}
	t.Cleanup(s.Walls.Free)
	s.AI.Paths.Init(s.Server)
	t.Cleanup(s.AI.Paths.Free)
	s.Rand.Logic.Reset(93)

	origin := types.Ptf(195.5, 195.5)
	target := types.Ptf(264.5, 241.5)
	update := new(server.MonsterUpdateData)
	creature := &server.Object{
		ObjClass: object.ClassMonster, ObjFlags: object.FlagAirborne,
		WorldPosition: origin, UpdateData: unsafe.Pointer(update),
	}
	s.AI.Paths.MapIndex(8, 8).Flags = server.AIIndexOccupiedTall
	wall := s.Walls.CreateAtGrid(image.Pt(8, 9))
	if wall == nil {
		t.Fatal("cannot create diagonal wall")
	}
	wall.Direction = 2
	var visited []image.Point
	s.searchCreaturePath_50BA00(false, creature, &origin, &target, func(_ *server.Object, x, y int) bool {
		visited = append(visited, image.Pt(x, y))
		return x >= 9
	}, 10)
	wantPath := []types.Pointf{
		types.Ptf(204.7, 195.5), types.Ptf(227.7, 204.7), types.Ptf(250.7, 227.7), target,
	}
	if got := s.AI.Paths.WorkingPathPoints_50CB10(); !slices.Equal(got, wantPath) {
		t.Fatalf("path = %v, want %v", got, wantPath)
	}
	if result, index := s.AI.Paths.ReadDetailedSearchResult_50CAF0(), s.Rand.Logic.Index(); result != server.DetailedPathComplete || index != 107 {
		t.Fatalf("result = %d, random index = %d, want complete at index 107", result, index)
	}
	wantVisits := []image.Point{
		image.Pt(8, 8), image.Pt(6, 7), image.Pt(6, 9), image.Pt(6, 8), image.Pt(8, 6),
		image.Pt(7, 6), image.Pt(9, 6), image.Pt(10, 7), image.Pt(10, 8), image.Pt(10, 9),
		image.Pt(10, 6), image.Pt(6, 6), image.Pt(6, 6), image.Pt(10, 6), image.Pt(10, 9),
		image.Pt(10, 8), image.Pt(10, 7), image.Pt(9, 6), image.Pt(7, 6), image.Pt(8, 6),
		image.Pt(6, 8), image.Pt(6, 9), image.Pt(6, 7), image.Pt(11, 7), image.Pt(9, 5),
		image.Pt(11, 5), image.Pt(11, 6), image.Pt(10, 5), image.Pt(10, 10), image.Pt(9, 10),
		image.Pt(11, 8), image.Pt(11, 9), image.Pt(8, 5), image.Pt(12, 10), image.Pt(12, 8),
		image.Pt(12, 9), image.Pt(12, 7), image.Pt(8, 10), image.Pt(9, 11), image.Pt(10, 11),
		image.Pt(8, 11),
	}
	if !slices.Equal(visited, wantVisits) {
		t.Fatalf("predicate visits = %v, want %v", visited, wantVisits)
	}
}

func TestAIPathSearch50BA00TraversesTwoHoles(t *testing.T) {
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Close)
	if s.Walls.Init() == 0 {
		t.Fatal("cannot initialize the wall grid")
	}
	t.Cleanup(s.Walls.Free)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.AI.Paths.Init(s.Server)
	t.Cleanup(s.AI.Paths.Free)
	s.Rand.Logic.Reset(93)

	for _, link := range []struct {
		cell        image.Point
		destination image.Point
		netCode     uint32
	}{
		{image.Pt(8, 8), image.Pt(80, 87), 777},
		{image.Pt(80, 87), image.Pt(160, 160), 888},
	} {
		pos := types.Ptf(float32(link.cell.X*23)+2.5, float32(link.cell.Y*23)+2.5)
		hole := &server.Object{
			ObjClass: object.ClassHole, ObjFlags: object.FlagActive | object.FlagEnabled,
			WorldPosition: pos, NextPosition: pos, NetCode: link.netCode,
			CollideData: unsafe.Pointer(&server.HoleCollideData{
				DestinationX: int32(link.destination.X*23 + 2),
				DestinationY: int32(link.destination.Y*23 + 2),
			}),
		}
		hole.Shape.Kind = server.ShapeKindCircle
		hole.Shape.Circle.Radius = 1
		hole.Shape.Circle.RadiusSquared = 1
		s.Map.AddObjectToIndex(hole)
		s.AI.Paths.MapIndex(link.cell.X, link.cell.Y).Flags = server.AIIndexHole
	}

	start, target := types.Ptf(195.5, 195.5), types.Ptf(3690.25, 3693.75)
	update := new(server.MonsterUpdateData)
	creature := &server.Object{ObjClass: object.ClassMonster, WorldPosition: start, UpdateData: unsafe.Pointer(update)}
	s.searchCreaturePath_50BA00(false, creature, &start, &target, nil, 3)

	// GAME.EXE reconstructs the path forward and records the link IDs from the destination.
	wantPath := []types.Pointf{types.Ptf(186.5, 186.5), types.Ptf(1842.5, 2003.5), target}
	if got := s.AI.Paths.WorkingPathPoints_50CB10(); !slices.Equal(got, wantPath) {
		t.Fatalf("path = %v, want %v", got, wantPath)
	}
	if codes := update.PathTraversalNetCodes[:update.PathTraversalCount]; !slices.Equal(codes, []uint32{888, 777}) {
		t.Fatalf("traversal codes = %v, want [888 777]", codes)
	}
	if result, index := s.AI.Paths.ReadDetailedSearchResult_50CAF0(), s.Rand.Logic.Index(); result != server.DetailedPathComplete || index != 119 {
		t.Fatalf("result = %d, random index = %d, want complete at index 119", result, index)
	}
}

func TestAIWaypointSearchGridCell50CB20UsesBinary32X87Conversion(t *testing.T) {
	s := &Server{Server: new(server.Server)}
	tests := []struct {
		name string
		pos  types.Pointf
		want ntype.Point32
	}{
		{name: "positive ties", pos: types.Ptf(34.5, 57.5), want: ntype.Point32{X: 1, Y: 2}},
		{name: "negative ties", pos: types.Ptf(-34.5, -57.5), want: ntype.Point32{X: -1, Y: -2}},
		{name: "invalid", pos: types.Ptf(float32(math.NaN()), float32(math.Inf(-1))), want: ntype.Point32{X: math.MinInt32, Y: math.MinInt32}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := s.aiPathGridCell50CB20(&test.pos)
			if got != test.want {
				t.Fatalf("waypoint grid(%v) = %v, want %v", test.pos, got, test.want)
			}
		})
	}
}

func TestAIWaypointSearch50CB20UsesNativeFourNeighborTable(t *testing.T) {
	want := [...]ntype.Point32{
		{X: 1, Y: 0},
		{X: 0, Y: -1},
		{X: -1, Y: 0},
		{X: 0, Y: 1},
	}
	if waypointNeighborOffsets_5C0328 != want {
		t.Fatalf("AI waypoint neighbor offsets = %v, want %v", waypointNeighborOffsets_5C0328, want)
	}

	origin := ntype.Point32{X: 0, Y: 0}
	wantNeighbors := [...]ntype.Point32{
		{X: 1, Y: 0},
		{X: 0, Y: -1},
		{X: -1, Y: 0},
		{X: 0, Y: 1},
	}
	for i, off := range waypointNeighborOffsets_5C0328 {
		got := ntype.Point32{X: origin.X + off.X, Y: origin.Y + off.Y}
		if got != wantNeighbors[i] {
			t.Fatalf("AI waypoint neighbor %d = %v, want %v", i, got, wantNeighbors[i])
		}
	}
}

func TestAIPathTileProbe50C830UsesNativeFourPointTable(t *testing.T) {
	wantOffsets := [...]types.Pointf{
		{X: 11.5, Y: 0},
		{X: 23, Y: 11.5},
		{X: 0, Y: 11.5},
		{X: 11.5, Y: 23},
	}
	if pathTerrainProbeOffsets_5C02C8 != wantOffsets {
		t.Fatalf("AI tile probe offsets = %v, want %v", pathTerrainProbeOffsets_5C02C8, wantOffsets)
	}
	wantBits := [...][2]uint32{
		{0x41380000, 0x00000000},
		{0x41b80000, 0x41380000},
		{0x00000000, 0x41380000},
		{0x41380000, 0x41b80000},
	}
	for i, p := range pathTerrainProbeOffsets_5C02C8 {
		if got := [2]uint32{math.Float32bits(p.X), math.Float32bits(p.Y)}; got != wantBits[i] {
			t.Fatalf("AI tile probe offset %d bits = %#x, want %#x", i, got, wantBits[i])
		}
	}

	wantPoints := [...]types.Pointf{
		{X: 172.5, Y: -69},
		{X: 184, Y: -57.5},
		{X: 161, Y: -57.5},
		{X: 172.5, Y: -46},
	}
	var gotPoints []types.Pointf
	if got := aiPathTileProbe50C830(7, -3, func(p types.Pointf) int {
		gotPoints = append(gotPoints, p)
		return 0
	}); got != 1 {
		t.Fatalf("clear AI tile probes = %d, want 1", got)
	}
	if len(gotPoints) != len(wantPoints) {
		t.Fatalf("AI tile probe count = %d, want %d", len(gotPoints), len(wantPoints))
	}
	for i, want := range wantPoints {
		if gotPoints[i] != want {
			t.Fatalf("AI tile probe %d = %v, want %v", i, gotPoints[i], want)
		}
	}
}

func TestAIPathTileProbe50C830StopsAtBlockingTile(t *testing.T) {
	for block := 0; block < 4; block++ {
		seen := 0
		got := aiPathTileProbe50C830(0, 0, func(types.Pointf) int {
			cur := seen
			seen++
			if cur == block {
				return 6
			}
			return 0
		})
		if got != 0 {
			t.Fatalf("blocking probe %d result = %d, want 0", block, got)
		}
		if seen != block+1 {
			t.Fatalf("blocking probe %d visited %d probes, want %d", block, seen, block+1)
		}
	}
}

func TestAIPathPreCheckWallStep50C8D0PreservesX87AxisAndSignRules(t *testing.T) {
	tests := []struct {
		name string
		pos  types.Pointf
		cell ntype.Point32
		want ntype.Point32
	}{
		{name: "positive X dominates", pos: types.Ptf(70, 82), cell: ntype.Point32{X: 2, Y: 3}, want: ntype.Point32{X: 3, Y: 3}},
		{name: "negative X dominates", pos: types.Ptf(40, 82), cell: ntype.Point32{X: 2, Y: 3}, want: ntype.Point32{X: 1, Y: 3}},
		{name: "positive Y dominates", pos: types.Ptf(58, 100), cell: ntype.Point32{X: 2, Y: 3}, want: ntype.Point32{X: 2, Y: 4}},
		{name: "negative Y dominates", pos: types.Ptf(58, 70), cell: ntype.Point32{X: 2, Y: 3}, want: ntype.Point32{X: 2, Y: 2}},
		{name: "axis tie selects Y", pos: types.Ptf(67.5, 90.5), cell: ntype.Point32{X: 2, Y: 3}, want: ntype.Point32{X: 2, Y: 4}},
		{name: "zero tie decrements Y", pos: types.Ptf(57.5, 80.5), cell: ntype.Point32{X: 2, Y: 3}, want: ntype.Point32{X: 2, Y: 2}},
		{name: "truncated Y delta avoids a false edge tie", pos: types.Ptf(46, 0x1p-22), cell: ntype.Point32{X: 2}, want: ntype.Point32{X: 1}},
		{name: "retained X delta follows the edge instead of leaving the grid", pos: types.Ptf(0x1p-22, 46), cell: ntype.Point32{Y: 2}, want: ntype.Point32{Y: 1}},
		{name: "NaN X selects and decrements X", pos: types.Ptf(float32(math.NaN()), 80.5), cell: ntype.Point32{X: 2, Y: 3}, want: ntype.Point32{X: 1, Y: 3}},
		{name: "NaN Y selects positive X", pos: types.Ptf(70, float32(math.NaN())), cell: ntype.Point32{X: 2, Y: 3}, want: ntype.Point32{X: 3, Y: 3}},
		{name: "both positive infinity tie selects Y", pos: types.Ptf(float32(math.Inf(1)), float32(math.Inf(1))), cell: ntype.Point32{}, want: ntype.Point32{Y: 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			obj := &server.Object{WorldPosition: test.pos}
			got := test.cell
			aiPathPreCheckWallStep50C8D0(obj, &got)
			if got != test.want {
				t.Fatalf("precheck step at %v from %v = %v, want %v", test.cell, test.pos, got, test.want)
			}
		})
	}
}

func TestAIPathPreCheckWallStep50C8D0PreservesBinary32YSpills(t *testing.T) {
	const maxCell = int32(math.MaxInt32)
	exactCenter := float64(maxCell)*23.0 + 11.5
	roundedCenter := float32(exactCenter)
	if float64(roundedCenter) <= exactCenter {
		t.Fatalf("test fixture needs an upward binary32 center rounding: exact=%v rounded=%v", exactCenter, roundedCenter)
	}

	obj := &server.Object{WorldPosition: types.Ptf(11.5, roundedCenter)}
	cell := ntype.Point32{Y: maxCell}
	aiPathPreCheckWallStep50C8D0(obj, &cell)
	// GAME.EXE truncates the center below the input value and increments Y.
	// At this signed DWORD boundary the increment wraps to MinInt32.
	if want := (ntype.Point32{Y: math.MinInt32}); cell != want {
		t.Fatalf("binary32-spilled Y center step = %v, want %v", cell, want)
	}

	if unsafe.Sizeof(uintptr(0)) == 8 {
		if got, want := unsafe.Offsetof(server.Object{}.WorldPosition), uintptr(60); got != want {
			t.Fatalf("native Object.PosVec offset = %d, want %d", got, want)
		}
	}
}
