package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

type wallMapByteCapture struct {
	data       []byte
	afterWrite func(int)
}

func (w *wallMapByteCapture) WriteU8(value byte) error {
	index := len(w.data)
	w.data = append(w.data, value)
	w.afterWrite(index)
	return nil
}

func TestWallMapWritePayloadAgainstOriginal(t *testing.T) {
	fixture, err := os.ReadFile("testdata/wall_map_write_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name      string
		Sparse    bool
		Editor    bool
		Late      bool
		Zone      string
		Direction byte
		Flags     wall.Flags
		Tile      byte
		Variation byte
		Explored  uint32
		Corners   *[4][2]int32
		Frame     [4]uint32
		Payload   []byte
	}
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 22 {
		t.Fatalf("original wall writer cases = %d, want 22", len(cases))
	}

	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	magic := memmap.PtrUint8(0x5D4594, mapMagicWallTileIndexOffset_689590)
	bounds := mapWallBounds_689580()
	ray := memmap.PtrUint32(0x5D4594, mapPolygonRaySequenceOffset_663EC4)
	polygon := mapPolygonByIndex(1)
	oldFlags, oldMagic, oldBounds, oldRay := noxflags.GetGame(), *magic, *bounds, *ray
	oldCount, oldPolygon, oldIndices := worldWordStorage.nextMapPolygonIndex_595BC0, *polygon, mapPolygonVertexData[1]
	var oldVertices [4]Nox_polygon_angle_data
	indices := [4]uint32{1, 2, 3, 4}
	for i, index := range indices {
		oldVertices[i] = *mapPolygonVertexByIndex(index)
	}
	t.Cleanup(func() {
		*magic, *bounds, *ray = oldMagic, oldBounds, oldRay
		worldWordStorage.nextMapPolygonIndex_595BC0, *polygon, mapPolygonVertexData[1] = oldCount, oldPolygon, oldIndices
		for i, index := range indices {
			*mapPolygonVertexByIndex(index) = oldVertices[i]
		}
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	*magic = 7

	for _, sample := range cases {
		t.Run(sample.Name+"/sparse="+strconv.FormatBool(sample.Sparse), func(t *testing.T) {
			noxflags.UnsetGame(noxflags.GameMapEditor)
			if sample.Editor {
				noxflags.SetGame(noxflags.GameMapEditor)
			}
			worldWordStorage.nextMapPolygonIndex_595BC0 = 1
			*ray = 0
			if sample.Zone != "" {
				left := int32(320)
				if sample.Zone == "near" {
					left = 337
				}
				*polygon = mapPolygonRecord{
					Index: 1, Active: 1, VertexCount: 4, AudioZone: 74,
					Bounds: [4]int32{left, 412, 352, 439},
				}
				points := [4][2]int32{{left, 412}, {352, 412}, {352, 439}, {left, 439}}
				for i, index := range indices {
					*mapPolygonVertexByIndex(index) = Nox_polygon_angle_data{
						Index: index, Active: 1, X: float32(points[i][0]), Y: float32(points[i][1]),
					}
				}
				mapPolygonVertexData[1] = &indices[0]
				worldWordStorage.nextMapPolygonIndex_595BC0 = 2
			}

			srv.Walls.Reset()
			tile := srv.Walls.CreateAtGrid(image.Pt(14, 18))
			if tile == nil {
				t.Fatal("could not place the test wall")
			}
			tile.Direction, tile.WallFlags = sample.Direction, sample.Flags
			tile.TileIndex, tile.Variation, tile.Explored = sample.Tile, sample.Variation, sample.Explored
			if sample.Late {
				// In the original the next field is read after the previous transfer.
				directionIndex, trailing := 0, 3
				if sample.Sparse {
					directionIndex, trailing = 2, 1
				}
				stream := wallMapByteCapture{afterWrite: func(index int) {
					switch index {
					case directionIndex - 1:
						tile.WallFlags = wall.Flag8
					case directionIndex:
						tile.TileIndex = 11
					case directionIndex + 1:
						tile.Variation = 12
					case directionIndex + 3:
						tile.Explored = 0xdeadbe5c
					}
				}}
				if err := writeMapWall(&stream, tile, sample.Sparse, mapPolygonTable{}); err != nil {
					t.Fatal(err)
				}
				if want := sample.Payload[:len(sample.Payload)-trailing]; !bytes.Equal(stream.data, want) {
					t.Fatalf("live wall record = % x, want % x", stream.data, want)
				}
				return
			}

			file := filepath.Join(t.TempDir(), "wall-map.bin")
			cf, err := cryptfile.OpenFile(file, cryptfile.WriteOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			version := int16(5)
			if sample.Sparse {
				version = 7
			}
			var region *ntype.MapRegionCorners
			if c := sample.Corners; c != nil {
				corner := func(point [2]int32) ntype.Point32 {
					return ntype.Point32{X: wall.GridStep * point[0], Y: wall.GridStep * point[1]}
				}
				region = &ntype.MapRegionCorners{North: corner(c[0]), West: corner(c[1]), East: corner(c[2]), South: corner(c[3])}
			}
			writeErr := mapWallGridIO(cf, region, version, sample.Sparse, false, nil)
			closeErr := cf.Close()
			if writeErr != nil || closeErr != nil {
				t.Fatalf("write wall grid = %v, close = %v", writeErr, closeErr)
			}
			got, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var want []byte
			for _, word := range sample.Frame {
				want = binary.LittleEndian.AppendUint32(want, word)
			}
			want = append(want, sample.Payload...)
			if !bytes.Equal(got, want) {
				t.Fatalf("wall grid = % x, want % x", got, want)
			}
		})
	}
}
