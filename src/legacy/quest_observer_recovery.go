package legacy

import "github.com/opennox/opennox/v1/server"

func questObserverReadyPlayer4D7150(update *server.PlayerUpdateData) *server.Player {
	if update == nil {
		return nil
	}
	player := update.Player
	if player == nil {
		return nil
	}
	status := player.StatusFlags
	if status&server.PlayerStatusObserver == 0 || player.QuestParticipation != 1 ||
		update.QuestExit != nil || update.QuestWarpGate != nil || status&server.PlayerStatusMapReady == 0 {
		return nil
	}
	return player
}

// RecoverQuestObservers_4D7150 resumes eligible players after the recovery frame.
// GAME.EXE PE32 file offset 0xD7150.
func RecoverQuestObservers_4D7150() {
	recoveryAfter := uint32(legacyWords.questObserverRecoveryAfterFrame_750444)
	if recoveryAfter == 0 || gameFrame() <= recoveryAfter {
		return
	}
	world := GetServer().S()
	for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
		update := (*server.PlayerUpdateData)(unit.UpdateData)
		if player := questObserverReadyPlayer4D7150(update); player != nil {
			AssignPlayerTeam_4DF3C0(player)
			// 004D71B9 reads the player from the same update record after team assignment.
			LeaveObserverMode_4E6AA0(update.Player)
			Nox_xxx_playerCameraUnlock_4E6040(unit)
		}
	}
}
