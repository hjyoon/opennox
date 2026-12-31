package legacy

import "github.com/opennox/opennox/v1/server"

// SetQuestObserverRecoveryFrameInWorld_4D7140 schedules recovery for the loaded match.
func SetQuestObserverRecoveryFrameInWorld_4D7140(world *server.Server, frame uint32) {
	if usesSharedMapState(world) {
		SetQuestObserverRecoveryFrame_4D7140(frame)
		return
	}
	world.QuestObserverRecoveryAfterFrame_750444 = frame
}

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
	recoveryAfter := QuestObserverRecoveryAfterFrame()
	if recoveryAfter == 0 || gameFrame() <= recoveryAfter {
		return
	}
	recoverQuestObserversInWorld4D7150(GetServer().S())
}

// RecoverQuestObserversInWorld_4D7150 uses the frame clock and player roster
// of the match that is ticking.
func RecoverQuestObserversInWorld_4D7150(world *server.Server) {
	if usesSharedMapState(world) {
		RecoverQuestObservers_4D7150()
		return
	}
	recoveryAfter := world.QuestObserverRecoveryAfterFrame_750444
	if recoveryAfter == 0 || world.Frame() <= recoveryAfter {
		return
	}
	recoverQuestObserversInWorld4D7150(world)
}

func recoverQuestObserversInWorld4D7150(world *server.Server) {
	// Q222: use the guarded 004DA7F0 walk. Without the current update
	// or player there is no roster slot from which to find a successor.
	for unit := world.Players.FirstUnit(); unit != nil; unit = world.Players.NextUnit(unit) {
		update := unit.PlayerSlotUpdateData()
		if player := questObserverReadyPlayer4D7150(update); player != nil {
			AssignPlayerTeamInWorld_4DF3C0(world, player)
			// 004D71B9 reads the player from the same update record after team assignment.
			LeaveObserverMode_4E6AA0(update.Player)
			Nox_xxx_playerCameraUnlock_4E6040(unit)
		}
	}
}
