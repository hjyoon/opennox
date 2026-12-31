package legacy

import "github.com/opennox/opennox/v1/server"

// These editor operations have no known caller in the game loop. The
// original reference points to a saved wall, not necessarily the live one.
type mapgenWallHandle struct {
	wall *server.Wall // PE32 +0x00
}

func (ref *mapgenWallHandle) tileIndex_5272B0(world *server.Server) int32 {
	if ref == nil || ref.wall == nil {
		return -1
	}
	if live := mapgenServerInWorld(world).Walls.GetWallAtGrid(ref.wall.GridPos()); live != nil {
		return int32(live.TileIndex)
	}
	return 0
}

func (ref *mapgenWallHandle) direction_5272F0(world *server.Server) int32 {
	if ref == nil || ref.wall == nil {
		return -1
	}
	if live := mapgenServerInWorld(world).Walls.GetWallAtGrid(ref.wall.GridPos()); live != nil {
		return int32(live.Direction)
	}
	return 0
}

func (ref *mapgenWallHandle) variation_527330() int32 {
	if ref == nil || ref.wall == nil {
		return -1
	}
	return int32(ref.wall.Variation)
}

type mapgenTileHandle struct {
	token    uint32           // PE32 +0x00. Only tested for zero.
	position mapgenWorldPoint // PE32 +0x04
}

func (ref *mapgenTileHandle) erase_51D6A0(world *server.Server) bool {
	if ref == nil || ref.token == 0 {
		return false
	}
	editor := mapgenRoomFloorEditor(world)
	return ref.eraseWithBrush(world, editor.paintTile, func(at *mapgenWorldPoint) bool {
		return rebuildMapgenWallsAt_527380(at, editor.world, editor.wallTile)
	})
}

func (ref *mapgenTileHandle) eraseWithBrush(world *server.Server, paint func(*mapgenWorldPoint) int32, rebuild func(*mapgenWorldPoint) bool) bool {
	brush := mapgenFloorEditorInWorld(world).brush
	var saved mapgenTileStatePE32
	if world == nil {
		saved = *mapgenTileState_97CB60()
	} else {
		saved.MapgenFloorBrushState = *brush
		saved.MapgenWallBrushState = world.MapgenWorkspace.WallBrush
	}
	// 0051D4D0 selects NONE independently of the tile definition table.
	brush.SelectedTile = emptyFloorPaintIndex
	if paint(&ref.position) == 0 || (brush.WallRebuildMode == 1 && !rebuild(&ref.position)) {
		// Both failure exits precede 0051D717. Keep the brush and handle.
		return false
	}
	if world == nil {
		*mapgenTileState_97CB60() = saved
	} else {
		*brush = saved.MapgenFloorBrushState
		world.MapgenWorkspace.WallBrush = saved.MapgenWallBrushState
	}
	*ref = mapgenTileHandle{}
	return true
}
