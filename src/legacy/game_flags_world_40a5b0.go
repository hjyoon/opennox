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

// SetGameFlagsInWorld_40A4D0 preserves active-app notifications while updating an explicit world.
func SetGameFlagsInWorld_40A4D0(world *server.Server, mask noxflags.GameFlag) {
	if world == nil || world == activeGameSettingsWorld() {
		noxflags.SetGame(mask)
		return
	}
	if world.GameFlags.Set_40A4D0(mask, serverRuleDirtyWordInWorld_5D5360(world)) &&
		mask.Has(noxflags.GameSuddenDeath) && world.GameFlags.Flags_5D53A4.Has(noxflags.GameHost) {
		// GAME.EXE 0040A52B broadcasts this notice before the sudden death effects.
		world.NetPrintLineToAll("Settings.c:SuddenDeathStart")
	}
}

// UnsetGameFlagsInWorld_40A540 also clears the world's countdown override when requested.
func UnsetGameFlagsInWorld_40A540(world *server.Server, mask noxflags.GameFlag) {
	if world == nil || world == activeGameSettingsWorld() {
		noxflags.UnsetGame(mask)
		return
	}
	world.GameFlags.Unset_40A540(mask, serverRuleDirtyWordInWorld_5D5360(world))
}

// GameplayFlagsInWorld_417D90 reads the DWORD used by the team's gameplay rules.
func GameplayFlagsInWorld_417D90(world *server.Server) noxflags.GameplayFlag {
	if world == nil || world == activeGameSettingsWorld() {
		return noxflags.GetGamePlay()
	}
	return world.GameFlags.GameplayFlags_654D60
}

func UnsetGameplayFlagsInWorld_417D70(world *server.Server, mask noxflags.GameplayFlag) {
	if world == nil || world == activeGameSettingsWorld() {
		noxflags.UnsetGamePlay(mask)
		return
	}
	world.GameFlags.GameplayFlags_654D60 &^= mask
}
