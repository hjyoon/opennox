package legacy

import (
	"encoding/binary"
	"image"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/server"
)

func TestMapgenObjectSelection527980(t *testing.T) {
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	for _, name := range []string{"A", "B", "C", "D", "E", "F"} {
		if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	original := snapshotMapgenTileState_4D3C70()
	placement := &world.MapgenWorkspace.Placement
	placement.NextObjectExtent = 54
	limit := int32(world.Types.Count())
	if limit != 7 {
		t.Fatalf("type limit %d, want 7", limit)
	}
	for _, index := range []int32{-1, 0, 1, limit, limit + 1, 1<<31 - 1, -1 << 31} {
		placement.ObjectType = 123
		valid := index >= 0 && index <= limit
		want := uint32(123)
		if valid {
			want = uint32(index)
		}
		if ok := selectMapgenObjectTypeByIndex_527980(index, world); ok != valid || placement.ObjectType != want {
			t.Fatalf("index %d with limit %d: selected %d, ok %v", index, limit, placement.ObjectType, ok)
		}
	}
	selectMapgenObjectTypeByName_527940("C", world)
	if placement.ObjectType == 0 || placement.ObjectType != uint32(world.Types.IndByID("C")) ||
		placement.NextObjectExtent != 54 || snapshotMapgenTileState_4D3C70() != original {
		t.Fatal("selection did not stay in the map's own type slot")
	}
}

func TestMapgenWallHandleLookups(t *testing.T) {
	world := new(server.Server)
	if world.Walls.Init() == 0 {
		t.Fatal("wall init")
	}
	t.Cleanup(world.Walls.Free)
	check := func(h *mapgenWallHandle, tile, direction, variation int32) {
		t.Helper()
		got := [3]int32{h.tileIndex_5272B0(world), h.direction_5272F0(world), h.variation_527330()}
		if want := [3]int32{tile, direction, variation}; got != want {
			t.Fatalf("handle attributes %v, want %v", got, want)
		}
	}
	check(nil, -1, -1, -1)
	h := new(mapgenWallHandle)
	check(h, -1, -1, -1)
	h.wall = &server.Wall{GridX: 10, GridY: 12, Direction: 2, TileIndex: 8, Variation: 17}
	check(h, 0, 0, 17)
	live := world.Walls.CreateAtGrid(image.Pt(10, 12))
	live.TileIndex, live.Direction, live.Variation = 251, 6, 21
	check(h, 251, 6, 17)
	h.wall.GridX = 11
	odd := world.Walls.CreateAtGrid(image.Pt(11, 12))
	odd.TileIndex, odd.Direction = 251, 6
	check(h, 0, 0, 17)
	h.wall.GridX = 10
	live.WallFlags = 0x10
	check(h, 0, 0, 17)
	live.WallFlags = 0x20
	check(h, 0, 0, 17)
}

func TestMapgenTileHandleEraseState_51D6A0(t *testing.T) {
	original := snapshotMapgenTileState_4D3C70()
	t.Cleanup(func() { restoreMapgenTileState_4D3C50(&original) })
	var saved [72]byte
	for i := range 18 {
		binary.LittleEndian.PutUint32(saved[i*4:], uint32(i+7))
	}
	restoreMapgenTileState_4D3C50(&saved)
	empty := mapgenTileHandle{position: mapgenWorldPoint{1, 2}}
	if (*mapgenTileHandle)(nil).erase_51D6A0(nil) || empty.erase_51D6A0(nil) || empty.position != (mapgenWorldPoint{1, 2}) || snapshotMapgenTileState_4D3C70() != saved {
		t.Fatal("empty handle changed state")
	}
	for _, tc := range []struct {
		painted                      int32
		mode                         uint32
		rebuilt, want, rebuildCalled bool
	}{
		{0, 1, false, false, false},
		{1, 1, false, false, true},
		{1, 1, true, true, true},
		{1, 0, false, true, false},
		{1, 2, false, true, false},
	} {
		restoreMapgenTileState_4D3C50(&saved)
		initial := mapgenTileHandle{99, mapgenWorldPoint{1, 2}}
		h := initial
		var paints, rebuilds int
		ok := h.eraseWithBrush(nil, func(pos *mapgenWorldPoint) int32 {
			paints++
			if pos != &h.position || mapgenTileState_97CB60().SelectedTile != 255 {
				t.Fatal("expected NONE at handle position")
			}
			mapgenTileState_97CB60().WallRebuildMode = tc.mode
			return tc.painted
		}, func(pos *mapgenWorldPoint) bool {
			rebuilds++
			if pos != &h.position || paints != 1 {
				t.Fatal("rebuild before paint")
			}
			return tc.rebuilt
		})
		want, state := mapgenTileHandle{}, saved
		if !tc.want {
			want = initial
			binary.LittleEndian.PutUint32(state[:], 255)
			binary.LittleEndian.PutUint32(state[24:], tc.mode)
		}
		if ok != tc.want || paints != 1 || (rebuilds == 1) != tc.rebuildCalled || rebuilds > 1 || h != want || snapshotMapgenTileState_4D3C70() != state {
			t.Fatalf("case %+v: ok %v, calls %d/%d, ref %+v, state %x", tc, ok, paints, rebuilds, h, snapshotMapgenTileState_4D3C70())
		}
	}
}

func TestMapgenTileHandleErasesOnlyItsWorld(t *testing.T) {
	state, cache := snapshotMapgenTileState_4D3C70(), floorCache
	t.Cleanup(func() { restoreMapgenTileState_4D3C50(&state); floorCache = cache })
	world := new(server.Server)
	world.Floor.Init()
	t.Cleanup(world.Floor.Free)
	brush := server.MapgenFloorBrushState{SelectedTile: 7, SelectedVariant: 2}
	world.MapgenWorkspace.FloorBrush = brush
	layer := &world.Floor.Columns()[2][2].Lower
	layer.TileIndex = 7
	h := mapgenTileHandle{1, mapgenWorldPoint{113, 121}}
	if !h.erase_51D6A0(world) || h != (mapgenTileHandle{}) || layer.TileIndex != 255 || world.MapgenWorkspace.FloorBrush != brush || snapshotMapgenTileState_4D3C70() != state {
		t.Fatalf("handle %+v, layer %+v, brush %+v", h, layer, world.MapgenWorkspace.FloorBrush)
	}
	h.token = 2
	if h.erase_51D6A0(world) || h.token != 2 || world.MapgenWorkspace.FloorBrush.SelectedTile != 255 {
		t.Fatal("out-of-bounds paint restored brush or cleared handle")
	}
}

func TestMapPolygonResetClearsSharedVerticesOnlyInDepartingWorld(t *testing.T) {
	world, other := new(server.Server), new(server.Server)
	other.Map.Polygons.EnsureTable().Vertices[1].Active = 1
	table := world.Map.Polygons.EnsureTable()
	table.Vertices[1].Active = 1
	table.NextVertex, table.NextPolygon = 2, 3
	table.VertexRemaps = map[uint32]uint32{7: 1}
	for _, index := range []int{1, 2} {
		table.Records[index].Active = 1
		table.Records[index].VertexCount = 1
		table.VertexIndices[index] = []uint32{1}
		table.ScriptNames[index] = new(server.MapPolygonScriptNames)
	}
	ResetMapPolygonsInWorld_421B10(world)
	for _, index := range []int{1, 2} {
		if table.Records[index].Active != 0 || table.Records[index].VertexCount != 0 || table.VertexIndices[index] != nil || table.ScriptNames[index] != nil {
			t.Fatalf("stale polygon %d", index)
		}
	}
	if table.Vertices[1].Active != 0 || len(table.VertexRemaps) != 0 || table.NextVertex != 1 || table.NextPolygon != 1 || other.Map.Polygons.Table.Vertices[1].Active != 1 {
		t.Fatal("unexpected vertex lifetime on map change")
	}
}
