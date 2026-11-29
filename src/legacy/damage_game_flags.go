package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_gameSetWallsDamage_4E25A0 func(int)
	GetDoDamageWalls                  func() bool
	Nox_xxx_playerSetState_4FA020     func(*server.Object, server.PlayerState) bool
)

func rawDefaultDamageGameFlagsNative4E0B30(flags uint32) uint32 {
	return uint32(bool2int(noxflags.HasGame(noxflags.GameFlag(flags))))
}

func rawDefaultDamageGameplayFlagsNative4E0B30(flags int32) uint32 {
	return uint32(bool2int(noxflags.HasGamePlay(noxflags.GameplayFlag(int(flags)))))
}
