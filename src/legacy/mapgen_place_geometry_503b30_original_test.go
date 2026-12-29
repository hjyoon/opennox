package legacy

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/common/ntype"
)

func TestMapgenPrefabPlacementAgainstGameEXE(t *testing.T) {
	data, err := os.ReadFile("testdata/mapgen_place_geometry_503b30_game_exe.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		CornerExamples []struct {
			Input, Expected [8]int32
		}
		Placements []struct {
			Name                      string
			At, Dimensions, WallCells [2]uint32
			Fixed, WallSpan           [2]uint32
			Origin, Delta             [2]int32
			Corners                   [8]int32
			Bounds                    [4]int32
		}
		Offsets []struct {
			Name          string
			Fixed         [2]uint32
			Origin, Delta [2]int32
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.CornerExamples) != 2 || len(cases.Placements) != 5 || len(cases.Offsets) != 3 {
		t.Fatalf("unexpected original comparison coverage: %d corner examples, %d placements, %d offsets",
			len(cases.CornerExamples), len(cases.Placements), len(cases.Offsets))
	}

	t.Run("signed-corner-order", func(t *testing.T) {
		for _, entry := range cases.CornerExamples {
			corners := ntype.MapRegionCorners{
				North: ntype.Point32{X: entry.Input[0], Y: entry.Input[1]},
				West:  ntype.Point32{X: entry.Input[2], Y: entry.Input[3]},
				East:  ntype.Point32{X: entry.Input[4], Y: entry.Input[5]},
				South: ntype.Point32{X: entry.Input[6], Y: entry.Input[7]},
			}
			orderMapRegionCorners_4D3C80(&corners)
			got := mapgenRegionCoordinatesForTest(corners)
			if got != entry.Expected {
				t.Errorf("corners for %v = %v, want %v", entry.Input, got, entry.Expected)
			}
		}
	})

	for _, entry := range cases.Placements {
		t.Run(entry.Name, func(t *testing.T) {
			at := mapgenWorldPoint{x: math.Float32frombits(entry.At[0]), y: math.Float32frombits(entry.At[1])}
			var fixed mapgenWorldPoint
			if !mapgenFixWorldCoords_4D3D90(&at, &fixed) {
				t.Fatal("could not transform the placement point")
			}
			if got := [2]uint32{math.Float32bits(fixed.x), math.Float32bits(fixed.y)}; got != entry.Fixed {
				t.Errorf("fixed point = %08x, want %08x", got, entry.Fixed)
			}
			var record mapgenArchiveRecord
			binary.LittleEndian.PutUint32(record.widthBits[:], entry.Dimensions[0])
			binary.LittleEndian.PutUint32(record.heightBits[:], entry.Dimensions[1])
			var corners ntype.MapRegionCorners
			bounds := buildMapgenPlaceBounds_503B8A(&at, &fixed, &record, &corners)
			gotCorners := mapgenRegionCoordinatesForTest(corners)
			gotBounds := [4]int32{bounds.Min.X, bounds.Min.Y, bounds.Max.X, bounds.Max.Y}
			if gotCorners != entry.Corners || gotBounds != entry.Bounds {
				t.Errorf("corners %v, bounds %v; want %v, %v", gotCorners, gotBounds, entry.Corners, entry.Bounds)
			}
			delta := [2]int32{mapgenPlaceOffset_503CEC(fixed.x, entry.Origin[0]), mapgenPlaceOffset_503CEC(fixed.y, entry.Origin[1])}
			if delta != entry.Delta {
				t.Errorf("delta = %v, want %v", delta, entry.Delta)
			}
			wallSpan := [2]uint32{
				math.Float32bits(mapgenWallSpan_503CB4(entry.WallCells[0])),
				math.Float32bits(mapgenWallSpan_503CB4(entry.WallCells[1])),
			}
			if wallSpan != entry.WallSpan {
				t.Errorf("wall span = %08x, want %08x", wallSpan, entry.WallSpan)
			}
		})
	}

	for _, entry := range cases.Offsets {
		t.Run(entry.Name, func(t *testing.T) {
			delta := [2]int32{
				mapgenPlaceOffset_503CEC(math.Float32frombits(entry.Fixed[0]), entry.Origin[0]),
				mapgenPlaceOffset_503CEC(math.Float32frombits(entry.Fixed[1]), entry.Origin[1]),
			}
			if delta != entry.Delta {
				t.Errorf("delta = %v, want %v", delta, entry.Delta)
			}
		})
	}
}

func mapgenRegionCoordinatesForTest(corners ntype.MapRegionCorners) [8]int32 {
	return [8]int32{
		corners.North.X, corners.North.Y, corners.West.X, corners.West.Y,
		corners.East.X, corners.East.Y, corners.South.X, corners.South.Y,
	}
}
