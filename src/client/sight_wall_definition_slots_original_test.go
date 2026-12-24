package client

import (
	_ "embed"
	"encoding/json"
	"image"
	"slices"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 004962A3–004963BD with the definition count at 00611C28 set to zero.
// The samples record wall flags and the 004754C0 and 00497C40 arguments.
//
//go:embed testdata/sight_wall_definition_slots_original.json
var sightWallDefinitionSlotsOriginal []byte

type sightWallDefinitionSlotCase struct {
	Name        string
	Index       byte
	Flags       uint32
	Initial     wall.Flags
	Orientation byte
	Center      [2]int
	Grid        [2]int
	Queue       [][2]int
	Occluders   [][3]int
	After       wall.Flags
}

func TestSightWallDefinitionSlotsAgainstGAMEEXE(t *testing.T) {
	var cases []sightWallDefinitionSlotCase
	if err := json.Unmarshal(sightWallDefinitionSlotsOriginal, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 8 {
		t.Fatalf("native wall sight samples = %d, want 8", len(cases))
	}
	// GAME.EXE 0049636A uses an unsigned byte to select the segment mask.
	// The pending span list visits the emitted segments in reverse order.
	cases = append(cases, sightWallDefinitionSlotCase{
		Name:        "wall direction with high bit",
		Flags:       server.WallDefBlocksSight,
		Orientation: 0x80,
		Center:      [2]int{274, 283},
		Grid:        [2]int{14, 14},
		Occluders:   [][3]int{{14, 14, 4}, {14, 14, 1}},
	})
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	if world.Walls.InitHigh() == 0 {
		t.Fatal("cannot initialize the wall grid")
	}
	t.Cleanup(world.Walls.Free)
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			world.Walls.Reset()
			grid := image.Pt(sample.Grid[0], sample.Grid[1])
			cell := world.Walls.CreateAtGrid(grid)
			if cell == nil {
				t.Fatal("cannot create the test wall")
			}
			cell.TileIndex = sample.Index
			cell.Direction = sample.Orientation
			cell.WallFlags = sample.Initial
			world.Walls.DefinitionSlot_410D40(int(sample.Index)).Flags = sample.Flags
			if loaded := len(world.Walls.Defs()); loaded != 0 {
				t.Fatalf("loaded wall definitions = %d, want 0", loaded)
			}

			origin := grid.Mul(common.GridStep)
			viewport := noxrender.Viewport{World: image.Rectangle{Min: origin, Max: origin}}
			sight := clientSight{sightViewCenter_6FD938: image.Pt(sample.Center[0], sample.Center[1])}
			sight.initSightAnglesBySlope_4CA860()
			var spans [4]SightObject
			for i := range spans {
				sight.recycleSightObject_4CAE40(&spans[i])
			}
			var queue [][2]int
			sight.collectSightWalls_496150(&viewport, world, func(w *server.Wall) {
				queue = append(queue, [2]int{int(w.GridX), int(w.GridY)})
			})
			var occluders [][3]int
			for span := sight.popPendingSightObject_4CAEB0(); span != nil; span = sight.popPendingSightObject_4CAEB0() {
				if span.Kind != sightKindWall {
					t.Fatalf("pending sight span kind = %d, want a wall", span.Kind)
				}
				segment := [3]int{int(span.WallPos.X), int(span.WallPos.Y), int(span.WallSegmentMask)}
				// A segment crossing angle zero can produce two spans.
				if !slices.Contains(occluders, segment) {
					occluders = append(occluders, segment)
				}
			}
			if cell.WallFlags != sample.After || !slices.Equal(queue, sample.Queue) || !slices.Equal(occluders, sample.Occluders) {
				t.Fatalf("wall flags, queue, occluders = %#x, %v, %v, want %#x, %v, %v",
					cell.WallFlags, queue, occluders, sample.After, sample.Queue, sample.Occluders)
			}
		})
	}
	t.Run("tile index outside fixed table", func(t *testing.T) {
		world.Walls.Reset()
		grid := image.Pt(14, 14)
		cell := world.Walls.CreateAtGrid(grid)
		if cell == nil {
			t.Fatal("cannot create the test wall")
		}
		cell.TileIndex = server.WallDefinitionSlotCount
		cell.WallFlags = wall.FlagFront
		origin := grid.Mul(common.GridStep)
		viewport := noxrender.Viewport{World: image.Rectangle{Min: origin, Max: origin}}
		var sight clientSight
		sight.collectSightWalls_496150(&viewport, world, func(*server.Wall) {
			t.Fatal("queued a wall outside the definition table")
		})
		if sight.pendingSightObjects_748138 != nil || cell.WallFlags != wall.FlagFront {
			t.Fatalf("invalid wall affected sight or changed flags to %#x", cell.WallFlags)
		}
	})
}
