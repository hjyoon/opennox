package server

type questExitCountdownNativeDeps4E8E60 struct {
	balanceFloat              func(string) float64
	matchTimerEnabled         func() int32
	matchTimerRemainingMillis func() int32
	firstUnit                 func() *Object
	nextUnit                  func(*Object) *Object
	setMatchTimerEnabled      func(int32) int32
	countdownOverrideActive   func() int32
	startCountdownOverride    func(int32, string)
	sendGauntlet              func(int32) int32
}

// QuestExitCountdownRuntime4E8E60 supplies the timer operations whose storage
// remains in the legacy runtime.
type QuestExitCountdownRuntime4E8E60 struct {
	MatchTimerEnabled         func() int32
	MatchTimerRemainingMillis func() int32
	SetMatchTimerEnabled      func(int32) int32
	CountdownOverrideActive   func() int32
	StartCountdownOverride    func(int32, string)
}

func questExitCountdownNative4E8E60(deps questExitCountdownNativeDeps4E8E60) int32 {
	return questExitCountdown4E8E60(questExitCountdownHooks4E8E60[*Object, *PlayerUpdateData, *Player]{
		balanceFloat:              deps.balanceFloat,
		floatToInt:                X87TruncateSignedDWORD419A70,
		matchTimerEnabled:         deps.matchTimerEnabled,
		matchTimerRemainingMillis: deps.matchTimerRemainingMillis,
		firstUnit:                 deps.firstUnit,
		nextUnit:                  deps.nextUnit,
		loadUpdateData: func(obj *Object) *PlayerUpdateData {
			return (*PlayerUpdateData)(obj.UpdateData)
		},
		loadPlayer: func(update *PlayerUpdateData) *Player {
			return update.Player
		},
		loadQuestState: func(player *Player) uint32 {
			return player.QuestParticipation
		},
		loadQuestExit: func(update *PlayerUpdateData) *Object {
			return update.QuestExit
		},
		setMatchTimerEnabled:    deps.setMatchTimerEnabled,
		countdownOverrideActive: deps.countdownOverrideActive,
		startCountdownOverride:  deps.startCountdownOverride,
		sendGauntlet:            deps.sendGauntlet,
	})
}

func (s *Server) questExitSendGauntlet4E8E60(recipient int32) int32 {
	packet := [2]byte{0xf0, 0x14}
	return int32(s.QueueUnsequencedImportantPacket_4E5420(int(recipient), packet[:], nil, 1))
}

// QuestExitCountdown4E8E60 binds the restored countdown contract to native
// Object and Player pointers while retaining the legacy timer boundary.
func (s *Server) QuestExitCountdown4E8E60(runtime QuestExitCountdownRuntime4E8E60) int32 {
	return questExitCountdownNative4E8E60(questExitCountdownNativeDeps4E8E60{
		balanceFloat:              s.Balance.Float,
		matchTimerEnabled:         runtime.MatchTimerEnabled,
		matchTimerRemainingMillis: runtime.MatchTimerRemainingMillis,
		firstUnit:                 s.Players.FirstUnit,
		nextUnit:                  s.questNextPlayerUnit4DA7F0,
		setMatchTimerEnabled:      runtime.SetMatchTimerEnabled,
		countdownOverrideActive:   runtime.CountdownOverrideActive,
		startCountdownOverride:    runtime.StartCountdownOverride,
		sendGauntlet:              s.questExitSendGauntlet4E8E60,
	})
}
