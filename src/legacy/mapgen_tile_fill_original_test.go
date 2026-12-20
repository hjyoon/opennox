package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenTileFillAndEmissionAgainstGameEXE(t *testing.T) {
	// The fixture ran the placement loops 005245A0 and 00524610 with the
	// gameplay x87 control word, and observed the calls from 0051D5E0.
	data, err := os.ReadFile("testdata/floor_tile_fill_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type emissionCall struct {
		Step  string
		Point [2]uint32
	}
	var original struct {
		Fills []struct {
			Name                 string
			Origin, OriginAfter  [2]uint32
			Columns              *int32
			Rows                 int32
			Points               [][2]uint32
			Result               uint32
			ColumnReturnedOrigin bool
			NullOrigin           bool
			Fault                *int
			Changes              []struct {
				After         int
				Point, Origin *[2]uint32
			}
		}
		Emissions []struct {
			Name                                  string
			Tile                                  uint32
			Mode, PaintResult, WallResult, Result int32
			Reload                                *int32
			Null                                  bool
			Point                                 [2]uint32
			Calls                                 []emissionCall
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Fills) != 34 || len(original.Emissions) != 9 {
		t.Fatalf("original fill/emission cases = %d/%d, want 34/9", len(original.Fills), len(original.Emissions))
	}
	pointFromBits := func(bits [2]uint32) mapgenWorldPoint {
		return mapgenWorldPoint{x: math.Float32frombits(bits[0]), y: math.Float32frombits(bits[1])}
	}
	pointBits := func(p *mapgenWorldPoint) [2]uint32 {
		return [2]uint32{math.Float32bits(p.x), math.Float32bits(p.y)}
	}
	for _, sample := range original.Fills {
		t.Run(sample.Name, func(t *testing.T) {
			origin := pointFromBits(sample.Origin)
			input := &origin
			if sample.NullOrigin {
				if sample.Fault == nil {
					t.Fatal("null origin must fault in the original loop")
				}
				input = nil
			}
			var points [][2]uint32
			var working *mapgenWorldPoint
			place := func(p *mapgenWorldPoint) uintptr {
				if p == input || working != nil && working != p {
					t.Fatal("the placement callback must reuse its own working point")
				}
				working = p
				points = append(points, pointBits(p))
				for _, change := range sample.Changes {
					if len(points) != change.After {
						continue
					}
					if change.Origin != nil {
						origin = pointFromBits(*change.Origin)
					}
					if change.Point != nil {
						*p = pointFromBits(*change.Point)
					}
				}
				return uintptr(len(points)) + 0x70000000
			}
			var status uintptr
			want := sample.Result
			if sample.Columns == nil {
				status = fillMapgenTileColumn_524610(input, sample.Rows, place)
				if sample.ColumnReturnedOrigin {
					// The C entry point returns the input pointer for a column with no rows.
					want = 0
				}
			} else {
				status = fillMapgenTileRectangle_5245A0(input, *sample.Columns, sample.Rows, place)
			}
			if !slices.Equal(points, sample.Points) || uint32(status) != want || pointBits(&origin) != sample.OriginAfter {
				t.Errorf("points %x, return %#x, origin %x, want %x, %#x, %x",
					points, status, pointBits(&origin), sample.Points, want, sample.OriginAfter)
			}
		})
	}

	selected := memmap.PtrUint32(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
	previousTile, previousWallMode := *selected, legacyWords.mapgenWallRebuildMode_97CB78
	t.Cleanup(func() {
		*selected, legacyWords.mapgenWallRebuildMode_97CB78 = previousTile, previousWallMode
	})
	for _, sample := range original.Emissions {
		t.Run(sample.Name, func(t *testing.T) {
			*selected, legacyWords.mapgenWallRebuildMode_97CB78 = sample.Tile, legacyUint32(sample.Mode)
			p := pointFromBits(sample.Point)
			input := &p
			if sample.Null {
				input = nil
			}
			var calls []emissionCall
			var fixed *mapgenWorldPoint
			recordPlacement := func(step string, at *mapgenWorldPoint) {
				if at != fixed {
					t.Fatal("tile paint and wall rebuild must use the fixed coordinates")
				}
				calls = append(calls, emissionCall{Step: step, Point: pointBits(at)})
			}
			result := emitMapgenTile(input, mapgenTileEmissionAccess{
				fixCoordinates: func(at, out *mapgenWorldPoint) bool {
					if at != input || out == at {
						t.Fatal("the coordinate fix writes to a separate working point")
					}
					calls = append(calls, emissionCall{Step: "fix", Point: pointBits(at)})
					*out = mapgenWorldPoint{x: 83.125, y: 107.75}
					fixed = out
					return false // The original proceeds with the output regardless of this return value.
				},
				paint: func(at *mapgenWorldPoint) int32 {
					recordPlacement("tile", at)
					if sample.Reload != nil {
						legacyWords.mapgenWallRebuildMode_97CB78 = legacyUint32(*sample.Reload)
					}
					return sample.PaintResult
				},
				rebuildWalls: func(at *mapgenWorldPoint) bool {
					recordPlacement("wall", at)
					return sample.WallResult != 0
				},
			})
			if result != sample.Result || !slices.Equal(calls, sample.Calls) || pointBits(&p) != sample.Point {
				t.Errorf("return %d, calls %v, origin %x, want %d, %v, %x",
					result, calls, pointBits(&p), sample.Result, sample.Calls, sample.Point)
			}
		})
	}
}
