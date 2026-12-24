package legacy

import (
	"encoding/json"
	"image"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestWallMapBounds42A0F0(t *testing.T) {
	data, err := os.ReadFile("testdata/wall_map_bounds_42a0f0_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Name     string
		Before   [4]uint32
		Tile     [2]byte
		After    [4]uint32
		Returned int32
		Aliased  bool
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 52 {
		t.Fatalf("original wall bounds cases = %d, want 52", len(samples))
	}
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) {
			tile := server.Wall{GridX: sample.Tile[0], GridY: sample.Tile[1]}
			bounds := new([4]uint32)
			if sample.Aliased {
				bounds = (*[4]uint32)(unsafe.Pointer(&tile))
			}
			*bounds = sample.Before
			got := includeWallInMapBounds_42A0F0(&tile, (*mapWallBoundsPE32)(unsafe.Pointer(bounds)))
			if got != sample.Returned || *bounds != sample.After {
				t.Fatalf("bounds = %x, return = %d, want %x, %d", *bounds, got, sample.After, sample.Returned)
			}
		})
	}
}

func TestWallMapFrameWritesOriginalBounds(t *testing.T) {
	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	words := memmap.PtrT[[6]int32](0x5D4594, 0x68957C-0x5D4594)
	old := *words
	t.Cleanup(func() { *words = old })
	*words = [6]int32{0x11223344, -1, -1, -1, -1, 0x55667788}
	for _, position := range []image.Point{image.Pt(8, 14), image.Pt(14, 4)} {
		if srv.Walls.CreateAtGrid(position) == nil {
			t.Fatalf("could not place wall at %v", position)
		}
	}
	if got, want := writeMapWallFrame(nil, nil), (mapWallFrame{x: 8, y: 4, width: 7, height: 11}); got != want {
		t.Fatalf("wall frame = %+v, want %+v", got, want)
	}
	if want := [6]int32{0x11223344, 14, 8, 14, 4, 0x55667788}; *words != want {
		t.Fatalf("wall bounds and adjacent words = %x, want %x", *words, want)
	}
}
