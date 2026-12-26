package legacy

import (
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func SummonStart500DA0(record *server.DurSpell) int32 {
	return summonStartCall500DA0(record)
}

func SummonFinish5010D0(record *server.DurSpell) int32 {
	return summonFinishCall5010D0(record)
}

func SummonCancel5011C0(record *server.DurSpell) {
	summonCancelCall5011C0(record)
}

func charmRuntime5011F0(world *server.Server) server.CharmRuntime5011F0 {
	return server.CharmRuntime5011F0{
		GameFlag: func(mask uint32) bool {
			return noxflags.HasGame(noxflags.GameFlag(mask))
		},
		GuideSize: fieldGuideUnitSize,
		Charmable: func(typeIndex uint16) int32 {
			return creatureGuideIDFromType(uint32(typeIndex))
		},
		FloatToInt:        server.X87TruncateSignedDWORD419A70,
		Distance:          objectDistance_4E6C00,
		CheckLimit:        Nox_xxx_checkSummonedCreaturesLimit_500D70,
		BuffApplyRuntime:  buffApplyRuntime4FF380(world),
		BuffOffRuntime:    spellBuffOffRuntime4FF5B0(),
		Attribution:       recordPlayerAttributionRuntime4E7540,
		UnitOrderRuntime:  unitOrderRuntime533900(),
		ChangeTeam:        Nox_xxx_netChangeTeamMb_419570,
		SetHP:             Nox_xxx_unitSetHP_4E4560,
		QuestSpawnCleanup: charmQuestSpawnCleanupRuntime5013E0,
	}
}

var (
	charmStartCall5011F0 = func(record *server.DurSpell) int32 {
		world := GetServer().S()
		return world.CharmStart5011F0(record, charmRuntime5011F0(world))
	}
	charmFinishCall5013E0 = func(record *server.DurSpell) int32 {
		world := GetServer().S()
		return world.CharmFinish5013E0(record, charmRuntime5011F0(world))
	}
	charmCancelCall501690 = func(record *server.DurSpell) int32 {
		world := GetServer().S()
		return world.CharmCancel501690(record, charmRuntime5011F0(world))
	}
)

func CharmStartNative5011F0(record *server.DurSpell) int32 {
	return charmStartCall5011F0(record)
}

func CharmFinishNative5013E0(record *server.DurSpell) int32 {
	return charmFinishCall5013E0(record)
}

func CharmCancelNative501690(record *server.DurSpell) int32 {
	return charmCancelCall501690(record)
}

const summonEffectIDOffset500DA0 = uintptr(1570276)

func summonRuntime500DA0() server.SummonRuntime500DA0 {
	return server.SummonRuntime500DA0{
		GameFlags: func(mask uint32) int32 {
			if noxflags.HasGame(noxflags.GameFlag(mask)) {
				return 1
			}
			return 0
		},
		GuideSize:            fieldGuideUnitSize,
		CheckLimit:           Nox_xxx_checkSummonedCreaturesLimit_500D70,
		MapTileAllowTeleport: mapTileAllowTeleport411A90,
		SummonAt: func(typeID int, position types.Pointf, owner *server.Object, direction server.Dir16) *server.Object {
			return Nox_xxx_unitDoSummonAt_5016C0(int32(typeID), &position, owner, uint8(direction))
		},
		LoadEffectID: func() uint16 {
			return memmap.Uint16(0x5D4594, summonEffectIDOffset500DA0)
		},
		StoreEffectID: func(value uint16) {
			*memmap.PtrUint16(0x5D4594, summonEffectIDOffset500DA0) = value
		},
		FloatToInt: func(value float32) int32 {
			return server.X87TruncateSignedDWORD419A70(value)
		},
	}
}

var (
	summonStartCall500DA0 = func(record *server.DurSpell) int32 {
		return GetServer().S().SummonStart500DA0(record, summonRuntime500DA0())
	}
	summonFinishCall5010D0 = func(record *server.DurSpell) int32 {
		return GetServer().S().SummonFinish5010D0(record, summonRuntime500DA0())
	}
	summonCancelCall5011C0 = func(record *server.DurSpell) {
		GetServer().S().SummonCancel5011C0(record)
	}
)
