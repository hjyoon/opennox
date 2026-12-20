package legacy

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

func TestMapWaypointRegionRebaseAgainstGameEXE(t *testing.T) {
	runMapWaypointRegionRebaseCases(t, adjustMapWaypointPosition_50651D)
}

func runMapWaypointRegionRebaseCases(t *testing.T, adjust func(*ntype.MapRegionCorners, *types.Pointf)) {
	t.Helper()
	// GAME.EXE 0050651D–00506577 ran with the original region-bounds helper.
	data, err := os.ReadFile("testdata/waypoint_region_rebase_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                  string
		Control               uint16
		AliasRow              bool
		Corners               [8]int32
		Wall, Position, After [2]uint32
		Destination           [4]int32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 17 {
		t.Fatalf("waypoint region capture has %d cases, want 17", len(cases))
	}
	origin := mapWallGridOrigin_426A70()
	previous := *origin
	t.Cleanup(func() { *origin = previous })
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Control != 0x0e3f {
				t.Fatalf("waypoint fixture control word = %#x, want game mode", tc.Control)
			}
			corners := ntype.MapRegionCorners{
				North: ntype.Point32{X: tc.Corners[0], Y: tc.Corners[1]},
				West:  ntype.Point32{X: tc.Corners[2], Y: tc.Corners[3]},
				East:  ntype.Point32{X: tc.Corners[4], Y: tc.Corners[5]},
				South: ntype.Point32{X: tc.Corners[6], Y: tc.Corners[7]},
			}
			rect := MapRegionBoundsForCorners_428170(&corners)
			if got := [4]int32{rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y}; got != tc.Destination {
				t.Errorf("destination bounds = %v, want %v", got, tc.Destination)
			}
			SetMapWallOrigin_426A80(tc.Wall[0], tc.Wall[1])
			pos := new(types.Pointf)
			if tc.AliasRow {
				pos = memmap.PtrT[types.Pointf](0x5D4594, mapWallOriginYOffset_689024)
				before := *pos
				t.Cleanup(func() { *pos = before })
			}
			*pos = types.Ptf(math.Float32frombits(tc.Position[0]), math.Float32frombits(tc.Position[1]))
			adjust(&corners, pos)
			if got := [2]uint32{math.Float32bits(pos.X), math.Float32bits(pos.Y)}; got != tc.After {
				t.Errorf("waypoint coordinates = %08x, want %08x", got, tc.After)
			}
		})
	}
}
