package legacy

import "github.com/opennox/opennox/v1/server"

func experienceLevelUpdateRuntime4EF2E0() server.ExperienceLevelUpdateRuntime4EF2E0 {
	return server.ExperienceLevelUpdateRuntime4EF2E0{
		GameGet: func() int32 {
			if CoopSaveRequested_4DB1B0() {
				return 1
			}
			return 0
		},
		GameSubActive: func() bool {
			return CoopSaveExit_4DB1C0() != nil
		},
		ProtectLevel: func(token uint32, level uint8) {
			addPlayerProtectedStat(token, uint32(level))
		},
		ReadValues: playerReadValuesCall4EEDC0,
		PauseFX: func(unit *server.Object, mode int32) {
			pauseFXStartCall57AF30(unit, mode)
		},
		SendLineMessage: Nox_xxx_netSendLineMessage_4D9EB0,
	}
}

func experienceLevelUpdateCall4EF2E0(unit *server.Object) {
	GetServer().S().ExperienceLevelUpdate4EF2E0(
		unit,
		experienceLevelUpdateRuntime4EF2E0(),
	)
}
