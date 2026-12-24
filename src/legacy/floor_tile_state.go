package legacy

import (
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const worldTileCapacity = server.FloorGridSize

type floorTileState struct {
	count       uint32              // GAME.EXE 00611C44.
	definitions [176]server.TileDef // GAME.EXE 008632E0, PE32 stride 0x3C.
}

var floorTileStorage, _ = alloc.NewHigh(floorTileState{})

func worldTileCapacity411160() int32               { return worldTileCapacity }
func worldTileDefinitions411160() []server.TileDef { return floorTileStorage.definitions[:] }

func activeFloorWorld() *server.Server {
	if GetServer == nil {
		return nil
	}
	host := GetServer()
	if host == nil {
		return nil
	}
	world := host.S()
	if world == nil || world.Floor.Columns() == nil {
		return nil
	}
	return world
}

func thingTileCountCell411540() *uint32 { return &floorTileStorage.count }
func thingTileOwner411540(definitionIndex uint32) *server.TileDef {
	return &floorTileStorage.definitions[definitionIndex]
}

func FloorTileDefinitions_8632E0() []server.TileDef {
	return worldTileDefinitions411160()[:floorTileStorage.count]
}
