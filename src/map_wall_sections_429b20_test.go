//go:build !server

package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/wall"
	"github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
)

type wallMapTestSection struct {
	name    string
	payload []byte
}

func newWallMapTestClient(t *testing.T) *Client {
	t.Helper()
	c := newClientMapObjectTestClient(t, "WallMapProbe")
	if c.srv.Walls.InitHigh() == 0 {
		t.Fatal("initialize wall grid")
	}
	t.Cleanup(c.srv.Walls.Free)
	return c
}

func writeWallMapTestFile(t *testing.T, sections ...wallMapTestSection) string {
	t.Helper()
	mapPath := filepath.Join(t.TempDir(), "walls.map")
	file, err := cryptfile.OpenFile(mapPath, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	mustWrite := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	mustWrite(file.WriteU32(maps.MagicOld))
	mustWrite(file.WriteU32(0)) // Header wall column.
	mustWrite(file.WriteU32(0)) // Header wall row.
	for _, section := range sections {
		mustWrite(file.WriteU8(byte(len(section.name) + 1)))
		_, err := file.Write(append([]byte(section.name), 0))
		mustWrite(err)
		mustWrite(file.BeginSection_426C90())
		_, err = file.Write(section.payload)
		mustWrite(err)
		mustWrite(file.EndSection_426D40())
	}
	mustWrite(file.WriteU8(0))
	mustWrite(file.Close())
	return mapPath
}

func testWallGridPayload(version uint16, column, row uint32, records ...byte) []byte {
	payload := binary.LittleEndian.AppendUint16(nil, version)
	for _, word := range [...]uint32{column, row, 0, 0} {
		payload = binary.LittleEndian.AppendUint32(payload, word)
	}
	return append(payload, records...)
}

func loadWallMapForTest(t *testing.T, c *Client, mapPath string, host bool) {
	t.Helper()
	noxflags.ResetGame()
	if !host {
		noxflags.SetGame(noxflags.GameClient)
		if err := c.readClientMapSections_4AC432(mapPath); err != nil {
			t.Fatal(err)
		}
		return
	}
	noxflags.SetGame(noxflags.GameHost)
	file, err := cryptfile.OpenFile(mapPath, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := readMapHeaderCRC_4AC458(file); err != nil {
		t.Fatal(err)
	}
	if err := c.srv.readServerMapSections_4CFCE0(file); err != nil {
		t.Fatal(err)
	}
}

func TestMapWallGridUsesLoadingWorld_429B20(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_MAP_WALL_GRID_WORLD_CHILD") {
		return
	}
	grid := image.Pt(12, 14)
	for _, fixture := range []struct {
		name     string
		payload  []byte
		existing bool
	}{
		{"dense", testWallGridPayload(5, 12, 14, 0x81, 0, 2, 44, 9), true},
		{"sparse", testWallGridPayload(7, 12, 14, 12, 14, 0x81, 0, 2, 44, 9, 0xff), false},
	} {
		mapPath := writeWallMapTestFile(t, wallMapTestSection{"WallMap", fixture.payload})
		for _, role := range []struct {
			name string
			host bool
		}{
			{"guest", false},
			{"server", true},
		} {
			t.Run(role.name+"/"+fixture.name, func(t *testing.T) {
				loading, other := newWallMapTestClient(t), newWallMapTestClient(t)
				loading.srv.Walls.DefinitionSlot_410D40(0).Health = 89
				other.srv.Walls.DefinitionSlot_410D40(0).Health = 203
				otherWall := other.srv.Walls.CreateAtGrid(grid)
				if otherWall == nil {
					t.Fatal("create a wall in the unrelated world")
				}
				otherWall.Direction, otherWall.Health = 6, 172
				beforeOther := *otherWall
				var wantZone uint16 = 44
				if fixture.existing {
					existing := loading.srv.Walls.CreateAtGrid(grid)
					if existing == nil {
						t.Fatal("create an existing wall in the loading world")
					}
					existing.AudioZoneWord = 0xab00
					wantZone |= 0xab00
				}
				noxClient, noxServer = other, other.srv
				loadWallMapForTest(t, loading, mapPath, role.host)
				got := loading.srv.Walls.GetWallAtGrid(grid)
				if got == nil {
					t.Errorf("loading world is missing its wall at %v", grid)
				} else if got.Direction != 1 || !got.WallFlags.Has(wall.Flag8) || got.TileIndex != 0 || got.Variation != 2 ||
					got.Health != 89 || got.AudioZoneWord != wantZone || got.Explored != 9 {
					t.Errorf("loaded wall fields changed: %+v", *got)
				}
				if *otherWall != beforeOther {
					t.Errorf("unrelated wall changed: direction=%d health=%d zone=%#x", otherWall.Direction, otherWall.Health, otherWall.AudioZoneWord)
				}
			})
		}
	}
}

func TestSparseMapWallSaveUsesItsWorldsMagicTile_429B20(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_MAP_WALL_SPARSE_SAVE_CHILD") {
		return
	}
	saving, other := newWallMapTestClient(t), newWallMapTestClient(t)
	saving.srv.Walls.MapMagicTileIndex_689590 = 1
	other.srv.Walls.MapMagicTileIndex_689590 = 2
	noxServer = other.srv
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	for index, coord := range []image.Point{image.Pt(12, 14), image.Pt(14, 14)} {
		w := saving.srv.Walls.CreateAtGrid(coord)
		if w == nil {
			t.Fatalf("create wall at %v", coord)
		}
		w.TileIndex, w.Direction, w.Explored = byte(index+1), 3, 9
	}
	fileName := filepath.Join(t.TempDir(), "wall-section.dat")
	file, err := cryptfile.OpenFile(fileName, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	if err := legacy.ReadWriteMapWallGrid_429B20(file, nil, saving.srv.Server); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(fileName)
	if err != nil {
		t.Fatal(err)
	}
	want := testWallGridPayload(7, 12, 14, 14, 14, 3, 2, 0, 100, 9, 0xff)
	binary.LittleEndian.PutUint32(want[10:], 3) // Span from column 12 through 14.
	binary.LittleEndian.PutUint32(want[14:], 1) // One occupied row.
	if !bytes.Equal(got, want) {
		t.Errorf("sparse wall section = %x, want %x", got, want)
	}
	saving.srv.Walls.ResetDefs()
	if saving.srv.Walls.MapMagicTileIndex_689590 != 0 || other.srv.Walls.MapMagicTileIndex_689590 != 2 {
		t.Error("reloading wall definitions did not reset just the selected world's cache")
	}
}
