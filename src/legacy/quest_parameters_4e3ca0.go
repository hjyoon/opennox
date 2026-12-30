package legacy

import (
	"math"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	questParametersBase = 0x587000
	questDifficulty     = 202024
	questStage          = 202028
	questDamageScale    = 202032
	questHealthScale    = 202036

	questDifficultyCacheBase  = 0x5D4594
	questDifficultyDelta      = 1563912
	questDifficultyDeltaReady = 1563928
)

func questParameterFloat(offset uintptr) float64 {
	bits := memmap.Uint32(questParametersBase, offset)
	// The original x87 load quiets signaling NaNs with the game's masked
	// exceptions. Keep the sign and remaining payload while widening.
	if bits&0x7f800000 == 0x7f800000 {
		fraction := bits & 0x007fffff
		if fraction != 0 {
			fraction |= 0x00400000
		}
		wide := uint64(bits&0x80000000)<<32 | 0x7ff0000000000000 | uint64(fraction)<<29
		return math.Float64frombits(wide)
	}
	return float64(math.Float32frombits(bits))
}

func questDifficulty_4E3CA0() float64  { return questParameterFloat(questDifficulty) }
func questDamageScale_4E40B0() float64 { return questParameterFloat(questDamageScale) }
func questHealthScale_4E40F0() float64 { return questParameterFloat(questHealthScale) }

func questParameterStore(value float64) float32 {
	bits := math.Float64bits(value)
	payload := uint32(bits>>29) & 0x007fffff
	// A legacy balance value has already been read as a binary32.
	if bits&0x7ff0000000000000 == 0x7ff0000000000000 && payload != 0 {
		return math.Float32frombits(uint32(bits>>32)&0x80000000 | 0x7f800000 | payload)
	}
	return float32(value)
}

func storeQuestDifficulty_4E3CB0(value float32) int32 {
	bits := math.Float32bits(value)
	*memmap.PtrUint32(questParametersBase, questDifficulty) = bits
	return int32(bits)
}

func questStageNative4E3CC0() int32 { return memmap.Int32(questParametersBase, questStage) }

func setQuestStageNative4E3CD0(stage int32) {
	*memmap.PtrInt32(questParametersBase, questStage) = stage
}

func questDifficultyNative4E3D50() int32 {
	ready := memmap.PtrUint32(questDifficultyCacheBase, questDifficultyDeltaReady)
	delta := memmap.PtrFloat32(questDifficultyCacheBase, questDifficultyDelta)
	if *ready == 0 {
		*delta = questParameterStore(GetServer().S().Balance.Float("PlayerDifficultyDelta"))
		*ready = 1
	}
	players := int32(GetServer().S().QuestPlayerCount4E3CE0())
	stage := uint32(questStageNative4E3CC0())
	return storeQuestDifficulty_4E3CB0(server.QuestDifficulty4E3D50(stage, players, *delta))
}

func setQuestScale(offset uintptr, value float32, key string) {
	cap := GetServer().S().Balance.Float32(key)
	// FCOMP stores the input bits for less, equal and unordered operands.
	if value > cap {
		value = cap
	}
	*memmap.PtrFloat32(questParametersBase, offset) = value
}

func setQuestDamageScale_4E4080(value float32) {
	setQuestScale(questDamageScale, value, "PlayerDamageCap")
}

func setQuestHealthScale_4E40C0(value float32) {
	setQuestScale(questHealthScale, value, "SystemHealthCap")
}

func Nox_game_getQuestStage_4E3CC0() int {
	return int(questStageNative4E3CC0())
}

func Nox_game_setQuestStage_4E3CD0(stage int) {
	setQuestStageNative4E3CD0(int32(stage))
}

func RecalculateQuestDifficulty_4E3D50() {
	questDifficultyNative4E3D50()
}

func CountQuestPlayers_4E3CE0() int {
	return int(GetServer().S().QuestPlayerCount4E3CE0())
}

// CountQuestPlayersInWorld_4E3CE0 counts participants in the given match.
func CountQuestPlayersInWorld_4E3CE0(world *server.Server) int {
	return int(world.QuestPlayerCountWithGameHost4E3CE0(func() bool {
		return GameFlagsInWorld_40A5B0(world).Has(noxflags.GameHost)
	}))
}
