package server

// MapgenWorkspace owns a generation's archive, decor index and script files.
type MapgenWorkspace struct {
	Directory    string
	ArchivePath  string
	Archive      []MapgenArchiveEntry
	DecorRecords [][64]byte // GAME.EXE 00526950 builds 64-byte decoration rows.
	Script       MapgenScriptWorkspace
	Placement    MapgenPlacementState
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
