package legacy

import (
	"log/slog"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func unitDamageClearRuntime4EE5E0() server.UnitDamageClearRuntime4EE5E0 {
	return unitDamageClearRuntimeForHost4EE5E0(GetServer())
}

func unitDamageClearRuntimeForHost4EE5E0(srv Server) server.UnitDamageClearRuntime4EE5E0 {
	return server.UnitDamageClearRuntime4EE5E0{
		BreakHarpoon:  Nox_xxx_harpoonBreakForPlr_537520,
		SetHP:         Nox_xxx_unitSetHP_4E4560,
		BuffOff:       Nox_xxx_spellBuffOff_4FF5B0,
		SoloReward:    soloMonsterKillRewardCall4EE500,
		MonsterDie:    unitDamageClearMonsterDie4EE5E0,
		DelayedDelete: srv.DelayedDelete,
	}
}

// ApplySuddenDeathDamageInWorld_4F9EBA applies the original one-point hit
// and keeps player buff and delayed-deletion effects with the match.
func ApplySuddenDeathDamageInWorld_4F9EBA(world *server.Server, unit *server.Object) {
	host := serverHostInWorld(world)
	if host == nil || usesSharedMapState(world) {
		unitDamageClearCall4EE5E0(unit, 1)
		return
	}
	runtime := unitDamageClearRuntimeForHost4EE5E0(host)
	runtime.BuffOff = func(target *server.Object, enchant server.EnchantID) {
		world.SpellBuffOff4FF5B0(target, int32(enchant), spellBuffOffRuntime4FF5B0())
	}
	runtime.SoloReward = func(target *server.Object) {
		reward := soloMonsterKillRewardRuntime4EE500()
		reward.GameFlags = func() noxflags.GameFlag { return GameFlagsInWorld_40A5B0(world) }
		world.SoloMonsterKillReward4EE500(target, reward)
	}
	world.UnitDamageClear4EE5E0(unit, 1, runtime)
}

func unitDamageClearCall4EE5E0(unit *server.Object, damage int32) {
	GetServer().S().UnitDamageClear4EE5E0(unit, damage, unitDamageClearRuntime4EE5E0())
}

func unitDamageClearMonsterDie4EE5E0(unit *server.Object) {
	s := GetServer().S()
	var unsupportedReason string
	runtime := server.MonsterDieRuntime50A3D0{
		GameFlag: func(flag uint32) bool {
			return noxflags.HasGame(noxflags.GameFlag(flag))
		},
		IsZombie:     s.IsZombie,
		QuestPrepare: s.MonsterSpawnCleanupUnlessZombie50E1E0,
		ObserveClear: Nox_xxx_playerObserveClear_4DDEF0,
		RemoveShadow: RemoveObjectShadow_4DA9F0,
		RandomInt: func(minimum, maximum int) int {
			if s.Rand.Logic == nil {
				return minimum
			}
			return s.Rand.Logic.IntClamp(minimum, maximum)
		},
		SetDecayTime: func(obj *server.Object, frames uint32) {
			s.DecaySetTime511660(obj, frames)
		},
		NetFxShield: func(index int, obj *server.Object) {
			s.ReportLostCreature_4D9200(index, obj)
		},
		UnmarkMinimap: func(index int, obj *server.Object, flags uint32) {
			s.Players.UnmarkMinimapObject_417300(ntype.PlayerInd(index), obj, flags)
		},
		DropAllItems: func(obj *server.Object) {
			dropAllItemsCall4EDA40(obj)
		},
		AwardSoloKill: func(killer *server.Object) {
			ResetUnitAbility_4FC0B0(killer, 1)
		},
		CreditQuestKill: func(killer *server.Object) {
			killer.RecordMonsterKilled4D6170()
		},
		Unsupported: func(reason string, _ *server.Object) {
			unsupportedReason = reason
		},
	}
	if s.MonsterDieNative50A3D0(unit, runtime) {
		return
	}

	if s.Log != nil {
		s.Log.Error("MonsterDie native dispatcher rejected its input",
			slog.String("reason", unsupportedReason),
			slog.Uint64("unit_ptr", uint64(uintptr(unit.CObj()))),
		)
	}
	GetServer().DelayedDelete(unit)
}

var monsterDieExportImpl50A3D0 = func(unit *server.Object) int32 {
	unitDamageClearMonsterDie4EE5E0(unit)
	return 1
}

var Nox_xxx_harpoonBreakForPlr_537520 func(u *server.Object)

var Nox_xxx_playerObserveClear_4DDEF0 func(cplayer *server.Object)

var ResetUnitAbility_4FC0B0 func(unit *server.Object, ability int32)
