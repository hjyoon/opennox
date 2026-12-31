package server

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"image"
	"math"
	"slices"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

// GAME.EXE 00534FC0, including its 00410580 wall lookups, 00535250 rays,
// and 00534BC0 damage calls. The stock obstruction uses the original wall grid.
//
//go:embed testdata/wall_area_damage_original.json
var wallDamageAreaOriginal []byte

type wallDamageAreaOriginalRay struct {
	Ray    [4]uint32
	Flags  MapTraceFlags
	Grid   [2]int
	Result int
}

type wallDamageAreaOriginalCase struct {
	Name           string
	Bounds         [4]int
	Origin         [2]float32
	Radius         float32
	RealWalls      [][2]int
	Change         string
	SourceClass    object.Class
	SourcePosition [2]float32
	Facing         int16
	Holder         bool
	Missing        string
	Lookups        [][2]int
	Traces         []wallDamageAreaOriginalRay
	Hits           [][2]int
	Result         int
}

func wallDamageAreaOriginalCases(t *testing.T) []wallDamageAreaOriginalCase {
	t.Helper()
	var cases []wallDamageAreaOriginalCase
	if err := json.Unmarshal(wallDamageAreaOriginal, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 13 {
		t.Fatalf("original cases = %d, want 13", len(cases))
	}
	return cases
}

func (sample wallDamageAreaOriginalCase) source() *Object {
	if sample.SourceClass == 0 {
		return nil
	}
	source := &Object{
		ObjClass:        sample.SourceClass,
		WorldPosition:   types.Ptf(sample.SourcePosition[0], sample.SourcePosition[1]),
		FacingDirection: Dir16(sample.Facing),
	}
	if sample.Holder {
		source.FacingDirection = 0
		source.InvHolder = &Object{FacingDirection: Dir16(sample.Facing)}
	}
	return source
}

func checkWallDamageOriginalSelection(t *testing.T, selected []image.Point, hits [][2]int) {
	t.Helper()
	if !slices.EqualFunc(selected, hits, func(cell image.Point, hit [2]int) bool {
		return cell.X == hit[0] && cell.Y == hit[1]
	}) {
		t.Errorf("selected cells = %v, want %v", selected, hits)
	}
}

func newWallDamageOriginalGrid(t *testing.T, cells [][2]int) *Server {
	t.Helper()
	s := new(Server)
	if s.Walls.InitHigh() == 0 {
		t.Fatal("cannot initialize wall grid")
	}
	t.Cleanup(s.Walls.Free)
	for _, cell := range cells {
		wall := s.Walls.CreateAtGrid(image.Pt(cell[0], cell[1]))
		if wall == nil {
			t.Fatalf("cannot create wall at %v", cell)
		}
		wall.Direction = byte(WallDirCross)
	}
	return s
}

func TestWallDamageUnmappedDirectionFallback53502F(t *testing.T) {
	// The lowest signed WORD indices address memory preceding the first
	// data blob. Q75 uses the low byte only for entries unavailable in Go.
	for i := range 256 {
		direction := Dir16(0x8000 + i)
		entry := wallDamageDirectionEntry_53502F(direction)
		if entry.entry != nil {
			t.Fatalf("direction %#x no longer exercises the unmapped range", direction)
		}
		x, y := entry.components()
		wantX, wantY := SinCosDir(byte(i))
		if math.Float32bits(x) != math.Float32bits(wantX) || math.Float32bits(y) != math.Float32bits(wantY) {
			t.Fatalf("direction %#x returned (%g, %g), want (%g, %g)", direction, x, y, wantX, wantY)
		}
	}
}

func TestWallDamageAreaOriginalGrid534FC0(t *testing.T) {
	for _, sample := range wallDamageAreaOriginalCases(t) {
		cells := sample.RealWalls
		if sample.Facing == -1 && sample.SourceClass == object.ClassPlayer {
			cells = [][2]int{{10, 10}, {12, 10}, {14, 10}}
		}
		if len(cells) == 0 {
			continue
		}
		t.Run(sample.Name, func(t *testing.T) {
			s := newWallDamageOriginalGrid(t, cells)
			sample.directionEntry(t)
			bounds := image.Rectangle{
				Min: image.Pt(sample.Bounds[0], sample.Bounds[1]),
				Max: image.Pt(sample.Bounds[2], sample.Bounds[3]),
			}
			origin := types.Ptf(sample.Origin[0], sample.Origin[1])
			var targets [WallDamageTargetLimit_5351A8]image.Point
			count := s.SelectWallDamageTargets_534FC0(bounds, origin, sample.Radius, sample.source(), &targets)
			checkWallDamageOriginalSelection(t, targets[:count], sample.Hits)
		})
	}
}

func (sample wallDamageAreaOriginalCase) directionEntry(t *testing.T) []byte {
	t.Helper()
	if !sample.SourceClass.HasAny(object.MaskUnits) && !sample.Holder {
		return nil
	}
	// Seed the stock GAME.EXE words so the oracle also runs after server
	// tests that populate unrelated parts of this blob with synthetic data.
	var cosine uint32
	switch sample.Facing {
	case -1:
		cosine = 0x00000010
	case 0:
		cosine = 0x3f800000
	case 128:
		cosine = 0xbf800000
	default:
		t.Fatalf("missing original vector for direction %d", sample.Facing)
	}
	const base = 0x587000
	offset := uintptr(0x5B6658 - base + 8*int(sample.Facing))
	blob := memmap.BlobByAddr(base)
	if blob == nil {
		memmap.RegisterBlob(base, "wall_damage_direction_test", 0)
		blob = memmap.BlobByAddr(base)
	}
	if offset+8 > uintptr(len(blob.Data)) {
		old := *blob
		data := make([]byte, offset+8)
		copy(data, blob.Data)
		blob.Data, blob.Size = data, max(blob.Size, uintptr(len(data)))
		t.Cleanup(func() { *blob = old })
	}
	entry := blob.Data[offset : offset+8]
	old := bytes.Clone(entry)
	t.Cleanup(func() { copy(entry, old) })
	binary.LittleEndian.PutUint32(entry[:4], cosine)
	binary.LittleEndian.PutUint32(entry[4:], 0)
	return entry
}

func TestWallDamageAreaNativeScan534FC0(t *testing.T) {
	for _, sample := range wallDamageAreaOriginalCases(t) {
		t.Run(sample.Name, func(t *testing.T) {
			bounds := &ntype.MapRegionBounds{
				Min: ntype.Point32{X: int32(sample.Bounds[0]), Y: int32(sample.Bounds[1])},
				Max: ntype.Point32{X: int32(sample.Bounds[2]), Y: int32(sample.Bounds[3])},
			}
			origin := &types.Pointf{X: sample.Origin[0], Y: sample.Origin[1]}
			if sample.Missing == "bounds" {
				bounds = nil
			}
			if sample.Missing == "origin" {
				origin = nil
			}
			source := sample.source()
			directionEntry := sample.directionEntry(t)
			var grid *Server
			if len(sample.RealWalls) != 0 {
				grid = newWallDamageOriginalGrid(t, sample.RealWalls)
			}
			var lookups [][2]int
			var rays []wallDamageAreaOriginalRay
			var fixtureWall Wall
			lookup := func(cell image.Point) *Wall {
				lookups = append(lookups, [2]int{cell.X, cell.Y})
				if grid != nil {
					return grid.Walls.GetWallAtGrid(cell)
				}
				if (cell.X+cell.Y)&1 == 0 {
					return &fixtureWall
				}
				return nil
			}
			trace := func(start, end types.Pointf, point *types.Pointf, cell *image.Point, flags MapTraceFlags) bool {
				if point != nil || cell == nil {
					t.Fatal("wrong ray output arguments")
				}
				if len(rays) == 0 {
					switch sample.Change {
					case "bounds-and-origin":
						*bounds = ntype.MapRegionBounds{Min: ntype.Point32{X: 10, Y: 12}, Max: ntype.Point32{X: 10, Y: 12}}
						*origin = types.Ptf(230, 230)
					case "source-and-facing":
						source.WorldPosition = types.Ptf(310, 241.5)
						source.FacingDirection = 128
					case "direction-entry":
						binary.LittleEndian.PutUint32(directionEntry[:4], math.Float32bits(-1))
					}
				}
				clear := true
				if grid != nil {
					clear = grid.MapTraceRayAt(start, end, point, cell, flags)
				} else if sample.Change == "block-targets" && len(rays) > 0 {
					clear = false
					*cell = image.Pt(10, 8)
				}
				result := 0
				if clear {
					result = 1
				}
				rays = append(rays, wallDamageAreaOriginalRay{
					Ray:   [4]uint32{math.Float32bits(start.X), math.Float32bits(start.Y), math.Float32bits(end.X), math.Float32bits(end.Y)},
					Flags: flags, Grid: [2]int{cell.X, cell.Y}, Result: result,
				})
				return clear
			}
			var targets [WallDamageTargetLimit_5351A8]image.Point
			count := selectWallDamageTargetsNative_534FC0(bounds, origin, sample.Radius, source, &targets, lookup, trace)
			if (count > 0) != (sample.Result == 1) {
				t.Errorf("selected %d targets, native result %d", count, sample.Result)
			}
			checkWallDamageOriginalSelection(t, targets[:count], sample.Hits)
			if !slices.Equal(lookups, sample.Lookups) {
				t.Errorf("wall lookups = %v, want %v", lookups, sample.Lookups)
			}
			if !slices.Equal(rays, sample.Traces) {
				t.Errorf("rays = %v, want %v", rays, sample.Traces)
			}
		})
	}
}
