package server

import "github.com/opennox/opennox/v1/common/ntype"

// MapgenStaging owns the parsed payload of one AreaMap record.
type MapgenStaging struct {
	Objects          *StagedMapObject
	Walls            *StagedMapWall
	Waypoints        *StagedMapWaypoint
	Tiles            *StagedFloorTile
	TileCount        uint32 // GAME.EXE 0075ADDC.
	SelectedIndex    uint32 // GAME.EXE 0097CB98.
	Selected         bool
	ArchiveIndex     uint32 // GAME.EXE 0075AD8C.
	Loaded           bool
	PlacementFlag    uint32 // GAME.EXE 0075AD88.
	Bounds           ntype.MapRegionCorners
	SourceWallOrigin ntype.MapWallGridOrigin
	HasSourceOrigin  bool
	ScriptSize       uint32 // GAME.EXE 0075AE30.
	ScriptPayload    []byte
}

type StagedMapObject struct {
	Object         *Object
	Next, Previous *StagedMapObject
}

type StagedMapWall struct {
	Wall           *Wall
	Next, Previous *StagedMapWall
}

type StagedMapWaypoint struct {
	Waypoint       *Waypoint
	Next, Previous *StagedMapWaypoint
}

type StagedFloorLayer struct {
	Fields   FloorTileFields
	Subtiles *FloorSubtile // PE32 +0x10.
}

type StagedFloorTile struct {
	Layer          *StagedFloorLayer
	X, Y           float32
	LayerKind      byte
	Previous, Next *StagedFloorTile
}
