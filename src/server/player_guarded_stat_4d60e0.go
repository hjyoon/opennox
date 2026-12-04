package server

// RecordQuestStageCompletion4D60E0 updates an active Quest player's stage
// completion count and report mask. The caller checks whether the unit is destroyed.
func (p *Player) RecordQuestStageCompletion4D60E0() {
	if p.QuestParticipation == 1 {
		p.questStagesCleared++
		p.questStatsChanged |= 1
	}
}
