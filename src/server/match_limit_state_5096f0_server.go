package server

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
)

// MatchTimerExpiryRuntime5096F0 supplies state still owned by the outer game
// and the retained timer subsystem. Winner callbacks stay native-width.
type MatchTimerExpiryRuntime5096F0 struct {
	GameFlags               func() noxflags.GameFlag
	SetGameFlags            func(noxflags.GameFlag)
	TimerExpired            func() int32
	SwitchToNextMap         func()
	PrintAutoExit           func()
	CountdownOverrideActive func() int32
	ResolveTeamWinner       func() int32
	ResolveHighScoreWinner  func() int32
	ResolveLowScoreWinner   func() int32
	DisableMatchTimer       func() int32
}

type matchTimerExpiryNativeDeps5096F0 struct {
	firstPlayerUnit           func() *Object
	nextPlayerUnit            func(*Object) *Object
	sendSuddenDeathWhiteFlash func(uint8, [5]byte)
	audioEvent                func(uint32, *Object, int32, uint32)
}

func (s *Server) handleMatchTimerExpiryNative_5096F0(
	runtime MatchTimerExpiryRuntime5096F0,
	deps matchTimerExpiryNativeDeps5096F0,
) int32 {
	gameFlags := runtime.GameFlags
	if gameFlags == nil {
		gameFlags = noxflags.GetGame
	}
	setGameFlags := runtime.SetGameFlags
	if setGameFlags == nil {
		setGameFlags = noxflags.SetGame
	}
	return handleMatchTimerExpiry_5096F0(matchTimerExpiryHooks5096F0[*Object, *PlayerUpdateData, *Player]{
		timerExpired: runtime.TimerExpired,
		hasGameFlags: func(flags uint32) bool {
			return gameFlags().Has(noxflags.GameFlag(flags))
		},
		switchToNextMap: runtime.SwitchToNextMap,
		printAutoExit:   runtime.PrintAutoExit,
		firstPlayerUnit: deps.firstPlayerUnit,
		nextPlayerUnit:  deps.nextPlayerUnit,
		loadUpdate: func(unit *Object) *PlayerUpdateData {
			return (*PlayerUpdateData)(unit.UpdateData)
		},
		loadQuestExitObject: func(update *PlayerUpdateData) *Object {
			return update.QuestExit
		},
		loadPlayer: func(update *PlayerUpdateData) *Player {
			return update.Player
		},
		loadQuestParticipation: func(player *Player) uint32 {
			return player.QuestParticipation
		},
		recordQuestProgress: func(unit *Object) {
			QuestRecordStageCompletion4D60E0(unit)
		},
		countdownOverrideActive: runtime.CountdownOverrideActive,
		resolveTeamWinner:       runtime.ResolveTeamWinner,
		resolveHighScoreWinner:  runtime.ResolveHighScoreWinner,
		resolveLowScoreWinner:   runtime.ResolveLowScoreWinner,
		setGameFlags: func(flags uint32) {
			setGameFlags(noxflags.GameFlag(flags))
		},
		loadViewCenterX: func(player *Player) float32 {
			return player.ViewCenterPos.X
		},
		loadViewCenterY: func(player *Player) float32 {
			return player.ViewCenterPos.Y
		},
		loadPlayerIndex: func(player *Player) uint8 {
			return player.PlayerInd
		},
		sendSuddenDeathWhiteFlash: deps.sendSuddenDeathWhiteFlash,
		loadNetCode: func(unit *Object) uint32 {
			return unit.NetCode
		},
		audioEvent:        deps.audioEvent,
		disableMatchTimer: runtime.DisableMatchTimer,
	})
}

// HandleMatchTimerExpiry_5096F0 binds GAME.EXE 005096F0 to native Object,
// PlayerUpdateData, and Player pointers.
func (s *Server) HandleMatchTimerExpiry_5096F0(runtime MatchTimerExpiryRuntime5096F0) int32 {
	return s.handleMatchTimerExpiryNative_5096F0(runtime, matchTimerExpiryNativeDeps5096F0{
		firstPlayerUnit: s.Players.FirstUnit,
		nextPlayerUnit:  s.questNextPlayerUnit4DA7F0,
		sendSuddenDeathWhiteFlash: func(index uint8, packet [5]byte) {
			s.NetList.AddToMsgListCli(ntype.PlayerInd(index), netlist.Kind1, packet[:])
		},
		audioEvent: func(id uint32, unit *Object, kind int32, code uint32) {
			s.Audio.EventObj(sound.ID(id), unit, int(kind), code)
		},
	})
}
