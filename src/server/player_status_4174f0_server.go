package server

import noxflags "github.com/opennox/opennox/v1/common/flags"

// PlayerUnsetStatusRuntime417530 supplies the legacy session-timer services
// reached only when status bit one is removed. Poison uses status 0x400 and
// therefore does not enter this boundary.
type PlayerUnsetStatusRuntime417530 struct {
	GameFlags                func() noxflags.GameFlag
	AnyPlayers               func() int32
	MatchTimerEnabled        func() int32
	GameModeTimeLimitMinutes func(int16) uint8
	ResetMatchTimerDeadline  func()
	SetMatchTimerEnabled     func(int32) int32
}

type playerStatusNativeDeps4174F0 struct {
	gameFlag                 func(uint32) int32
	reportStatus             func(*Player) int32
	anyPlayers               func() int32
	matchTimerEnabled        func() int32
	gameFlagsValue           func() uint32
	gameModeTimeLimitMinutes func(int16) uint8
	resetMatchTimerDeadline  func()
	setMatchTimerEnabled     func(int32) int32
}

func playerNeedStatusNative4174F0(player *Player, mask uint32, deps playerStatusNativeDeps4174F0) int32 {
	return playerNeedStatus4174F0(playerNeedStatusHooks4174F0[*Player]{
		loadPlayerArg: func() *Player {
			return player
		},
		loadMaskArg: func() uint32 {
			return mask
		},
		loadFlags: func(player *Player) uint32 {
			return player.StatusFlags
		},
		storeFlags: func(player *Player, flags uint32) {
			player.StatusFlags = flags
		},
		gameFlag:     deps.gameFlag,
		reportStatus: deps.reportStatus,
	})
}

func playerUnsetStatusNative417530(player *Player, mask uint32, deps playerStatusNativeDeps4174F0) int32 {
	return playerUnsetStatus417530(playerUnsetStatusHooks417530[*Player]{
		loadMaskArg: func() uint32 {
			return mask
		},
		loadPlayerArg: func() *Player {
			return player
		},
		loadFlags: func(player *Player) uint32 {
			return player.StatusFlags
		},
		storeFlags: func(player *Player, flags uint32) {
			player.StatusFlags = flags
		},
		gameFlag:                 deps.gameFlag,
		anyPlayers:               deps.anyPlayers,
		matchTimerEnabled:        deps.matchTimerEnabled,
		gameFlagsValue:           deps.gameFlagsValue,
		gameModeTimeLimitMinutes: deps.gameModeTimeLimitMinutes,
		resetMatchTimerDeadline:  deps.resetMatchTimerDeadline,
		setMatchTimerEnabled:     deps.setMatchTimerEnabled,
		reportStatus:             deps.reportStatus,
	})
}

func playerStatusReportNative417630(
	player *Player,
	send func(byte, []byte, int32) int32,
) int32 {
	return playerStatusReport417630(playerStatusReportHooks417630[*Player]{
		loadPlayerArg: func() *Player {
			return player
		},
		loadNetCode: func(player *Player) uint16 {
			return uint16(player.NetCodeVal)
		},
		loadFlags: func(player *Player) uint32 {
			return player.StatusFlags
		},
		send: send,
	})
}

func (s *Server) playerStatusNativeDeps4174F0(runtime PlayerUnsetStatusRuntime417530) playerStatusNativeDeps4174F0 {
	gameFlags := runtime.GameFlags
	if gameFlags == nil {
		gameFlags = noxflags.GetGame
	}
	return playerStatusNativeDeps4174F0{
		gameFlag: func(flag uint32) int32 {
			if gameFlags().Has(noxflags.GameFlag(flag)) {
				return 1
			}
			return 0
		},
		reportStatus: func(player *Player) int32 {
			return s.NetReportPlayerStatus417630(player)
		},
		anyPlayers:               runtime.AnyPlayers,
		matchTimerEnabled:        runtime.MatchTimerEnabled,
		gameFlagsValue:           func() uint32 { return uint32(gameFlags()) },
		gameModeTimeLimitMinutes: runtime.GameModeTimeLimitMinutes,
		resetMatchTimerDeadline:  runtime.ResetMatchTimerDeadline,
		setMatchTimerEnabled:     runtime.SetMatchTimerEnabled,
	}
}

// NeedPlayerStatus4174F0 binds the original status setter to the native-width
// Player layout and the live server status reporter.
func (s *Server) NeedPlayerStatus4174F0(player *Player, mask uint32) int32 {
	return s.NeedPlayerStatusWithGameFlags4174F0(player, mask, nil)
}

// NeedPlayerStatusWithGameFlags4174F0 reports status according to the owning match's host flag.
func (s *Server) NeedPlayerStatusWithGameFlags4174F0(player *Player, mask uint32, gameFlags func() noxflags.GameFlag) int32 {
	return playerNeedStatusNative4174F0(player, mask, s.playerStatusNativeDeps4174F0(PlayerUnsetStatusRuntime417530{GameFlags: gameFlags}))
}

// UnsetPlayerStatus417530 binds the original status remover to native Player
// fields while keeping its bit-one session services explicit.
func (s *Server) UnsetPlayerStatus417530(
	player *Player,
	mask uint32,
	runtime PlayerUnsetStatusRuntime417530,
) int32 {
	return playerUnsetStatusNative417530(player, mask, s.playerStatusNativeDeps4174F0(runtime))
}

// NetReportPlayerStatus417630 sends the original reliable seven-byte status
// packet to the broadcast recipient and preserves the send result.
func (s *Server) NetReportPlayerStatus417630(player *Player) int32 {
	return playerStatusReportNative417630(player, func(recipient byte, packet []byte, remove int32) int32 {
		return int32(s.QueueSequencedImportantPacket_4E5390(int(recipient), packet, nil, int(remove)))
	})
}
