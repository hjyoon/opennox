package legacy

import (
	"encoding/binary"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func TestWallMapReadsFixedDefinitionSlots(t *testing.T) {
	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	bounds := mapWallBounds_689580()
	flags := memmap.PtrUint32(0x5D4594, mapTransferFlagsOffset_68902C)
	previousBounds, previousFlags, previousGameFlags := *bounds, *flags, noxflags.GetGame()
	t.Cleanup(func() {
		*bounds, *flags = previousBounds, previousFlags
		noxflags.ResetGame()
		noxflags.SetGame(previousGameFlags)
	})
	*flags = 0
	noxflags.UnsetGame(noxflags.GameMapGeneration)
	const retainedTile, health = 79, 244
	srv.Walls.DefinitionSlot_410D40(retainedTile).Health = health
	if srv.Walls.DefByInd(retainedTile) != nil {
		t.Fatal("fixture unexpectedly marks the retained wall slot as loaded")
	}
	for _, test := range []struct {
		name string
		tile byte
		ok   bool
	}{
		{"retained row", retainedTile, true},
		{"outside the table", 80, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			srv.Walls.Reset()
			var payload []byte
			for _, value := range []uint32{12, 12, 0, 0} {
				payload = binary.LittleEndian.AppendUint32(payload, value)
			}
			payload = append(payload, 1, test.tile, 0, 41, 5)
			path := filepath.Join(t.TempDir(), "walls.mapsection")
			if err := os.WriteFile(path, payload, 0o600); err != nil {
				t.Fatal(err)
			}
			stream, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()
			err = mapWallGridIO(stream, nil, 5, false, false, nil)
			loaded := srv.Walls.GetWallAtGrid(image.Pt(12, 12))
			if !test.ok {
				if err == nil || (loaded != nil && loaded.TileIndex == test.tile) {
					t.Fatalf("out-of-table tile was accepted or stored: wall=%+v, error=%v", loaded, err)
				}
				return
			}
			if err != nil || loaded == nil || loaded.TileIndex != retainedTile || loaded.Health != health {
				t.Fatalf("retained definition was not read: wall=%+v, error=%v", loaded, err)
			}
		})
	}
}
