package legacy

import (
	"cmp"
	"encoding/json"
	"image"
	"io"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type wallMapReadSnapshot struct {
	X, Y                   byte
	Staged                 bool
	Direction, Flags, Tile byte
	Variation, Health      byte
	Zone                   uint16
	Explored               uint32
}

type wallMapFixtureReader struct {
	version uint16
	payload []byte
	reads   int
	change  func(int)
}

func (r *wallMapFixtureReader) ReadOnly() bool { return true }

func (r *wallMapFixtureReader) read() {
	r.change(r.reads)
	r.reads++
}

func (r *wallMapFixtureReader) ReadWriteU16(uint16) (uint16, error) {
	r.read()
	return r.version, nil
}

func (r *wallMapFixtureReader) ReadWriteU32(uint32) (uint32, error) {
	values := [...]uint32{12, 14, 2, 0}
	value := values[r.reads-1]
	r.read()
	return value, nil
}

func (r *wallMapFixtureReader) ReadU8() (byte, error) {
	offset := r.reads - 5
	if offset >= len(r.payload) {
		return 0, io.EOF
	}
	value := r.payload[offset]
	r.read()
	return value, nil
}

func (r *wallMapFixtureReader) WriteU8(byte) error { return io.ErrClosedPipe }

func TestWallMapReaderStateAgainstOriginal(t *testing.T) {
	var samples []struct {
		Name         string
		Version      uint16
		Stage, Merge bool
		Change       *struct {
			At    int
			Field string
			Value int32
		}
		Walls     []wallMapReadSnapshot
		Transfers int
	}
	data, err := os.ReadFile("testdata/wall_map_reader_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}

	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	srv.Walls.DefinitionSlot_410D40(0).Health = 23
	bounds := mapWallBounds_689580()
	oldBounds, oldGameFlags, oldHead := *bounds, noxflags.GetGame(), mapStaging.wallHead
	t.Cleanup(func() {
		*bounds, mapStaging.wallHead = oldBounds, oldHead
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
	})
	for _, offset := range [...]uintptr{mapTransferFlagsOffset_68902C, mapBreakableWallNextIDOffset_689574, mapSecretWallNextIDOffset_68957C} {
		field := memmap.PtrUint32(0x5D4594, offset)
		previous := *field
		t.Cleanup(func() { *field = previous })
	}
	magic := memmap.PtrUint8(0x5D4594, mapMagicWallTileIndexOffset_689590)
	previousMagic := *magic
	t.Cleanup(func() { *magic = previousMagic })
	*magic = 7
	merge := memmap.PtrUint32(0x5D4594, mapTransferFlagsOffset_68902C)
	setStaging := func(enabled bool) {
		if enabled {
			noxflags.SetGame(noxflags.GameMapGeneration)
		} else {
			noxflags.UnsetGame(noxflags.GameMapGeneration)
		}
	}

	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) {
			srv.Walls.Reset()
			mapStaging.wallHead = nil
			t.Cleanup(func() { FreeMapgenWallList503F40(false) })
			srv.Walls.CreateAtGrid(image.Pt(12, 14))
			srv.Walls.CreateAtGrid(image.Pt(14, 14))
			setStaging(sample.Stage)
			*merge = uint32(bool2int(sample.Merge))
			payload := []byte{0x81, 0, 3, 42, 101, 0xff, 0x82, 0, 4, 77, 202}
			switch sample.Version {
			case 6:
				payload = []byte{12, 14, 0x81, 0, 3, 42, 14, 14, 0x82, 0, 4, 77, 0xff}
			case 7:
				payload = []byte{12, 14, 0x81, 0, 3, 42, 101, 14, 14, 0x82, 0, 4, 77, 202, 0xff}
			}
			cf := wallMapFixtureReader{version: sample.Version, payload: payload, change: func(at int) {
				if change := sample.Change; change != nil && change.At == at {
					switch change.Field {
					case "column":
						bounds.MinColumn = change.Value
					case "merge":
						*merge = uint32(change.Value)
					case "stage":
						setStaging(change.Value != 0)
					default:
						t.Errorf("unrecognized fixture field %q", change.Field)
					}
				}
			}}
			if err := transferMapWallGrid(&cf, nil, nil); err != nil {
				t.Fatal(err)
			}
			var got []wallMapReadSnapshot
			record := func(w *server.Wall, staged bool) {
				got = append(got, wallMapReadSnapshot{
					X: w.GridX, Y: w.GridY, Staged: staged, Direction: w.Direction,
					Flags: byte(w.WallFlags), Tile: w.TileIndex, Variation: w.Variation,
					Health: w.Health, Zone: w.AudioZoneWord, Explored: w.Explored,
				})
			}
			srv.Walls.EachWallRaw(func(w *server.Wall) bool {
				record(w, false)
				return true
			})
			for node := mapStaging.wallHead; node != nil; node = node.Next {
				record(node.Wall, true)
			}
			slices.SortFunc(got, func(a, b wallMapReadSnapshot) int {
				if a.Y != b.Y {
					return cmp.Compare(a.Y, b.Y)
				}
				if a.X != b.X {
					return cmp.Compare(a.X, b.X)
				}
				return cmp.Compare(bool2int(a.Staged), bool2int(b.Staged))
			})
			if !slices.Equal(got, sample.Walls) || cf.reads != sample.Transfers {
				t.Errorf("wall transfer got %+v in %d reads, want %+v in %d", got, cf.reads, sample.Walls, sample.Transfers)
			}
		})
	}
}
