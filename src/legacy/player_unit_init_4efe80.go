package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Nox_xxx_protectGoldDelta_56F920 applies the scalar protection update used
// by 004FA590/004FA5D0 without passing a native Object pointer through their
// original int-typed ABI.

func playerUnitInitRuntime4EFE80() server.PlayerUnitInitRuntime4EFE80 {
	s := GetServer().S()
	return server.PlayerUnitInitRuntime4EFE80{
		ProtectGold: Nox_xxx_protectGoldDelta_56F920,
		SyncLevel: func(unit *server.Object) {
			_ = playerSyncLevelCall4EF140(unit)
		},
		AwardBeastScrolls: Nox_xxx_spellAwardAll1_4EFD80,
		AwardSpells:       Nox_xxx_spellAwardAll2_4EFC80,
		ReadValues: func(unit *server.Object, rewardArg int32) {
			_ = playerReadValuesCall4EEDC0(unit, rewardArg)
		},
		AwardWarriorAbilities: Nox_xxx_spellAwardAll3_4EFE10,
		GameFlag: func(flag uint32) int32 {
			if noxflags.HasGame(noxflags.GameFlag(flag)) {
				return 1
			}
			return 0
		},
		BalanceFloat: s.Balance.Float32,
		MakeDefaultItems: func(unit *server.Object, restoreStats, keepItems int32) uint8 {
			return playerMakeDefItemsCall4EF7D0(unit, restoreStats, keepItems)
		},
	}
}

func playerUnitInitCall4EFE80(unit *server.Object) uint8 {
	return GetServer().S().PlayerUnitInit4EFE80(
		unit,
		playerUnitInitRuntime4EFE80(),
	)
}
