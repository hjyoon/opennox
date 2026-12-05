package legacy

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	questTransitionMapFilenameOffset_7531F8 = 1567844 // GAME.EXE 004E8E50 returns this buffer.
	mapHazardTypeIndicesOffset_81B1B0       = 2386972 // GAME.EXE 0051877D stores the first of four type indices.
)

func CheckMatchTimeLimit_5096F0() { handleMatchTimerExpiryCall_5096F0() }

func Nox_xxx_countNonEliminatedPlayersInTeam_40A830(team *server.Team) int {
	return int(countNonEliminatedNative40A830(team))
}

func Nox_server_checkVictory_509A60() {
	winnerRuntime := deathmatchWinnerRuntime509x()
	GetServer().S().CheckVictory509A60(server.CheckVictoryRuntime509A60{
		ScoreLimit: func(flags uint16) uint16 {
			return uint16(GameModeScoreLimit_40A020(flags))
		},
		GameplayHasRivals: func() bool {
			return HasMatchOpponents_40A8A0() != 0
		},
		SendTeamWinner:   winnerRuntime.SendTeamWinner,
		SendPlayerWinner: winnerRuntime.SendPlayerWinner,
	})
}

var deathmatchHighScoreWinnerCall5098A0 = func() int32 {
	return GetServer().S().DeathmatchHighScoreWinner5098A0(deathmatchWinnerRuntime509x())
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
			outer.SwitchMap(alloc.GoString((*byte)(memmap.PtrOff(0x5D4594, questTransitionMapFilenameOffset_7531F8))))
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

func deathmatchWinnerRuntime509x() server.DeathmatchLowScoreWinnerRuntime5095E0 {
	return server.DeathmatchLowScoreWinnerRuntime5095E0{
		SendTeamWinner: func(winningTeam *server.Team, roundEndCause uint8) int32 {
			return sendTeamWinnerReport(netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER, winningTeam, roundEndCause, 0)
		},
		SendPlayerWinner: func(winner *server.Object, roundEndCause uint8) int32 {
			return int32(sendPlayerWinnerReport_4D8B90(winner, roundEndCause))
		},
	}
}

var deathmatchLowScoreWinnerCall5095E0 = func() int32 {
	return GetServer().S().DeathmatchLowScoreWinner5095E0(deathmatchWinnerRuntime509x())
}

// GAME.EXE 004D8B90 (PE32 file offset 0xD8B90) reports the winning player's net code.
func sendPlayerWinnerReport_4D8B90(winner *server.Object, roundEndCause uint8) uintptr {
	if winner != nil && !winner.Class().Has(object.ClassPlayer) {
		// The original returns the input pointer for non-players.
		return uintptr(unsafe.Pointer(winner))
	}
	winnerNetCode := uint16(server.ObjectNetCode(winner))
	serverFrame := gameFrame()
	return uintptr(GetServer().S().SendMatchWinner(netmsg.MSG_REPORT_DEATHMATCH_WINNER, winnerNetCode, roundEndCause, serverFrame))
}

// GAME.EXE 004D8BF0, 004D8C40 and 004D8C80 use the same team report fields.
func sendTeamWinnerReport(op netmsg.Op, team *server.Team, roundEndCause uint8, noWinnerID uint16) int32 {
	winnerTeamID := noWinnerID
	if team != nil {
		winnerTeamID = uint16(team.ID())
	}
	serverFrame := gameFrame()
	return GetServer().S().SendMatchWinner(op, winnerTeamID, roundEndCause, serverFrame)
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
		StoreDamageScale: setQuestDamageScale,
		StoreHealthScale: setQuestHealthScale,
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

func playSecretWallSound(wall *server.SecretWall, name string) {
	pos := types.Pointf{X: float32(23*wall.X + 11), Y: float32(23*wall.Y + 11)}
	id := sound.ByName(name)
	GetServer().S().Audio.EventPos(id, pos, 0, 0)
}

func Nox_xxx_updateUnits_51B100_D() {
	moving := false
	for wall := secretWallFirstNative410780(); wall != nil; wall = secretWallNextNative410790(wall) {
		switch wall.State {
		case 1:
			moving = false
			if wall.Flags&0xc == 0xc {
				wall.LastOpen--
				if wall.LastOpen == 0 {
					wall.State = 4
					playSecretWallSound(wall, GetServer().S().Walls.DefByInd(int(wall.Wall.TileIndex)).OpenSound())
				}
			}
		case 2:
			wall.OpenDelay--
			if wall.OpenDelay == 0 {
				wall.State = 1
				wall.LastOpen = gameFPS() * wall.OpenWait
			}
			moving = true
		case 3:
			moving = false
			if wall.Flags&0xc == 4 {
				wall.LastOpen--
				if wall.LastOpen == 0 {
					wall.State = 2
					playSecretWallSound(wall, GetServer().S().Walls.DefByInd(int(wall.Wall.TileIndex)).CloseSound())
				}
			}
		case 4:
			wall.OpenDelay++
			if wall.OpenDelay == 23 {
				wall.State = 3
				wall.LastOpen = gameFPS() * wall.OpenWait
			}
			moving = true
		}
		if moving {
			x, y := float64(23*wall.X)+11.5, float64(23*wall.Y)+11.5
			rect := types.Rectf{
				Min: types.Pointf{X: float32(x - 42.5), Y: float32(y - 42.5)},
				Max: types.Pointf{X: float32(x + 42.5), Y: float32(y + 42.5)},
			}
			GetServer().S().Map.EachObjInRect(rect, func(obj *server.Object) bool {
				if obj != nil {
					pendingCollisionEnqueue537610(obj)
				}
				return true
			})
		}
	}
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
