package legacy

import (
	"encoding/json"
	"errors"
	"image"
	"io"
	"os"
	"strconv"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

type testWallFrameStream struct {
	readOnly bool
	transfer func(uint32) (uint32, error)
}

func (s testWallFrameStream) ReadOnly() bool { return s.readOnly }

func (s testWallFrameStream) ReadWriteU32(value uint32) (uint32, error) {
	return s.transfer(value)
}

func TestWallMapFrameTransfersAgainstOriginal(t *testing.T) {
	data, err := os.ReadFile("testdata/wall_map_frame_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Name       string
		Sparse     bool
		Read       bool
		Walls      [][2]int
		Corners    *[4][2]int32
		Before     [4]int32
		Frame      [4]int32
		Offset     [2]int32
		After      [4]int32
		Words      [4]int32
		BeforeEach [4][4]int32
		PatchAfter int
		PatchRow   *int32
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 18 {
		t.Fatalf("original header cases = %d, want 18", len(samples))
	}

	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	bounds := memmap.PtrT[[4]int32](0x5D4594, 0x689580-0x5D4594)
	saved := *bounds
	t.Cleanup(func() { *bounds = saved })
	for _, sample := range samples {
		t.Run(sample.Name+"/sparse="+strconv.FormatBool(sample.Sparse), func(t *testing.T) {
			*bounds = sample.Before
			srv.Walls.Reset()
			for _, xy := range sample.Walls {
				if srv.Walls.CreateAtGrid(image.Pt(xy[0], xy[1])) == nil {
					t.Fatalf("could not place wall at %v", xy)
				}
			}
			var region *ntype.MapRegionCorners
			if c := sample.Corners; c != nil {
				region = &ntype.MapRegionCorners{
					North: ntype.Point32{X: c[0][0], Y: c[0][1]},
					West:  ntype.Point32{X: c[1][0], Y: c[1][1]},
					East:  ntype.Point32{X: c[2][0], Y: c[2][1]},
					South: ntype.Point32{X: c[3][0], Y: c[3][1]},
				}
			}

			calls := 0
			stream := testWallFrameStream{readOnly: sample.Read}
			stream.transfer = func(value uint32) (uint32, error) {
				if calls >= len(sample.Words) {
					t.Fatal("unexpected transfer after the four header words")
				}
				if want := sample.BeforeEach[calls]; *bounds != want {
					t.Errorf("bounds before transfer %d = %v, want %v", calls, *bounds, want)
				}
				want := sample.Words[calls]
				if sample.Read {
					value = uint32(want)
				} else if int32(value) != want {
					t.Errorf("transferred word %d = %d, want %d", calls, int32(value), want)
				}
				if sample.PatchRow != nil && calls == sample.PatchAfter {
					bounds[3] = *sample.PatchRow
				}
				calls++
				return value, nil
			}
			frame, offsetX, offsetY, err := mapWallFrameIO(stream, region, sample.Sparse, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := [4]int32{frame.x, frame.y, frame.width, frame.height}; got != sample.Frame {
				t.Errorf("wall frame = %v, want %v", got, sample.Frame)
			}
			if got := [2]int32{offsetX, offsetY}; got != sample.Offset {
				t.Errorf("wall frame offset = %v, want %v", got, sample.Offset)
			}
			if *bounds != sample.After || calls != len(sample.Words) {
				t.Errorf("bounds after %d transfers = %v, want %v after %d",
					calls, *bounds, sample.After, len(sample.Words))
			}
		})
	}
}

func TestWallMapFrameReadErrorPreservesOrigin(t *testing.T) {
	InitBlobData()
	bounds := mapWallBounds_689580()
	saved := *bounds
	t.Cleanup(func() { *bounds = saved })
	before := mapWallBoundsPE32{minColumn: 41, minRow: 43, maxColumn: 79, maxRow: 83}
	*bounds = before

	calls := 0
	stream := testWallFrameStream{readOnly: true}
	stream.transfer = func(uint32) (uint32, error) {
		calls++
		if calls == 1 {
			return 12, nil
		}
		return 0, io.ErrUnexpectedEOF
	}
	if _, _, _, err := mapWallFrameIO(stream, nil, true, nil); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("header read error = %v, want %v", err, io.ErrUnexpectedEOF)
	}
	if calls != 2 || *bounds != before {
		t.Fatalf("bounds after %d transfers = %+v, want %+v after 2", calls, *bounds, before)
	}
}
