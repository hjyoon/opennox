package legacy

import (
	"bytes"
	"encoding/json"
	"image"
	"io"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

type testWallSaveStream struct {
	testWallFrameStream
	wallMapByteCapture
}

func (s *testWallSaveStream) ReadWriteU16(value uint16) (uint16, error) { return value, nil }
func (s *testWallSaveStream) ReadU8() (byte, error)                     { return 0, io.EOF }

func TestWallMapWriteScanAgainstOriginal(t *testing.T) {
	data, err := os.ReadFile("testdata/wall_map_write_scan_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Name        string
		Sparse      bool
		Points      [][2]int
		Byte, Word  *int
		Column, Row *int32
		AddWall     *[2]int
		Header      []int32
		Payload     []byte
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 16 {
		t.Fatalf("original wall scan cases = %d, want 16", len(samples))
	}

	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	bounds := mapWallBounds_689580()
	magic := memmap.PtrUint8(0x5D4594, mapMagicWallTileIndexOffset_689590)
	oldBounds, oldMagic, oldFlags := *bounds, *magic, noxflags.GetGame()
	previousPolygonCount := worldWordStorage.nextMapPolygonIndex_595BC0
	t.Cleanup(func() {
		*bounds, *magic = oldBounds, oldMagic
		worldWordStorage.nextMapPolygonIndex_595BC0 = previousPolygonCount
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	*magic = 7
	worldWordStorage.nextMapPolygonIndex_595BC0 = 1
	noxflags.UnsetGame(noxflags.GameMapEditor)

	for _, sample := range samples {
		t.Run(sample.Name+"/sparse="+strconv.FormatBool(sample.Sparse), func(t *testing.T) {
			srv.Walls.Reset()
			placeWall := func(xy [2]int) {
				w := srv.Walls.CreateAtGrid(image.Pt(xy[0], xy[1]))
				if w == nil {
					t.Fatalf("could not place wall at %v", xy)
				}
				w.Direction, w.TileIndex, w.Variation = 2, 1, 3
				w.WallFlags = wall.Flag8
				w.Explored = uint32(xy[0] + xy[1])
			}
			for _, xy := range sample.Points {
				placeWall(xy)
			}
			changeOrigin := func() {
				if sample.Column != nil {
					bounds.minColumn = *sample.Column
				}
				if sample.Row != nil {
					bounds.minRow = *sample.Row
				}
				if sample.AddWall != nil {
					placeWall(*sample.AddWall)
				}
			}

			var header []int32
			var stream testWallSaveStream
			stream.transfer = func(value uint32) (uint32, error) {
				if sample.Word != nil && *sample.Word == len(header) {
					changeOrigin()
				}
				header = append(header, int32(value))
				return value, nil
			}
			stream.afterWrite = func(index int) {
				if sample.Byte != nil && *sample.Byte == index {
					changeOrigin()
				}
			}
			version := int16(5)
			if sample.Sparse {
				version = 7
			}
			if err := mapWallGridIO(&stream, nil, version, sample.Sparse, false, nil); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(header, sample.Header) || !bytes.Equal(stream.data, sample.Payload) {
				t.Errorf("wall scan header %v, data % x, want header %v, data % x",
					header, stream.data, sample.Header, sample.Payload)
			}
		})
	}
}
