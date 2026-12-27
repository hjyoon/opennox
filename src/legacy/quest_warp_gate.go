package legacy

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func questWarpGateRuntime4D71F0(s *server.Server) server.QuestWarpGateRuntime4D71F0 {
	return server.QuestWarpGateRuntime4D71F0{
		ExitCountdownStart: func() uint32 {
			return uint32(legacyWords.questExitCountdownStart_75043C)
		},
		StoreExitCountdownStart: func(value uint32) {
			SetQuestExitCountdownStart_4D71E0(int(value))
		},
		WarpEnabled: func() uint32 {
			return uint32(questWarpEnabled_4D75E0())
		},
		StoreWarpEnabled: func(value uint32) {
			*legacyQuestStateWord(questWarpEnabledOffset_75042C) = value
		},
		WarpFrame: func() uint32 {
			return *legacyQuestStateWord(questWarpEntryFrameOffset_750420)
		},
		LeaveObserver: LeaveObserverMode_4E6AA0,
		CameraUnlock:  Nox_xxx_playerCameraUnlock_4E6040,
		Move:          Nox_xxx_unitMove_4E7010,
		Audio: func(id sound.ID, obj *server.Object, kind int, code uint32) {
			s.Audio.EventObj(id, obj, kind, code)
		},
		PointFX:      s.SendPointFX_522FF0,
		ObjectSetOff: objectSetOffRuntime4E7600,
		MaybeWarp: func() int32 {
			return questMaybeWarp4E8F60(s)
		},
		PriMessage: func(obj *server.Object, id strman.ID, value byte) {
			s.NetPriMsgToPlayer(obj, id, value)
		},
	}
}

func questMaybeWarp4E8F60(world *server.Server) int32 {
	return world.QuestMaybeWarp4E8F60(server.QuestMaybeWarpRuntime4E8F60{
		CurrentQuestStage: func() uint32 {
			return uint32(questStageNative4E3CC0())
		},
		NextStageThreshold: func(stage uint32) uint32 {
			return uint32(Nox_server_questNextStageThreshold_4D74F0(int32(stage)))
		},
	})
}

func ProcessQuestExitTimeout_4D71F0() {
	world := GetServer().S()
	world.QuestExitTimeout4D71F0(questWarpGateRuntime4D71F0(world))
}

func LeaveQuestWarpGate_4D7480(obj *server.Object) {
	LeaveQuestWarpGateInWorld_4D7480(GetServer().S(), obj)
}

// LeaveQuestWarpGateInWorld_4D7480 moves the player and reports the effects
// in the match that owns the gate.
func LeaveQuestWarpGateInWorld_4D7480(world *server.Server, obj *server.Object) {
	world.QuestLeaveWarpGate4D7480(obj, questWarpGateRuntime4D71F0(world))
}

func SetQuestWarpEnabled_4D7520(enabled int) {
	setQuestWarpEnabled_4D7520(int32(enabled))
}

func Nox_server_checkWarpGate_4D7600() {
	world := GetServer().S()
	world.QuestCheckWarpGate4D7600(questWarpGateRuntime4D71F0(world))
}

func setQuestWarpEnabled_4D7520(enabled int32) uint8 {
	world := GetServer().S()
	return world.QuestSetWarpEnabled4D7520(enabled, questWarpGateRuntime4D71F0(world))
}

func SetQuestExitCountdownStart_4D71E0(startFrame int) {
	legacyWords.questExitCountdownStart_75043C = legacyUint32(startFrame)
}

func questWarpEnabled_4D75E0() int32 {
	return int32(*legacyQuestStateWord(questWarpEnabledOffset_75042C))
}

func storeQuestWarpEntryFrame_4D75F0(frame uint32) {
	*legacyQuestStateWord(questWarpEntryFrameOffset_750420) = frame
}
func ResetQuestPlayerStats_4D6000(unit *server.Object) {
	resetQuestPlayerStatsInWorld_4D6000(GetServer().S(), unit)
}

func resetQuestPlayerStatsInWorld_4D6000(world *server.Server, unit *server.Object) {
	world.ResetQuestPlayerStats4D6000(unit, func() uint32 {
		return uint32(Nox_game_getQuestStage_4E3CC0())
	})
}
