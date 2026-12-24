package legacy

import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// mapgenTileStatePE32 holds the 18 DWORDs at 0097CB60 that 004D3C50 restores.
type mapgenTileStatePE32 struct {
	server.MapgenFloorBrushState         // +0x00 through +0x1B
	server.MapgenWallBrushState          // +0x1C through +0x2F
	selectedObjectType           uint32  // +0x30. Set by 00527957.
	nextObjectExtent             uint32  // +0x34. Set by 00503DA4.
	selectedArchiveIndex         uint32  // +0x38
	waypointKind                 byte    // +0x3C
	waypointKindHigh             [3]byte // +0x3D through +0x3F
	waypointAutoLink             uint32  // +0x40
	scratchFlag_97CBA4           uint32  // +0x44. Cleared at 004D3A8A and set at 004D3F70.
}

var (
	_ [72]byte   = [unsafe.Sizeof(mapgenTileStatePE32{})]byte{}
	_ [0x00]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.MapgenFloorBrushState)]byte{}
	_ [0x04]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.VariantMode)]byte{}
	_ [0x0C]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.BrushMode)]byte{}
	_ [0x10]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.EdgeTile)]byte{}
	_ [0x14]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.EdgeVariation)]byte{}
	_ [0x18]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.WallRebuildMode)]byte{}
	_ [0x1C]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.MergeWalls)]byte{}
	_ [0x20]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.RepeatWalls)]byte{}
	_ [0x24]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.Brush)]byte{}
	_ [0x30]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.selectedObjectType)]byte{}
	_ [0x38]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.selectedArchiveIndex)]byte{}
	_ [0x3C]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.waypointKind)]byte{}
	_ [0x40]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.waypointAutoLink)]byte{}
	_ [0x44]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.scratchFlag_97CBA4)]byte{}
)

func mapgenTileState_97CB60() *mapgenTileStatePE32 {
	return memmap.PtrT[mapgenTileStatePE32](mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
}

func mapgenTileInitState() *[72]byte {
	return memmap.PtrT[[72]byte](mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
}

func snapshotMapgenTileState_4D3C70() [72]byte {
	return *mapgenTileInitState()
}

func restoreMapgenTileState_4D3C50(state *[72]byte) {
	current := mapgenTileInitState()
	// GAME.EXE uses forward REP MOVSD. If the source overlaps the packed
	// block, each read sees the words already written by earlier iterations.
	for offset := 0; offset < len(current); offset += 4 {
		value := binary.LittleEndian.Uint32(state[offset:])
		binary.LittleEndian.PutUint32(current[offset:], value)
	}
}

func resetMapgenTileState_4D3A04() {
	// GAME.EXE clears the 18 words, then writes the nonzero editor defaults.
	*mapgenTileState_97CB60() = mapgenTileStatePE32{
		MapgenFloorBrushState: defaultMapgenFloorBrushState(),
		MapgenWallBrushState:  defaultMapgenWallBrushState(),
		nextObjectExtent:      1,
		selectedArchiveIndex:  math.MaxUint32,
		waypointKind:          2,
	}
}

func defaultMapgenFloorBrushState() server.MapgenFloorBrushState {
	return server.MapgenFloorBrushState{EdgeTile: emptyFloorPaintIndex, WallRebuildMode: 1}
}

type mapgenFloorEditor struct {
	world      *server.Server
	brush      *server.MapgenFloorBrushState
	edgeActive *uint32
	wallTile   *uint32
}

func mapgenFloorEditorInWorld(world *server.Server) mapgenFloorEditor {
	if world == nil {
		return legacyMapgenFloorEditor(nil)
	}
	workspace := &world.MapgenWorkspace
	return mapgenFloorEditor{world, &workspace.FloorBrush, &workspace.FloorEdgeSelectionActive, &workspace.WallBrush.Brush.TileIndex}
}

func legacyMapgenFloorEditor(world *server.Server) mapgenFloorEditor {
	state := mapgenTileState_97CB60()
	return mapgenFloorEditor{world, &state.MapgenFloorBrushState, &floorEditorState.edgeSelectionActive_8341F0, &state.Brush.TileIndex}
}

func mapgenRoomFloorEditor(world *server.Server) mapgenFloorEditor {
	if world == nil {
		return legacyMapgenFloorEditor(activeFloorWorld())
	}
	return mapgenFloorEditorInWorld(world)
}

func defaultMapgenWallBrushState() server.MapgenWallBrushState {
	return server.MapgenWallBrushState{MergeWalls: 1, RepeatWalls: 1}
}

func mapgenWallBrushStateInWorld(world *server.Server) *server.MapgenWallBrushState {
	if world != nil {
		return &world.MapgenWorkspace.WallBrush
	}
	return &mapgenTileState_97CB60().MapgenWallBrushState
}
