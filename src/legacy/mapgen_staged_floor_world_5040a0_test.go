package legacy

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenStagedFloorTilesBelongToLoadingWorld_5040A0(t *testing.T) {
	flags := noxflags.GetGame()
	noxflags.SetGame(noxflags.GameMapGeneration)
	count := memmap.PtrUint32(0x5D4594, stagedMapFloorTileCountOffset_75ADDC)
	oldHead, oldCount, oldFactory := mapStaging.tileHead, *count, game4TilesServiceFactory
	mapStaging.tileHead, *count = nil, 0
	t.Cleanup(func() {
		FreeMapgenTileList503F40()
		mapStaging.tileHead, *count, game4TilesServiceFactory = oldHead, oldCount, oldFactory
		noxflags.ResetGame()
		noxflags.SetGame(flags)
	})

	var tiles []int32
	game4TilesServiceFactory = func(world *server.Server) game4TilesServices {
		return game4TilesServices{
			snapshot:  func() [72]byte { return [72]byte{} },
			restore:   func(*[72]byte) {},
			image:     func(id int32) { tiles = append(tiles, id) },
			variation: func(int32) {},
			mode:      func(int32) {},
			base:      func(*mapgenWaypointPoint) {},
		}
	}
	read := func(world *server.Server, tile byte) {
		t.Helper()
		path := filepath.Join(t.TempDir(), "floor")
		if err := os.WriteFile(path, []byte{tile, 0, 0, 255, 0, 0}, 0o600); err != nil {
			t.Fatal(err)
		}
		input, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer input.Close()
		if err := readFloorRegionLayer(input, floorMapGridInWorld(world), 4, 4, false, world); err != nil {
			t.Fatal(err)
		}
	}
	first, second := new(server.Server), new(server.Server)
	t.Cleanup(func() {
		FreeMapStagingInWorld_503F40(first)
		FreeMapStagingInWorld_503F40(second)
		first.Floor.Free()
		second.Floor.Free()
	})
	read(first, 7)
	read(second, 23)
	if placeMapgenStagedTiles(0, 0, first) != 1 || !slices.Equal(tiles, []int32{7}) {
		t.Errorf("first world placed tiles %v, want [7]", tiles)
	}
	tiles = nil
	if placeMapgenStagedTiles(0, 0, second) != 1 || !slices.Equal(tiles, []int32{23}) {
		t.Errorf("second world placed tiles %v, want [23]", tiles)
	}
	if first.MapgenStaging.TileCount != 1 || second.MapgenStaging.TileCount != 1 || mapStaging.tileHead != nil || *count != 0 {
		t.Fatal("world staging published into the shared C list or count")
	}
	FreeMapStagingInWorld_503F40(first)
	if first.MapgenStaging.TileCount != 0 || first.MapgenStaging.Tiles != nil || second.MapgenStaging.TileCount != 1 {
		t.Fatal("freeing the first area's staging changed the second world")
	}
	tiles = nil
	if placeMapgenStagedTiles(0, 0, second) != 1 || !slices.Equal(tiles, []int32{23}) {
		t.Errorf("second world lost its staged tiles after cleanup: %v", tiles)
	}
}
