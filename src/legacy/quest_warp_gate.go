package legacy

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

const (
	questWarpFrameOffset4D7600 = uintptr(1556108)
)

func questWarpGateRuntime4D71F0() server.QuestWarpGateRuntime4D71F0 {
	s := GetServer().S()
	return server.QuestWarpGateRuntime4D71F0{
		ExitCountdownStart: func() uint32 {
			return uint32(legacyWords.questExitCountdownStart_75043C)
		},
		StoreExitCountdownStart: func(value uint32) {
			SetQuestExitCountdownStart_4D71E0(int(value))
		},
		WarpEnabled: func() uint32 {
			return uint32(questWarpEnabled4D75E0())
		},
		StoreWarpEnabled: func(value uint32) {
			*memmap.PtrUint32(questStateBase4D71F0, questWarpOnOffset4D7520) = value
		},
		WarpFrame: func() uint32 {
			return memmap.Uint32(questStateBase4D71F0, questWarpFrameOffset4D7600)
		},
		LeaveObserver: Nox_xxx_playerLeaveObserver_0_4E6AA0,
		CameraUnlock:  Nox_xxx_playerCameraUnlock_4E6040,
		Move:          Nox_xxx_unitMove_4E7010,
		Audio: func(id sound.ID, obj *server.Object, kind int, code uint32) {
			s.Audio.EventObj(id, obj, kind, code)
		},
		PointFX:      s.SendPointFX_522FF0,
		ObjectSetOff: objectSetOffRuntime4E7600,
		MaybeWarp: func() int32 {
			return s.QuestMaybeWarp4E8F60(server.QuestMaybeWarpRuntime4E8F60{
				CurrentQuestStage: func() uint32 {
					return uint32(questStageNative4E3CC0())
				},
				NextStageThreshold: func(stage uint32) uint32 {
					return uint32(Nox_server_questNextStageThreshold_4D74F0(int32(stage)))
				},
			})
		},
		PriMessage: func(obj *server.Object, id strman.ID, value byte) {
			s.NetPriMsgToPlayer(obj, id, value)
		},
	}
}

func ProcessQuestExitTimeout_4D71F0() {
	GetServer().S().QuestExitTimeout4D71F0(questWarpGateRuntime4D71F0())
}

func LeaveQuestWarpGate_4D7480(obj *server.Object) {
	GetServer().S().QuestLeaveWarpGate4D7480(obj, questWarpGateRuntime4D71F0())
}

func SetQuestWarpEnabled_4D7520(enabled int) {
	questSetWarpEnabled4D7520(int32(enabled))
}

func Nox_server_checkWarpGate_4D7600() {
	GetServer().S().QuestCheckWarpGate4D7600(questWarpGateRuntime4D71F0())
}

func questSetWarpEnabled4D7520(enabled int32) uint8 {
	return GetServer().S().QuestSetWarpEnabled4D7520(enabled, questWarpGateRuntime4D71F0())
}

func SetQuestExitCountdownStart_4D71E0(startFrame int) {
	legacyWords.questExitCountdownStart_75043C = legacyUint32(startFrame)
}

const questStateBase4D71F0 = uintptr(0x5D4594)
const questWarpOnOffset4D7520 = uintptr(1556120)

func questWarpEnabled4D75E0() int32 {
	return memmap.Int32(questStateBase4D71F0, questWarpOnOffset4D7520)
}
func ResetQuestPlayerStats_4D6000(unit *server.Object) {
	GetServer().S().ResetQuestPlayerStats4D6000(unit, func() uint32 {
		return uint32(Nox_game_getQuestStage_4E3CC0())
	})
}
