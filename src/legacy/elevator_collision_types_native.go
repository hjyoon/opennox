package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func elevatorCollisionRuntime(world *server.Server) (*server.Server, func(string) int) {
	if world != nil {
		return world, world.Types.ElevatorCollisionType_551BF0
	}
	return GetServer().S(), elevatorCollisionTypeNative551BF0
}

// Initialization runs after the collision caller caches its update pointer.
func elevatorCollisionTypeNative551BF0(name string) int {
	if memmap.Uint32(0x5D4594, elevatorCollisionTypesReadyOffset_834B34) == 0 {
		initElevatorCollisionTypes_551BF0()
	}
	var index uintptr
	switch name {
	case "SmallFist":
		index = 0
	case "MediumFist":
		index = 1
	case "LargeFist":
		index = 2
	case "Meteor":
		index = 3
	default:
		panic("unknown elevator collision type")
	}
	return int(memmap.Uint32(0x5D4594, elevatorCollisionTypesOffset_834B24+4*index))
}
