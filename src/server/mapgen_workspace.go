package server

import "strings"

// MapgenWorkspace owns the server's map generation state.
type MapgenWorkspace struct {
	areaName          string // Initial value at GAME.EXE 005B74E4 is "castle".
	areaNameSet       bool
	SavedWorldObjects *Object // GAME.EXE 0074EFE0 is read after the final map reset.
	Directory         string
	ArchivePath       string
	Archive           []MapgenArchiveEntry
	DecorRecords      [][64]byte // GAME.EXE 00526950 builds 64-byte decoration rows.
	Script            MapgenScriptWorkspace
	Placement         MapgenPlacementState
	FloorBrush        MapgenFloorBrushState
	WallBrush         MapgenWallBrushState
	// GAME.EXE 008341F0 is outside the saved brush and survives its reset.
	FloorEdgeSelectionActive uint32
}

func (w *MapgenWorkspace) AreaName() string {
	if !w.areaNameSet {
		return "castle"
	}
	return w.areaName
}

func (w *MapgenWorkspace) SetAreaName(name string) {
	w.areaName, _, _ = strings.Cut(name, "\x00")
	w.areaNameSet = true
}

type MapgenArchiveEntry struct {
	Name                  string
	WidthBits, HeightBits uint32
	FileOffset            int32
}

type MapgenScriptWorkspace struct {
	Directory        string
	PlacementOrdinal uint32 // GAME.EXE 0097CB44.
	PlacedCount      uint32 // GAME.EXE 0097CB40.
	MergeStarted     uint32 // GAME.EXE 0075ADF0.
	ObjectPath       string
	ReadyToSave      bool
}

// MapgenPlacementState tracks the objects and waypoint links emitted by one generation.
type MapgenPlacementState struct {
	LastWaypoint     *Waypoint // GAME.EXE 00833960.
	ObjectType       uint32    // GAME.EXE 0097CB90.
	NextObjectExtent uint32    // GAME.EXE 0097CB94.
	WaypointKind     byte      // GAME.EXE 0097CB9C.
	WaypointAutoLink uint32    // GAME.EXE 0097CBA0.
}

// MapgenFloorBrushState contains the seven floor editing DWORDs at 0097CB60.
type MapgenFloorBrushState struct {
	SelectedTile    uint32 // 0097CB60.
	VariantMode     uint32 // 0097CB64.
	SelectedVariant uint32 // 0097CB68.
	BrushMode       uint32 // 0097CB6C.
	EdgeTile        uint32 // 0097CB70.
	EdgeVariation   uint32 // 0097CB74.
	WallRebuildMode uint32 // 0097CB78.
}

// MapgenWallBrushState contains the five wall editing DWORDs at 0097CB7C.
type MapgenWallBrushState struct {
	MergeWalls  uint32 // 0097CB7C.
	RepeatWalls uint32 // 0097CB80.
	Brush       MapgenWallBrush
}

type MapgenWallBrush struct {
	TileIndex uint32 // 0097CB84, read as a DWORD at 00526E60 and a byte at 00526F16.
	Direction uint32 // 0097CB88, set at 00526D5D.
	Variation uint32 // 0097CB8C, read at 00526F4C when repetition is off.
}
