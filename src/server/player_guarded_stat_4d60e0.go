package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
)

// QuestRecordStageCompletion4D60E0 returns the unit on the destroyed path
// and the live player record on the other paths, as in GAME.EXE 004D60E0.
func QuestRecordStageCompletion4D60E0(unit *Object) unsafe.Pointer {
	if unit.ObjFlags.Has(object.FlagDestroyed) {
		return unsafe.Pointer(unit)
	}
	update := (*PlayerUpdateData)(unit.UpdateData)
	return unsafe.Pointer(recordQuestStageCompletion(&update.Player))
}

// RecordQuestStageCompletion4D60E0 updates an active Quest player's stage
// completion count and report mask. The caller checks whether the unit is destroyed.
func (p *Player) RecordQuestStageCompletion4D60E0() {
	recordQuestStageCompletion(&p)
}

func recordQuestStageCompletion(playerSlot **Player) *Player {
	player := *playerSlot
	if player.QuestParticipation == 1 {
		player.questStagesCleared++
		player = reloadQuestStatPlayer(playerSlot) // GAME.EXE 004D6116.
		player.questStatsChanged |= 1
	}
	return player
}

// QuestRecordMonsterKill4D6170 preserves the raw caller's pointer result.
func QuestRecordMonsterKill4D6170(unit *Object) unsafe.Pointer {
	if unit == nil || unit.ObjFlags.Has(object.FlagDestroyed) {
		return unsafe.Pointer(unit)
	}
	update := (*PlayerUpdateData)(unit.UpdateData)
	return unsafe.Pointer(recordQuestMonsterKill(&update.Player))
}

// RecordMonsterKilled4D6170 records a kill for a checked gameplay player unit.
func (unit *Object) RecordMonsterKilled4D6170() {
	if unit == nil || unit.ObjFlags.Has(object.FlagDestroyed) {
		return
	}
	recordQuestMonsterKill(&unit.UpdateDataPlayer().Player)
}

// RecordMonsterKilled updates this player's Quest monster kill counter.
func (p *Player) RecordMonsterKilled() {
	recordQuestMonsterKill(&p)
}

func recordQuestMonsterKill(playerSlot **Player) *Player {
	player := *playerSlot
	if player == nil {
		return nil
	}
	player.questMonsterKills++
	player = reloadQuestStatPlayer(playerSlot) // GAME.EXE 004D619C.
	player.questStatsChanged |= 4
	return player
}

// QuestRecordSecretFound4D61F0 reads the player after the polygon's leave
// callback and returns the original mixed unit/player pointer.
func QuestRecordSecretFound4D61F0(unit *Object) unsafe.Pointer {
	if unit == nil || unit.ObjFlags.Has(object.FlagDestroyed) {
		return unsafe.Pointer(unit)
	}
	update := (*PlayerUpdateData)(unit.UpdateData)
	return unsafe.Pointer(recordQuestSecretFound(&update.Player))
}

// RecordSecretFound updates this player's Quest secret counters.
func (p *Player) RecordSecretFound() {
	recordQuestSecretFound(&p)
}

func recordQuestSecretFound(playerSlot **Player) *Player {
	player := *playerSlot
	if player == nil {
		return nil
	}
	player.questSecretsFound++
	player = reloadQuestStatPlayer(playerSlot) // GAME.EXE 004D621C.
	player.questStageSecrets++
	player = reloadQuestStatPlayer(playerSlot) // GAME.EXE 004D622F.
	player.questStatsChanged |= 0x10
	return player
}

// Keep the live load separate from the preceding counter store. A legacy
// player record can share its storage with the cached update's pointer slot.
//
//go:noinline
func reloadQuestStatPlayer(playerSlot **Player) *Player {
	return *playerSlot
}
