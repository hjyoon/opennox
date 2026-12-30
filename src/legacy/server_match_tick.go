package legacy

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const mapHazardTypeIndicesOffset_81B1B0 = 2386972 // GAME.EXE 0051877D stores the first of four type indices.

func CheckMatchTimeLimit_5096F0() { handleMatchTimerExpiryCall_5096F0() }

// MatchTimerExpiredInWorld_40A1A0 reads the deadline after sampling the clock.
// GAME.EXE 0040A1A0 requires an enabled timer and a strict unsigned comparison.
func MatchTimerExpiredInWorld_40A1A0(outer Server, ticks func() uint64) int {
	world := outer.S()
	flags := GameFlagsInWorld_40A5B0(world)
	return bool2int((GameModeTimeLimitMinutesInWorld_40A180(world, flags) != 0 || outer.MatchCountdownOverrideActive_40A300()) &&
		world.MatchTimer.Enabled_588234 != 0 && ticks() > world.MatchTimer.DeadlineMillis())
}

// CheckMatchTimeLimitInWorld_5096F0 resolves competitive timers in their world.
// The active application owns Quest's exit map and progression services.
func CheckMatchTimeLimitInWorld_5096F0(outer Server) {
	world := outer.S()
	if usesSharedMapState(world) {
		CheckMatchTimeLimit_5096F0()
		return
	}
	gameFlags := func() noxflags.GameFlag { return GameFlagsInWorld_40A5B0(world) }
	if gameFlags().Has(noxflags.GameModeQuest) {
		return
	}
	winnerRuntime := deathmatchWinnerRuntime509x(world)
	setGameFlags := winnerRuntime.SetGameFlags
	world.HandleMatchTimerExpiry_5096F0(server.MatchTimerExpiryRuntime5096F0{
		GameFlags:    gameFlags,
		SetGameFlags: setGameFlags,
		TimerExpired: func() int32 {
			expired := MatchTimerExpiredInWorld_40A1A0(outer, PlatformTicks)
			return int32(bool2int(expired != 0 && !gameFlags().Has(noxflags.GameModeQuest)))
		},
		CountdownOverrideActive: func() int32 {
			return int32(bool2int(outer.MatchCountdownOverrideActive_40A300()))
		},
		ResolveTeamWinner: func() int32 {
			return world.TeamHighScoreWinnerWithGameFlags5099B0(gameFlags, setGameFlags)
		},
		ResolveHighScoreWinner: func() int32 { return world.DeathmatchHighScoreWinner5098A0(winnerRuntime) },
		ResolveLowScoreWinner:  func() int32 { return world.DeathmatchLowScoreWinner5095E0(winnerRuntime) },
		DisableMatchTimer: func() int32 {
			return setMatchTimerEnabledInWorld_40A1F0(world, false, 0)
		},
	})
}

func Nox_xxx_countNonEliminatedPlayersInTeam_40A830(team *server.Team) int {
	return int(countNonEliminatedNative40A830(team))
}

func Nox_server_checkVictory_509A60() {
	CheckVictoryInWorld_509A60(nil)
}

// CheckVictoryInWorld_509A60 checks the ticking world's score and competitors.
func CheckVictoryInWorld_509A60(world *server.Server) {
	match := world
	if usesSharedMapState(world) {
		match = nil
	}
	if world == nil {
		world = GetServer().S()
	}
	winnerRuntime := deathmatchWinnerRuntime509x(match)
	world.CheckVictory509A60(server.CheckVictoryRuntime509A60{
		GameFlags: func() noxflags.GameFlag {
			return GameFlagsInWorld_40A5B0(match)
		},
		SetGameFlags: func(flags noxflags.GameFlag) {
			SetGameFlagsInWorld_40A4D0(match, flags)
		},
		ScoreLimit: func(flags uint16) uint16 {
			return uint16(GameModeScoreLimitInWorld_40A020(world, flags))
		},
		GameplayHasRivals: func() bool {
			return HasMatchOpponentsInWorld_40A8A0(match) != 0
		},
		SendTeamWinner:   winnerRuntime.SendTeamWinner,
		SendPlayerWinner: winnerRuntime.SendPlayerWinner,
	})
}

var deathmatchHighScoreWinnerCall5098A0 = func() int32 {
	return GetServer().S().DeathmatchHighScoreWinner5098A0(deathmatchWinnerRuntime509x(nil))
}

var teamHighScoreWinnerCall5099B0 = func() int32 {
	return GetServer().S().TeamHighScoreWinner5099B0()
}

var handleMatchTimerExpiryCall_5096F0 = func() int32 {
	outer := GetServer()
	srv := outer.S()
	return srv.HandleMatchTimerExpiry_5096F0(server.MatchTimerExpiryRuntime5096F0{
		TimerExpired: func() int32 {
			return int32(MatchTimerExpired_40A1A0())
		},
		SwitchToNextMap: func() {
			outer.SwitchMap(questTransitionMapName_4E8E50())
		},
		PrintAutoExit: func() {
			srv.NetPrintLineToAll("chklimit.c:AutoExitToNextMap")
		},
		CountdownOverrideActive: func() int32 {
			if outer.MatchCountdownOverrideActive_40A300() {
				return 1
			}
			return 0
		},
		ResolveTeamWinner:      teamHighScoreWinnerCall5099B0,
		ResolveHighScoreWinner: deathmatchHighScoreWinnerCall5098A0,
		ResolveLowScoreWinner:  deathmatchLowScoreWinnerCall5095E0,
		DisableMatchTimer: func() int32 {
			return setMatchTimerEnabledNative_40A1F0(0)
		},
	})
}

func deathmatchWinnerRuntime509x(world *server.Server) server.DeathmatchLowScoreWinnerRuntime5095E0 {
	return server.DeathmatchLowScoreWinnerRuntime5095E0{
		SetGameFlags: func(flags noxflags.GameFlag) {
			SetGameFlagsInWorld_40A4D0(world, flags)
		},
		SendTeamWinner: func(winningTeam *server.Team, roundEndCause uint8) int32 {
			return sendTeamWinnerReport(world, netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER, winningTeam, roundEndCause, 0)
		},
		SendPlayerWinner: func(winner *server.Object, roundEndCause uint8) int32 {
			return int32(sendPlayerWinnerReport_4D8B90(world, winner, roundEndCause))
		},
	}
}

var deathmatchLowScoreWinnerCall5095E0 = func() int32 {
	return GetServer().S().DeathmatchLowScoreWinner5095E0(deathmatchWinnerRuntime509x(nil))
}

func deathmatchLowScoreWinnerInWorld5095E0(world *server.Server) {
	if usesSharedMapState(world) {
		deathmatchLowScoreWinnerCall5095E0()
		return
	}
	world.DeathmatchLowScoreWinner5095E0(deathmatchWinnerRuntime509x(world))
}

// GAME.EXE 004D8B90 (PE32 file offset 0xD8B90) reports the winning player's net code.
func sendPlayerWinnerReport_4D8B90(world *server.Server, winner *server.Object, roundEndCause uint8) uintptr {
	if winner != nil && !winner.Class().Has(object.ClassPlayer) {
		// The original returns the input pointer for non-players.
		return uintptr(unsafe.Pointer(winner))
	}
	winnerNetCode := uint16(server.ObjectNetCode(winner))
	return uintptr(sendMatchWinner(world, netmsg.MSG_REPORT_DEATHMATCH_WINNER, winnerNetCode, roundEndCause))
}

// GAME.EXE 004D8BF0, 004D8C40 and 004D8C80 use the same team report fields.
func sendTeamWinnerReport(world *server.Server, op netmsg.Op, team *server.Team, roundEndCause uint8, noWinnerID uint16) int32 {
	winnerTeamID := noWinnerID
	if team != nil {
		winnerTeamID = uint16(team.ID())
	}
	return sendMatchWinner(world, op, winnerTeamID, roundEndCause)
}

func sendMatchWinner(world *server.Server, op netmsg.Op, winnerID uint16, roundEndCause uint8) int32 {
	if world == nil {
		frame := gameFrame()
		return GetServer().S().SendMatchWinner(op, winnerID, roundEndCause, frame)
	}
	return world.SendMatchWinner(op, winnerID, roundEndCause, world.Frame())
}

const (
	questDifficultyScaleReadyOffset_7522B0   = 1563932 // GAME.EXE 004E3E38 marks these coefficients loaded.
	questDamageScaleInitialOffset_752298     = 1563908 // GAME.EXE 004E3DFF caches PlayerDamageDiffInit.
	questHealthScaleInitialOffset_7522A0     = 1563916 // GAME.EXE 004E3E0F caches SystemHealthDiffInit.
	questDamageScaleCoefficientOffset_7522A4 = 1563920 // GAME.EXE 004E3E1F caches PlayerDamageDiffCoeff.
	questHealthScaleCoefficientOffset_7522A8 = 1563924 // GAME.EXE 004E3E2F caches SystemHealthDiffCoeff.
)

func questHealthScaleRuntime4E3DD0() server.QuestHealthScaleRuntime4E3DD0 {
	return server.QuestHealthScaleRuntime4E3DD0{
		Ready:            memmap.PtrUint32(0x5D4594, questDifficultyScaleReadyOffset_7522B0),
		DamageInit:       memmap.PtrFloat32(0x5D4594, questDamageScaleInitialOffset_752298),
		HealthInit:       memmap.PtrFloat32(0x5D4594, questHealthScaleInitialOffset_7522A0),
		DamageCoeff:      memmap.PtrFloat32(0x5D4594, questDamageScaleCoefficientOffset_7522A4),
		HealthCoeff:      memmap.PtrFloat32(0x5D4594, questHealthScaleCoefficientOffset_7522A8),
		Difficulty:       func() float64 { return questParameterFloat(questDifficulty) },
		StoreDamageScale: setQuestDamageScale_4E4080,
		StoreHealthScale: setQuestHealthScale_4E40C0,
		HealthScale:      func() float64 { return questParameterFloat(questHealthScale) },
		SetHP: func(obj *server.Object, value uint16) int32 {
			// Quest scaling observes only the low WORD of the setter result.
			return int32(uint16(unitSetHPNative4E4560(obj, value)))
		},
	}
}

var questHealthScaleCall4E3DD0 = func() int16 {
	return GetServer().S().QuestHealthScale4E3DD0(questHealthScaleRuntime4E3DD0())
}

func RefreshQuestDifficulty_4E4170() {
	if gameFrame()%(5*gameFPS()) != 0 {
		return
	}
	before := float32(questParameterFloat(questDifficulty))
	questDifficultyNative4E3D50()
	if float64(questParameterFloat(questDifficulty)) != float64(before) {
		questHealthScaleCall4E3DD0()
	}
}

// UpdateSecretWallMotion_51B5D8 runs the original world-tick wall pass.
func UpdateSecretWallMotion_51B5D8(world *server.Server) {
	var first *server.SecretWall
	fps := gameFPS
	if world == nil {
		first = secretWallFirstNative410780()
	} else {
		first = world.Walls.FirstSecret_410780()
		fps = world.TickRate
	}
	if first == nil {
		return
	}
	queueWorld := world
	world = mapWallSectionWorld(world)
	server.UpdateSecretWallMotion_51B5D8(first, server.SecretWallMotionRuntime51B5D8{
		FPS:             fps,
		PlayMotionSound: world.PlaySecretWallMotionSound,
		QueueCollisionArea: func(area types.Rectf) {
			world.Map.EachObjInRect(area, func(obj *server.Object) bool {
				if obj != nil {
					enqueuePendingCollisionInWorld_537610(obj, queueWorld)
				}
				return true
			})
		},
	})
}

var mapHazardTypeByName518770 = func(name string) int32 {
	return int32(GetServer().S().Types.IndByID(name))
}

func LoadMapHazardTypes_518770() int {
	names := [...]string{"TeleportPentagram", "PressurePlate", "Spike", "PeriodicSpike"}
	for i, name := range names {
		id := mapHazardTypeByName518770(name)
		*memmap.PtrUint32(0x5D4594, mapHazardTypeIndicesOffset_81B1B0+4*uintptr(i)) = uint32(id)
		if id == 0 {
			return 0
		}
	}
	return 1
}
