//go:build cgo

package legacy

import (
	"image"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
)

func TestMapTraceRay535250NativeGridWords(t *testing.T) {
	s := newMapgenTestWallGrid(t)
	readEmptyWallTestDefinitions(t, s, 1)
	cell := image.Pt(10, 12)
	if wall := s.Walls.CreateAtGrid(cell); wall == nil {
		t.Fatal("native wall insertion failed")
	}
	from, to := types.Ptf(200, 285), types.Ptf(270, 285)
	wantHit := types.Ptf(244, 285)
	var nativeHit types.Pointf
	var nativeCell image.Point
	if s.MapTraceRayAt(from, to, &nativeHit, &nativeCell, 0) || nativeHit != wantHit || nativeCell != cell {
		t.Fatalf("wall fixture hit = %v in %v, want %v in %v", nativeHit, nativeCell, wantHit, cell)
	}

	initialPoint := types.Ptf(-98.25, 76.5)
	initialCell := [2]int32{-123, -456}
	for _, mode := range []struct {
		name     string
		from, to types.Pointf
		clear    bool
		hit      bool
	}{
		{"hit", from, to, false, true},
		{"clear", types.Ptf(200, 300), types.Ptf(270, 300), true, false},
		{"invalid-start", types.Ptf(-92, 285), to, false, false},
	} {
		t.Run(mode.name, func(t *testing.T) {
			for outputs := 0; outputs < 4; outputs++ {
				point := initialPoint
				grid := struct {
					before uint32
					value  [2]int32
					after  [2]uint32
				}{0x12345678, initialCell, [2]uint32{0xabcdef01, 0x23456789}}
				before := grid
				wantPoint := initialPoint
				var outPoint *types.Pointf
				var outGrid *[2]int32
				if outputs&1 != 0 {
					outPoint = &point
					if mode.hit {
						wantPoint = wantHit
					}
				}
				if outputs&2 != 0 {
					outGrid = &grid.value
					if mode.hit {
						before.value = [2]int32{int32(cell.X), int32(cell.Y)}
					}
				}
				clear := cfixture.MapTraceRay535250(mode.from, mode.to, 0, outPoint, outGrid)
				if clear != mode.clear || point != wantPoint || grid != before {
					t.Fatalf("outputs %02b: clear=%t point=%v grid=%+v, want clear=%t point=%v grid=%+v",
						outputs, clear, point, grid, mode.clear, wantPoint, before)
				}
			}
		})
	}
}
