package legacy

import "github.com/opennox/opennox/v1/server"

// GAME.EXE 0043AF70 reads the primary connection mode at 0059C56C.
var connectionMode_59C56C uint32 = 2

// GAME.EXE 0043AF50 sets this word when the primary connection mode is 1.
var internetGameFlag_85B7B0 uint32

func ConnectionMode_43AF70() uint32 { return connectionMode_59C56C }

// ConnectionModeInWorld_43AF70 reads the primary mode of the requested game.
func ConnectionModeInWorld_43AF70(world *server.Server) uint32 {
	if usesSharedMapState(world) {
		return ConnectionMode_43AF70()
	}
	return world.ConnectionMode_59C56C
}

func SetConnectionMode_43AF50(mode int) {
	connectionMode_59C56C = uint32(mode)
	SetInternetGameFlag_85B7B0(bool2int(mode == 1))
}

// SetLobbyListViewState_438450 selects list mode and clears the Westwood region selection.
func SetLobbyListViewState_438450(internet bool) {
	SetLobbyListMode_59C570(1)
	if internet {
		SetLobbySelectedRegion_59C574(-1)
	}
}

func InternetGameFlag_85B7B0() int { return int(internetGameFlag_85B7B0) }

// InternetGameFlagInWorld_85B7B0 reads the requested game's replication flag.
func InternetGameFlagInWorld_85B7B0(world *server.Server) uint32 {
	if usesSharedMapState(world) {
		return internetGameFlag_85B7B0
	}
	return world.InternetGameFlag_85B7B0
}

func SetInternetGameFlag_85B7B0(flag int) { internetGameFlag_85B7B0 = uint32(flag) }

func usesInternetServerControls() bool {
	// The Westwood browser advertises Internet games over the Go transport.
	return internetGameFlag_85B7B0 == 1 || GetServer().S().Announce
}
