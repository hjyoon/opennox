package legacy

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverOptionsDirtyOffset_6D3DA4    = 1046544 // GAME.EXE 0x459D54 stores the pending options update flag.
	statsDisconnectReasonOffset_666DE5 = 600145  // GAME.EXE 00425EC8 writes the reason byte in each 32-byte stats record.
)

const (
	QuestDisconnectAfterSaveOffset_7504E0 = 1556300 // GAME.EXE 0x4D796B sets the disconnect-after-save player bit.
	questSaveTransferStatusOffset_6552FC  = 527720  // GAME.EXE 0x41D1A4 stores the client-side transfer status.
)

func RegisteredTeamCount_417DE0() int { return int(registeredTeamCount_417DE0()) }

func RemoveActiveTeams_417CF0() {
	removeActiveTeams_417CF0()
}

func MatchTimerState_40A220() int { return int(matchTimerStateNative_40A220()) }

func MatchTimerRemainingMillis_40A230() uint32 {
	return uint32(matchTimerRemainingMillisNative_40A230())
}

func SetQuestSaveTransferStatus_41D1A0(status int) {
	*memmap.PtrInt32(0x5D4594, questSaveTransferStatusOffset_6552FC) = int32(status)
}

func SetGameModeScoreLimit_409FB0(mode, limit uint16) {
	setGameModeScoreLimit_409FB0(int16(mode), limit)
}

func SetServerOptionsDirty_459D50(value int) {
	*memmap.PtrUint32(0x5D4594, serverOptionsDirtyOffset_6D3DA4) = uint32(value)
}

func ServerOptionsDirty_459D60() int {
	return int(memmap.Int32(0x5D4594, serverOptionsDirtyOffset_6D3DA4))
}

func ServerOptionsOpen_459DA0() int { return bool2int(serverWindows.options != nil) }

func Nox_xxx_cliSetSettingsAcquired_4169D0(value int) {
	settingsAcquiredNative4169D0(int32(value))
}

func clearQuestDisconnectAfterSave_4D79A0(player uint8) int32 {
	// The original x86 shift uses the low five bits of the player index.
	mask := ^(uint32(1) << (player & 31))
	*legacyQuestStateWord(QuestDisconnectAfterSaveOffset_7504E0) &= mask
	return int32(mask)
}

func ClearQuestDisconnectAfterSave_4D79A0(player ntype.PlayerInd) {
	clearQuestDisconnectAfterSave_4D79A0(uint8(player))
}

func RecordPlayerStatsDisconnect_425E90(player *server.Player, reason int8) {
	updateStatsPlayerByte(player, byte(reason), statsDisconnectReasonOffset_666DE5)
}

func TrackStatsPlayer_425F10(player *server.Player) {
	statsTrackPlayer425F10(player)
}

func ResetPlayerScores_416E50(reportScores int) {
	resetPlayerScoresNative416E50(int32(reportScores))
}

const serverGUISettingsWireSize = 58 // GAME.EXE 004DD9CF and 004DD9E1 copy 14 DWORDs and one word.

func sendServerGUISettings_4DD9B0(code byte, settings unsafe.Pointer, player int32) int32 {
	var packet [2 + serverGUISettingsWireSize]byte
	packet[0], packet[1] = byte(netmsg.MSG_UPDATE_GUI_GAME_SETTINGS), code
	copy(packet[2:], unsafe.Slice((*byte)(settings), serverGUISettingsWireSize))
	return sendImportantPacketNative(player, unsafe.Pointer(&packet[0]), int32(len(packet)), nil, 0, 1)
}

func SendServerGUISettings_4DD9B0(code int, settings *server.Settings2, player int) {
	sendServerGUISettings_4DD9B0(byte(code), unsafe.Pointer(settings), int32(player))
}

func Nox_xxx_frameCounterSetCopyToNextFrame_5281D0() {
	setMonsterSightFrameCopy(1)
}

func Nox_xxx_countObserverPlayers_425BF0() int {
	if !noxflags.HasGame(noxflags.GameFlag16) {
		return 0
	}
	players := &GetServer().S().Players
	var count int
	for player := players.First(); player != nil; player = players.Next(player) {
		if player.StatusFlags&1 != 0 && player.StatusFlags&0x20 == 0 && player.PlayerInd != 31 {
			count++
		}
	}
	return count
}
func Nox_xxx_getRandomName_4358A0() string {
	names := [...]string{
		"Dweezle", "Glork", "Floogle", "Goombah", "Kraun", "Kloog", "Zurg", "Darg",
		"Arfingle", "Buurl", "Gurgin", "Grok", "Hurlong", "Luric", "Lupis", "Mallik",
		"Thrall", "Norwood", "Nulik", "Orin", "Olaf", "Orguk", "Pervis", "Paavik",
		"Qix", "Xevin", "Xurcon", "Markoan", "Yuric", "Yoovis", "Yalek", "Zug", "Zivik",
	}
	count := memmap.PtrUint32(0x5D4594, 814516)
	if *count == 0 || *count > uint32(len(names)) {
		*count = uint32(len(names))
	}
	index := commonRandomIntMinMax(0, int32(*count)-1)
	return names[index]
}
func setMonsterSightFrameCopy(increment uint32) int32 {
	frame := gameFrame() + increment
	*memmap.PtrUint32(0x5D4594, 2487684) = gameFrame() + increment
	return int32(frame)
}
