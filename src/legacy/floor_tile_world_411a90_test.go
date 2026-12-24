package legacy

import (
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestFloorLookupAndBrushUseTheirWorld_411A90(t *testing.T) {
	state := snapshotMapgenTileState_4D3C70()
	previousHead, previousCache := mapStaging.tileHead, floorCache
	mapStaging.tileHead = nil
	t.Cleanup(func() {
		mapStaging.tileHead, floorCache = previousHead, previousCache
		restoreMapgenTileState_4D3C50(&state)
	})
	newWorld := func(names [4]string, columns byte) *server.Server {
		world := new(server.Server)
		world.Floor.Init()
		t.Cleanup(world.Floor.Free)
		world.Floor.Columns()[2][2].Lower.TileIndex = 1
		world.FloorTiles.Count = 4
		for i, name := range names {
			tile := &world.FloorTiles.Definitions[i]
			copy(tile.NameBuf[:], name)
			tile.VariantColumns, tile.VariantRows = columns, 3
		}
		return world
	}
	first := newWorld([4]string{"Stone", "WaterNoTeleport", "WaterDeepNoTeleport", "TransparentFloor"}, 2)
	second := newWorld([4]string{"TransparentFloor", "Stone", "WaterNoTeleport", "WaterDeepNoTeleport"}, 4)
	point := types.Ptf(113, 121) // Lower layer at column 2, row 2.
	if tileAllowsTeleportInWorld411A90(&point, first) != 1 || tileAllowsTeleportInWorld411A90(&point, second) != 0 ||
		tileAllowsTeleportInWorld411A90(&point, first) != 1 {
		t.Fatal("the two teleport lookups shared the indices for tile 1")
	}
	second.Floor.Columns()[2][2].Lower.TileIndex = 2
	if tileAllowsTeleportInWorld411A90(&point, second) != 1 {
		t.Fatal("the second world did not find its own WaterNoTeleport tile")
	}

	water := alloc.InternCString("WaterNoTeleport")
	if selectMapgenTileByNameInWorld_51D4D0(first, water) != 1 || mapgenTileState_97CB60().selectedTile != 1 ||
		selectMapgenTileVariantInWorld_51D570(first, 6) != 0 {
		t.Fatal("the first world's 2x3 water variants were not selected")
	}
	if selectMapgenTileByNameInWorld_51D4D0(second, water) != 1 || mapgenTileState_97CB60().selectedTile != 2 ||
		selectMapgenTileVariantInWorld_51D570(second, 6) != 1 {
		t.Fatal("the second world's 4x3 water variants were not selected")
	}
	mapgenTileState_97CB60().brushMode = 0
	setMapgenVariantMode_51D5C0(0)
	brush := mapgenFloorBrush{tileID: 1}
	for i, world := range []*server.Server{first, second} {
		variant := int32(2 + i*2)
		if applyMapgenFloorBrushInWorld_51DA70(2, 2, &brush, floorMapLowerLayer, 0, world) != 1 ||
			world.Floor.Columns()[2][2].Lower.TileVariant != variant {
			t.Fatalf("world %d did not paint tile 1 with variant %d", i, variant)
		}
	}

	placeMapgenStagedTiles(0, 0, first)
	placeMapgenStagedTiles(0, 0, second)
	if *first.FloorTiles.TransparentTileIndex() != 3 || *second.FloorTiles.TransparentTileIndex() != 0 {
		t.Fatal("staged floor placement shared the TransparentFloor cache")
	}
}
