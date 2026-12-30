package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const questSaveTransferStatusOffset_6552FC = 527720 // GAME.EXE 0041D1A4 stores the client-side transfer status.

func RegisteredTeamCount_417DE0() int { return int(registeredTeamCount_417DE0()) }

// RegisteredTeamCountInWorld_417DE0 counts the listening world's private teams.
func RegisteredTeamCountInWorld_417DE0(world *server.Server) int {
	return int(countRegisteredTeams_417DE0(world.Teams.First, world.Teams.Next))
}

func RemoveActiveTeams_417CF0() {
	removeActiveTeams_417CF0()
}

func MatchTimerEnabled_40A220() int { return int(matchTimerEnabledNative_40A220()) }

func MatchTimerRemainingMillis_40A230() uint32 {
	return uint32(matchTimerRemainingMillisNative_40A230())
}

func SetQuestSaveTransferStatus_41D1A0(status int) {
	*memmap.PtrInt32(0x5D4594, questSaveTransferStatusOffset_6552FC) = int32(status)
}

func questSaveTransferStatus_41D1B0() int32 {
	return memmap.Int32(0x5D4594, questSaveTransferStatusOffset_6552FC)
}

func SetGameModeScoreLimit_409FB0(mode, limit uint16) {
	setGameModeScoreLimit_409FB0(int16(mode), limit)
}

// SetGameModeScoreLimitInWorld_409FB0 applies the original WORD limit to one world.
func SetGameModeScoreLimitInWorld_409FB0(world *server.Server, mode, limit uint16) {
	setGameModeScoreLimitInWorld_409FB0(world, int16(mode), limit)
}

func ServerOptionsOpen_459DA0() int { return bool2int(serverWindows.options != nil) }

func RecordPlayerStatsDisconnect_425E90(player *server.Player, reason int8) {
	updateStatsPlayerByte(player, byte(reason), statsDisconnectReasonOffset_666DE5)
}

func TrackStatsPlayer_425F10(player *server.Player) {
	statsTrackPlayer425F10(player)
}

func ResetPlayerScores_416E50(reportScores int) {
	resetPlayerScores_416E50(int32(reportScores))
}

// ResetPlayerScoresInWorld_416E50 clears scores and sends reports to the match.
func ResetPlayerScoresInWorld_416E50(world *server.Server, reportScores int) {
	resetPlayerScoresWithRoster_416E50(matchRosterRuntime40A830(world), int32(reportScores))
}

func Nox_xxx_frameCounterSetCopyToNextFrame_5281D0() {
	setMonsterSightScanOverrideFromGameFrame(1)
}

func Nox_xxx_countObserverPlayers_425BF0() int {
	return CountObserverPlayersInWorld_425BF0(nil)
}

// CountObserverPlayersInWorld_425BF0 counts the listening world's observers.
func CountObserverPlayersInWorld_425BF0(world *server.Server) int {
	if !noxflags.HasGame(noxflags.GameClanLadder) {
		return 0
	}
	if world == nil {
		world = GetServer().S()
	}
	players := &world.Players
	var count int
	for player := players.First(); player != nil; player = players.Next(player) {
		if player.StatusFlags&server.PlayerStatusObserver != 0 &&
			player.StatusFlags&server.PlayerStatusEliminated == 0 && player.PlayerIndex() != server.HostPlayerIndex {
			count++
		}
	}
	return count
}

// GAME.EXE 004358A6 loads the count of names in the original list.
const randomClientNameCountOffset_69B348 = 0x69B348 - 0x5D4594

// RandomClientName_4358A0 selects from the original 33 names, each at most
// eight bytes before its NUL. GAME.EXE PE32 file offset 0x0358A0.
func RandomClientName_4358A0() string {
	names := [...]string{
		"Dweezle", "Glork", "Floogle", "Goombah", "Kraun", "Kloog", "Zurg", "Darg",
		"Arfingle", "Buurl", "Gurgin", "Grok", "Hurlong", "Luric", "Lupis", "Mallik",
		"Thrall", "Norwood", "Nulik", "Orin", "Olaf", "Orguk", "Pervis", "Paavik",
		"Qix", "Xevin", "Xurcon", "Markoan", "Yuric", "Yoovis", "Yalek", "Zug", "Zivik",
	}
	count := memmap.PtrUint32(0x5D4594, randomClientNameCountOffset_69B348)
	if *count == 0 || *count > uint32(len(names)) {
		*count = uint32(len(names))
	}
	index := commonRandomIntMinMax(0, int32(*count)-1)
	return names[index]
}

// The GAME.EXE entries at 005281D0 and 005281E0 schedule the override for
// the next frame and the current frame, respectively.
func setMonsterSightScanOverrideFromGameFrame(frameOffset uint32) int32 {
	frame := gameFrame() + frameOffset
	server.SetMonsterSightScanOverrideFrame_833B18(gameFrame() + frameOffset)
	return int32(frame)
}
