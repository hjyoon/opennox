package legacy

import (
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const worldTileCapacity = 128

type floorTileState struct {
	count       uint32
	definitions [176]server.TileDef
}

var floorTileStorage, _ = alloc.NewHigh(floorTileState{})

func worldTileCapacity411160() int32               { return worldTileCapacity }
func worldTileDefinitions411160() []server.TileDef { return floorTileStorage.definitions[:] }

func thingTileCountCell411540() *uint32             { return &floorTileStorage.count }
func thingTileOwner411540(i uint32) *server.TileDef { return &floorTileStorage.definitions[i] }

func FloorTileDefinitions_8632E0() []server.TileDef {
	return worldTileDefinitions411160()[:floorTileStorage.count]
}
