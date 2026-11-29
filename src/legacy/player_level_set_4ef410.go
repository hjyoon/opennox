package legacy

import "github.com/opennox/opennox/v1/server"

func playerLevelSetRuntime4EF410() server.PlayerLevelSetRuntime4EF410 {
	return server.PlayerLevelSetRuntime4EF410{
		ProtectExperience: func(token uint32, value float32) {
			setPlayerProtectedStat(token, uint32(x87TruncQwordLow(float64(value))))
		},
		ProtectLevel: func(token uint32, level uint8) {
			setPlayerProtectedStat(token, uint32(level))
		},
		ReadValues: playerReadValuesCall4EEDC0,
		BookAbility: func(kind, ability, index int32) {
			quickbarInsertBook45DBE0(uintptr(uint32(kind)), ability, index)
		},
		PauseFX: experienceLevelUpdateRuntime4EF2E0().PauseFX,
	}
}

func playerLevelSetCall4EF410(unit *server.Object, level uint8) {
	GetServer().S().PlayerLevelSet4EF410(
		unit,
		level,
		playerLevelSetRuntime4EF410(),
	)
}
