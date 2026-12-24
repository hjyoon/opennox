package legacy

import (
	"encoding/binary"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenWallBrush526E60UsesPE32SelectionAndPlacement(t *testing.T) {
	InitBlobData()
	preserveMapgenWorkspaceSettings(t)
	world := newMapgenTestWallGrid(t)
	names := [...]string{"stone", "none", "SaNd", "STONE", "cÉment"}
	for _, name := range names {
		// Include the name and 14 settings bytes, aligned brick count, and empty
		// sound names and period. Each direction then has an aligned empty count.
		headerSize := (4 + 1 + len(name) + 14 + 7) &^ 7
		entrySize := headerSize + 16 + 8*int(server.WallDirLeftHalfArrowUp-server.WallDirUp+1)
		data, _ := alloc.Make([]byte(nil), entrySize+4)
		data[4] = byte(len(name))
		copy(data[5:], name)
		binary.LittleEndian.PutUint32(data[entrySize:], 0x454e4420)
		file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
		t.Cleanup(file.Free)
		if err := world.Walls.ReadWall(file); err != nil {
			t.Fatal(err)
		}
	}
	fields := memmap.PtrT[[3]uint32](0x973F18, 0x97CB84-0x973F18)
	*fields = [3]uint32{0xAB000002, 0x55000001, 0xFF000006}
	PlatformTicks = func() uint64 { return 983 }
	resetMapgenWorkspaceSettings_4D39FA()
	if *fields != ([3]uint32{}) || mapgenTileState_97CB60().RepeatWalls != 1 || mapgenTileState_97CB60().MergeWalls != 1 {
		t.Fatalf("reset brush = %#x, repeat = %d, merge = %d", *fields, mapgenTileState_97CB60().RepeatWalls, mapgenTileState_97CB60().MergeWalls)
	}
	for _, tc := range []struct {
		name  string
		found int
		index uint32
	}{
		{"StOnE", 1, 3}, {"SAND", 1, 2}, {"NoNe", 1, 255},
		{"missing", 0, 0}, {"cÉment", 1, 4}, {"cément", 0, 0},
	} {
		fields[0] = 0xF000FFFF
		if got := SelectMapgenWallDefinition_526CA0(tc.name); got != tc.found || fields[0] != tc.index {
			t.Errorf("select %q = %d, tile = %d, want %d and %d", tc.name, got, fields[0], tc.found, tc.index)
		}
	}
	for _, tc := range []struct {
		direction legacyInt32
		ok        legacyInt32
		selected  uint32
	}{{-1, 0, 0}, {0, 1, 0}, {1, 1, 1}, {14, 1, 14}, {15, 0, 0}, {0x101, 0, 0}} {
		fields[1] = 0xBADBAD00
		if got := selectMapgenWallDirection_526D50(tc.direction, nil); got != tc.ok || fields[1] != tc.selected {
			t.Errorf("direction %d = %d, selected %d, want %d and %d", tc.direction, got, fields[1], tc.ok, tc.selected)
		}
	}

	definition := world.Walls.DefByInd(2)
	for _, at := range []struct {
		point mapgenWaypointPoint
		grid  image.Point
	}{
		{mapgenWaypointPoint{}, image.Pt(128, 128)},
		{mapgenWaypointPoint{y: 32.526913}, image.Pt(129, 129)},
	} {
		for _, tc := range []struct {
			name             string
			existing         bool
			repeat, merge    uint32
			selected, manual uint32
			period, count    byte
			direction        byte
		}{
			{"new, explicit", false, 0, 1, 0, 3, 5, 5, 0},
			{"new, clamped", false, 0, 0, 0, 6, 5, 5, 0},
			{"existing, clamped", true, 0, 0, 1, 6, 5, 5, 1},
			{"existing, merged", true, 1, 1, 1, 0, 5, 5, 2},
			{"new, repeated", false, 1, 1, 1, 0, 5, 5, 1},
			{"existing, repeat mode 2", true, 2, 0, 1, 6, 5, 2, 1},
			{"new, zero period", false, 1, 0, 1, 0, 0, 5, 1},
		} {
			world.Walls.Reset()
			if tc.existing {
				w := world.Walls.CreateAtGrid(at.grid)
				w.Direction, w.TileIndex, w.Variation, w.WallFlags = 0, 9, 9, 0x03
			}
			*fields = [3]uint32{0xAB000002, 0x55000000 | tc.selected, 0xFF000000 | tc.manual}
			mapgenTileState_97CB60().RepeatWalls, mapgenTileState_97CB60().MergeWalls = tc.repeat, tc.merge
			definition.VariationPeriod = tc.period
			definition.VariationCounts[0][tc.direction] = tc.count
			result := placeMapgenWall_526E60(&at.point.x, nil)
			w := world.Walls.GetWallAtGridRaw(at.grid)
			variation := byte(tc.manual)
			if tc.repeat != 0 {
				variation = 0
				if tc.period != 0 {
					variation = byte(at.grid.X) % tc.period
				}
			}
			if variation >= tc.count {
				variation = 0
			}
			if result != 1 || w == nil || w.TileIndex != 2 || w.Direction != tc.direction ||
				w.Variation != variation || w.WallFlags != wall.Flag8 {
				t.Errorf("%s at %v = %d, %+v, want tile 2, direction %d, variation %d, flags %#x",
					tc.name, at.grid, result, w, tc.direction, variation, uint8(wall.Flag8))
			}
		}
	}
	fields[0] = 0xff
	if got := placeMapgenWall_526E60(nil, nil); got != 1 {
		t.Errorf("NONE brush with no point = %d, want 1", got)
	}
	fields[0] = 0x100ff
	if got := placeMapgenWall_526E60(nil, nil); got != 0 {
		t.Errorf("brush with only the low byte set to 0xff = %d, want 0", got)
	}
}
