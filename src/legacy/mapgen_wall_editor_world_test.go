package legacy

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenStagedWallMergeUsesItsWorld(t *testing.T) {
	InitBlobData()
	preserveMapgenWorkspaceSettings(t)
	legacyBrush := snapshotMapgenTileState_4D3C70()
	first := newMapgenTestWallGrid(t)
	setMapgenWallMergeMode_526C80(0, first)
	second := newMapgenTestWallGrid(t)
	setMapgenWallMergeMode_526C80(1, second)
	for _, sample := range []struct {
		world     *server.Server
		direction byte
	}{{first, 1}, {second, 2}} {
		grid := image.Pt(8, 12)
		wall := sample.world.Walls.CreateAtGrid(grid)
		wall.Direction = 0
		sample.world.MapgenStaging.Walls = &server.StagedMapWall{Wall: &server.Wall{GridX: 8, GridY: 12, Direction: 1}}
		if result := placeMapgenStagedWalls(0, 0, sample.world); result != 1 || wall.Direction != sample.direction {
			t.Errorf("wall placement result %d, direction %d, want 1/%d", result, wall.Direction, sample.direction)
		}
	}
	if snapshotMapgenTileState_4D3C70() != legacyBrush {
		t.Fatal("staged walls changed the legacy brush")
	}
}

func TestMapgenWallBrushAndSecretRemovalUseTheirWorld(t *testing.T) {
	InitBlobData()
	preserveMapgenWorkspaceSettings(t)
	first, second := newMapgenTestWallGrid(t), newMapgenTestWallGrid(t)
	point, grid := mapgenWaypointPoint{}, image.Pt(128, 128)
	for i, world := range []*server.Server{first, second} {
		index := i + 1
		readEmptyWallTestDefinitions(t, world, index+1)
		definition := world.Walls.DefByInd(index)
		copy(definition.NameBytes[:], "Stone")
		definition.VariationCounts[0][i] = 5
		if selectMapgenWallDefinitionInWorld_526CA0("Stone", world) != 1 || selectMapgenWallDirection_526D50(legacyInt32(i), world) != 1 {
			t.Fatal("could not select the wall brush")
		}
		world.MapgenWorkspace.WallBrush.Brush.Variation = uint32(index)
	}
	for i, world := range []*server.Server{first, second} {
		if result := placeMapgenWall_526E60(&point.x, world); result != 1 {
			t.Fatalf("world %d wall placement returned %d", i, result)
		}
		wall := world.Walls.GetWallAtGrid(grid)
		if wall == nil || wall.TileIndex != byte(i+1) || wall.Direction != byte(i) || wall.Variation != byte(i+1) {
			t.Fatalf("world %d used the wrong wall brush: %+v", i, wall)
		}
		secret, _ := alloc.New(server.SecretWall{})
		if secret == nil {
			t.Fatal("could not allocate a secret wall record")
		}
		*secret = server.SecretWall{Wall: wall, GridX: 128, GridY: 128}
		world.Walls.AddSecret_410760(secret)
		t.Cleanup(world.Walls.ClearSecret_410730)
		wall.AttachSecret(secret, uint16(i+1))
	}
	secondSecret := second.Walls.FirstSecret_410780()
	secondWall := second.Walls.GetWallAtGrid(grid)
	if got := removeMapgenWall_527030(&point, first); got != 1 || first.Walls.GetWallAtGrid(grid) != nil || first.Walls.FirstSecret_410780() != nil {
		t.Fatalf("wall removal returned %d with wall %p and secret %p left", got, first.Walls.GetWallAtGrid(grid), first.Walls.FirstSecret_410780())
	}
	if secondWall == nil || second.Walls.GetWallAtGrid(grid) != secondWall || second.Walls.FirstSecret_410780() != secondSecret {
		t.Fatal("wall removal changed the active world's wall or secret list")
	}
}

func TestMapgenWorldResetKeepsLegacyBrush(t *testing.T) {
	preserveMapgenWorkspaceSettings(t)
	PlatformTicks = func() uint64 { return 983 }
	old := snapshotMapgenTileState_4D3C70()
	old[0], old[0x1c], old[0x20], old[0x24] = 7, 0, 0, 13
	restoreMapgenTileState_4D3C50(&old)
	world := new(server.Server)
	world.MapgenWorkspace.FloorBrush.SelectedTile = 42
	world.MapgenWorkspace.FloorEdgeSelectionActive = 1
	world.MapgenWorkspace.WallBrush.Brush.TileIndex = 21
	if InitializeMapgenAreaArchiveInWorld_4D39F0(t.TempDir(), world) != 0 || snapshotMapgenTileState_4D3C70() != old ||
		world.MapgenWorkspace.FloorBrush != defaultMapgenFloorBrushState() || world.MapgenWorkspace.FloorEdgeSelectionActive != 1 ||
		world.MapgenWorkspace.WallBrush != defaultMapgenWallBrushState() {
		t.Fatal("workspace reset changed the legacy editor or retained the previous world's brushes")
	}
}
