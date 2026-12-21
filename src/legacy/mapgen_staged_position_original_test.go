package legacy

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenStagedPositionAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00503EC0 calls the original inverse transform for both
	// the west corner and the object, then stores the relative position.
	data, err := os.ReadFile("testdata/mapgen_staged_position_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                         string
		West                         [2]int32
		Position, Output, WorldAfter [2]uint32
		Loaded, Selected, Placed     int32
		Alias, Ready                 bool
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 38 {
		t.Fatalf("original comparison has %d cases, want 38", len(cases))
	}
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			priorStaging := mapStaging
			selection := &mapgenTileState_97CB60().selectedArchiveIndex
			corners := stagedMapBounds_75ADA0()
			priorCorners, priorSelection := *corners, *selection
			t.Cleanup(func() {
				mapStaging = priorStaging
				*corners, *selection = priorCorners, priorSelection
			})
			mapStaging = &mapStagingState{loadedArchiveIndex: uint32(sample.Loaded), placementFlag: uint32(sample.Placed)}
			*selection = uint32(sample.Selected)
			corners.West.X, corners.West.Y = sample.West[0], sample.West[1]

			unit := server.Object{WorldPosition: types.Pointf{
				X: math.Float32frombits(sample.Position[0]),
				Y: math.Float32frombits(sample.Position[1]),
			}}
			point := mapgenWorldPoint{x: math.Float32frombits(0x43B12345), y: math.Float32frombits(0xC2A12345)}
			out := &point
			if sample.Alias {
				out = (*mapgenWorldPoint)(unsafe.Pointer(&unit.WorldPosition))
			}
			ready := positionMapgenStagedObject503EC0(&unit, out)
			position := [2]uint32{math.Float32bits(out.x), math.Float32bits(out.y)}
			world := [2]uint32{math.Float32bits(unit.WorldPosition.X), math.Float32bits(unit.WorldPosition.Y)}
			if ready != sample.Ready || position != sample.Output || world != sample.WorldAfter {
				t.Errorf("ready=%t output=%x world=%x, want %t, %x and %x", ready, position, world,
					sample.Ready, sample.Output, sample.WorldAfter)
			}
			if [2]int32{corners.West.X, corners.West.Y} != sample.West {
				t.Fatal("the staged west corner was changed")
			}
		})
	}
}
