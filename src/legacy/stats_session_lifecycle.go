package legacy

import (
	"encoding/binary"
	"time"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	WOLStatsReportInputSlot         = 15 // GAME.EXE 004D2B30 checks this slot.
	statsServerPortOffset_68954C    = 0x68954C - 0x5D4594
	statsServerAddressOffset_689558 = 0x689558 - 0x5D4594
	statsServerAddressSize          = 16 // GAME.EXE 004282D4 supplies the field width to strncpy.
)

func BeginGameStats_426060() {
	SetTrackedStatsPlayerCount_668DD0(0)
	statsStartedUnix_666DC8 = uint32(time.Now().Unix())
	srv := GetServer().S()
	port := int32(int16(srv.ServerPort()))
	setStatsDestination_4282D0([]byte(srv.GetOwnIP()), port)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		fillQuestStatsHeader_426320()
		return
	}
	if !noxflags.HasGame(noxflags.GameOnline) {
		return
	}
	rebuildSessionStatsPlayers_4260B8(srv)
	fillSessionStatsHeader_426150()
	sendSessionStatsReport(gameStatsReportInitial)
	*memmap.PtrUint16(0x5D4594, gameStatsHeaderOffset_666B48+gameStatsPlayerCountFieldOffset) = 0
}

// GAME.EXE 004260B8 and 00426468 clear the live slots, then register the
// host before starting a fresh live scan for the other participants.
func rebuildSessionStatsPlayers_4260B8(srv *server.Server) {
	for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
		player.StatsRecordIndex = -1
	}
	if host := srv.Players.ByInd(server.HostPlayerIndex); host != nil {
		statsTrackPlayer425F10(host)
	}
	for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
		if player.PlayerInd != server.HostPlayerIndex {
			statsTrackPlayer425F10(player)
		}
	}
}

// fillSessionStatsHeader_426150 prepares the non-Quest online header.
// GAME.EXE PE32 file offset 0x026150.
func fillSessionStatsHeader_426150() {
	if !noxflags.HasGame(noxflags.GameOnline) || noxflags.HasGame(noxflags.GameModeQuest) {
		return
	}
	settings := (*server.Settings)(serverSettingsAddress_416640())
	game := (*server.Settings2)(gameSettingsRecordPointer_416590(server.GameSettingsLiveRecordIndex))
	header := memmap.Slice(0x5D4594, gameStatsHeaderOffset_666B48)[:gameStatsHeaderSizePE32]
	putWord := binary.NativeEndian.PutUint32
	binary.NativeEndian.PutUint16(header[gameStatsPlayerCountFieldOffset:], uint16(settings.CurrentPlayerCount))
	putWord(header[gameStatsMaxPlayersFieldOffset:], uint32(settings.MaxPlayerCount))
	putWord(header[gameStatsWOLGameIDFieldOffset:], settings.WOLGameID)
	putWord(header[gameStatsProductSKUFieldOffset:], wolProductSKU_4200E0())
	header[gameStatsTournamentFieldOffset] = byte(bool2int(noxflags.GameFlag(game.GameFlags).Has(noxflags.GameIndividualLadder | noxflags.GameClanLadder)))
	mode := noxflags.GameFlag(game.GameFlags)
	for report, flag := range [...]noxflags.GameFlag{
		noxflags.GameModeArena, noxflags.GameModeCTF, noxflags.GameModeFlagBall, noxflags.GameModeKOTR, noxflags.GameModeElimination,
	} {
		if mode.Has(flag) {
			putWord(header[gameStatsGameTypeFieldOffset:], uint32(report))
			break
		}
	}
	header[gameStatsClanGameFieldOffset] = byte(bool2int(!noxflags.GameFlag(game.GameFlags).Has(noxflags.GameIndividualLadder)))
	putWord(header[gameStatsScoreLimitFieldOffset:], uint32(game.ScoreLimit))
	putWord(header[gameStatsTimeLimitFieldOffset:], uint32(game.TimeLimitMinutes))
	header[gameStatsAccessFlagsFieldOffset] = byte(settings.AccessFlags)
	putWord(header[gameStatsMinExperienceFieldOffset:], uint32(settings.ExperienceLimits&0xf))
	putWord(header[gameStatsMaxExperienceFieldOffset:], uint32(settings.ExperienceLimits>>4))
	putWord(header[gameStatsMinPingFieldOffset:], uint32(binary.LittleEndian.Uint16(settings.RestrictedPingMin[:])))
	putWord(header[gameStatsMaxPingFieldOffset:], uint32(binary.LittleEndian.Uint16(settings.RestrictedPingMax[:])))
	header[gameStatsVideoModeFieldOffset] = byte(settings.DisplayModeAndFlags)
	header[gameStatsVisibilityFieldOffset] = byte(settings.AccessFlags & (server.ServerClosed | server.ServerPrivate))
	header[gameStatsTeamCountFieldOffset] = registeredTeamCount_417DE0()
	statsCopyStringField(header[gameStatsGameNameFieldOffset:][:server.SettingsServerNameSize+1], game.MapAndServerName[server.SettingsMapNameSize:])

	// GAME.EXE 004262CC copies 25 DWORDs from the live rules address, including
	// bytes after the first 58-byte rules record.
	const ruleCopySize = 25 * 4
	rules := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(game), server.SettingsSpellMaskOffset)), ruleCopySize)
	copy(header[gameStatsRuleCopyFieldOffset:][:ruleCopySize], rules)
	putWord(header[gameStatsArmorMaskFieldOffset:], game.AllowedArmorMask)
	putWord(header[gameStatsWeaponMaskFieldOffset:], binary.LittleEndian.Uint32(game.AllowedWeaponMask[:]))
	statsCopyStringField(header[gameStatsScenarioFieldOffset:][:server.SettingsMapNameSize], game.MapAndServerName[:server.SettingsMapNameSize-1])
	putWord(header[gameStatsResetTailFieldOffset:], 0)
	clear(header[gameStatsResetWordsFieldOffset:][:4*4])
}

func FinishGameStats_4264D0() { finishGameStats_4264D0() }

// FinishWOLRoundStats_4D26A1 handles the local reports shared by round
// intermission and a map change from the server options.
func FinishWOLRoundStats_4D26A1() bool {
	if ConnectionMode_43AF70() != 1 || noxflags.HasGame(noxflags.GameModeChat) {
		return false
	}
	flushStatsReport4263C0()
	// GAME.EXE 0040DF90 calls the retired Westwood results service here.
	finishGameStats_4264D0()
	return true
}

func finishGameStats_4264D0() int32 {
	if noxflags.HasGame(noxflags.GameModeQuest) {
		binary.NativeEndian.PutUint32(questStatsHeader()[questStatsDurationFieldOffset:], uint32(time.Now().Unix())-statsStartedUnix_666DC8)
		return finishQuestStatsReport()
	}
	if noxflags.HasGame(noxflags.GameOnline) {
		srv := GetServer().S()
		for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
			updateStatsPlayerByte(player, 1, statsDisconnectReasonOffset_666DE5)
		}
		*memmap.PtrUint32(0x5D4594, gameStatsHeaderOffset_666B48+gameStatsDurationFieldOffset) = uint32(time.Now().Unix()) - statsStartedUnix_666DC8
	}
	return sendSessionStatsReport(gameStatsReportFinal)
}

func setStatsDestination_4282D0(address []byte, port int32) *byte {
	dst := memmap.PtrT[[statsServerAddressSize]byte](0x5D4594, statsServerAddressOffset_689558)
	statsCopyStringField(dst[:], address[:min(len(address), len(dst))])
	*memmap.PtrUint32(0x5D4594, statsServerPortOffset_68954C) = uint32(port)
	return &dst[0]
}

func sendSessionStatsReport(mode int32) int32 {
	if mode == gameStatsReportInitial {
		statsBulkColumns.names, statsBulkColumns.ips, statsBulkColumns.teams = nil, nil, nil
		statsBulkColumns.classes, statsBulkColumns.pairs = nil, nil
	}
	return statsReport(&statsBulkColumns, memmap.Slice(0x5D4594, gameStatsHeaderOffset_666B48), int(mode))
}
