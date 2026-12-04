package legacy

import "github.com/opennox/opennox/v1/server"

func questObserverReadyPlayer4D7150(unit *server.Object) *server.Player {
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	if update == nil || update.Player == nil {
		return nil
	}
	player := update.Player
	if player.StatusFlags&0x11 != 0x11 || player.QuestParticipation != 1 ||
		update.QuestExit != nil || update.QuestWarpGate != nil {
		return nil
	}
	return player
}

func RecoverQuestObservers_4D7150() {
	if legacyWords.questObserverRecoveryAfterFrame_750444 == 0 || gameFrame() <= uint32(legacyWords.questObserverRecoveryAfterFrame_750444) {
		return
	}
	s := GetServer().S()
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		if player := questObserverReadyPlayer4D7150(unit); player != nil {
			AssignPlayerTeam_4DF3C0(player)
			Nox_xxx_playerLeaveObserver_0_4E6AA0(player)
			Nox_xxx_playerCameraUnlock_4E6040(unit)
		}
	}
}
