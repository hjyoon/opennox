package legacy

import (
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"sort"
	"testing"
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenWallRebuildAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00527380 selected the rebuild coordinates. 00527450 ran
	// its original floor-mask and wall update code with instrumented services.
	data, err := os.ReadFile("testdata/mapgen_wall_rebuild_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type tableChange struct {
		After   int
		Entries [][2]uint32
	}
	type regionCase struct {
		Name                      string
		XY                        [2]int32
		Floors                    [][4]int32
		Walls, After              [][7]int32
		Style                     uint32
		Period                    byte
		Table                     [][2]uint32
		TableChanges, AfterCreate []tableChange
		CreateFailures            [][2]int32
		Calls                     [][3]int32
		Result, Fault             *int32
	}
	var original struct {
		Stock [16]uint32
		Top   []struct {
			Name          string
			Bits          [2]uint32
			Null          bool
			Calls         [][2]int32
			Result, Fault *int32
		}
		Regions []regionCase
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Top) != 86 || len(original.Regions) != 18 {
		t.Fatalf("original coordinate/region cases = %d/%d, want 86/18", len(original.Top), len(original.Regions))
	}
	const (
		lookupWallCall int32 = iota + 1
		createWallCall
		removeWallCall
		releaseAttachmentCall
		wallVariationPeriodCall
	)
	for _, c := range original.Top {
		t.Run("coordinate-"+c.Name, func(t *testing.T) {
			if c.Null {
				if c.Fault == nil || rebuildMapgenWallsAt_527380(nil, nil, nil) {
					t.Fatal("null coordinate must be rejected by OpenNox")
				}
				return
			}
			var trace [][2]int32
			mapgenUpdateWallsAroundPoint(math.Float32frombits(c.Bits[0]), math.Float32frombits(c.Bits[1]), func(x, y int32) {
				trace = append(trace, [2]int32{x, y})
			})
			if !slices.Equal(trace, c.Calls) {
				t.Errorf("rebuild calls = %v, want %v", trace, c.Calls)
			}
		})
	}
	for _, c := range original.Regions {
		t.Run(c.Name, func(t *testing.T) {
			floors := make(map[image.Point][2]int32, len(c.Floors))
			for _, f := range c.Floors {
				floors[image.Pt(int(f[0]), int(f[1]))] = [2]int32{f[2], f[3]}
			}
			walls := make(map[image.Point]*server.Wall)
			var attachments [16]byte
			attachmentIDs := make(map[unsafe.Pointer]int32)
			for _, initial := range c.Walls {
				entry := &server.Wall{
					GridX: byte(initial[0]), GridY: byte(initial[1]), Direction: byte(initial[2]),
					TileIndex: byte(initial[3]), Variation: byte(initial[4]), WallFlags: wall.Flags(initial[5]),
				}
				if attachmentID := initial[6]; attachmentID != 0 {
					entry.ServerAttachment = unsafe.Pointer(&attachments[attachmentID])
					attachmentIDs[entry.ServerAttachment] = attachmentID
				}
				walls[entry.GridPos()] = entry
			}
			table := original.Stock
			writeTableEntries := func(entries [][2]uint32) {
				for _, entry := range entries {
					table[entry[0]] = entry[1]
				}
			}
			writeTableEntries(c.Table)
			applyTableChanges := func(call int, changes []tableChange) {
				for _, change := range changes {
					if call == change.After {
						writeTableEntries(change.Entries)
					}
				}
			}
			var trace [][3]int32
			record := func(op int32, at image.Point) { trace = append(trace, [3]int32{op, int32(at.X), int32(at.Y)}) }
			lookupCount, createCount := 0, 0
			access := mapgenWallRebuildAccess{
				floorLayers: func(x, y int32) (int32, int32) {
					if f, ok := floors[image.Pt(int(x), int(y))]; ok {
						return f[0], f[1]
					}
					return emptyFloorPaintIndex, emptyFloorPaintIndex
				},
				direction: func(mask int) uint32 { return table[mask] },
				style:     func() uint32 { return c.Style },
				lookup: func(at image.Point) *server.Wall {
					record(lookupWallCall, at)
					lookupCount++
					applyTableChanges(lookupCount, c.TableChanges)
					return walls[at]
				},
				create: func(at image.Point) *server.Wall {
					record(createWallCall, at)
					createCount++
					applyTableChanges(createCount, c.AfterCreate)
					if at.X < 0 || at.X >= 256 || at.Y < 0 || at.Y >= 256 || slices.Contains(c.CreateFailures, [2]int32{int32(at.X), int32(at.Y)}) {
						return nil
					}
					w := &server.Wall{GridX: byte(at.X), GridY: byte(at.Y)}
					walls[at] = w
					return w
				},
				remove: func(at image.Point) {
					record(removeWallCall, at)
					delete(walls, at)
				},
				release: func(p unsafe.Pointer) {
					trace = append(trace, [3]int32{releaseAttachmentCall, attachmentIDs[p], 0})
				},
				variationPeriod: func(tile byte) byte {
					trace = append(trace, [3]int32{wallVariationPeriodCall, int32(tile), 0})
					return c.Period
				},
			}
			result := rebuildMapgenWallRegion_527450(c.XY[0], c.XY[1], access)
			var after [][7]int32
			for at, w := range walls {
				after = append(after, [7]int32{int32(at.X), int32(at.Y), int32(w.Direction), int32(w.TileIndex), int32(w.Variation), int32(w.WallFlags), attachmentIDs[w.ServerAttachment]})
			}
			sort.Slice(after, func(i, j int) bool {
				if after[i][0] != after[j][0] {
					return after[i][0] < after[j][0]
				}
				return after[i][1] < after[j][1]
			})
			if c.Fault != nil {
				if c.Period != 0 || len(trace) < len(c.Calls) || !slices.Equal(trace[:len(c.Calls)], c.Calls) {
					t.Errorf("Go trace to original zero-period fault = %v, want prefix %v", trace, c.Calls)
				}
				for _, wallAtFault := range c.After {
					if !slices.Contains(after, wallAtFault) {
						t.Errorf("zero-period fallback changed the wall's initial state %v", wallAtFault)
					}
				}
				return
			}
			if result != *c.Result || !slices.Equal(trace, c.Calls) || !slices.Equal(after, c.After) {
				t.Errorf("result=%d/%d, callbacks=%d/%d", result, *c.Result, len(trace), len(c.Calls))
				for i := 0; i < len(trace) && i < len(c.Calls); i++ {
					if trace[i] != c.Calls[i] {
						t.Logf("first differing callback %d: Go %v original %v", i, trace[i], c.Calls[i])
						break
					}
				}
				t.Logf("Go walls = %v; original walls = %v", after, c.After)
			}
		})
	}
}
