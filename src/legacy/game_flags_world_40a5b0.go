package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// GameFlagsInWorld_40A5B0 reads the game flag DWORD for the requested world.
func GameFlagsInWorld_40A5B0(world *server.Server) noxflags.GameFlag {
	if world == nil || world == activeGameSettingsWorld() {
		return noxflags.GetGame()
	}
	return world.GameFlags.Flags_5D53A4
}
