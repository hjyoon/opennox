package legacy

import (
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const worldTileCapacity = server.FloorGridSize

type floorTileState = server.FloorTileDefinitions

var floorTileStorage, _ = alloc.NewHigh(floorTileState{})

func worldTileCapacity411160() int32               { return worldTileCapacity }
func worldTileDefinitions411160() []server.TileDef { return floorTileStorage.Definitions[:] }

func floorTileDefinitionsInWorld(world *server.Server) *server.FloorTileDefinitions {
	if world == nil {
		return floorTileStorage
	}
	return &world.FloorTiles.FloorTileDefinitions
}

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

func thingTileCountCell411540() *uint32 { return &floorTileStorage.Count }
func thingTileOwner411540(definitionIndex uint32) *server.TileDef {
	return &floorTileStorage.Definitions[definitionIndex]
}

func FloorTileDefinitions_8632E0() []server.TileDef {
	return floorTileStorage.Active()
}
