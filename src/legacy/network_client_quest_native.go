package legacy

import (
	"encoding/binary"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/questwire"
)

const gauntletPlayerDetails = 21 // GAME.EXE 004D9DD9 writes this subtype.

var clientQuestPacketSizes = [...]uint8{
	0: 2, 1: 4,
	questwire.GameOver:            questwire.GameOverSize,
	4:                             5,
	questwire.StagesCleared:       questwire.StatSize,
	questwire.AnkhsUsed:           questwire.StatSize,
	questwire.MonsterKills:        questwire.StatSize,
	questwire.GeneratorsDestroyed: questwire.StatSize,
	questwire.SecretsFound:        questwire.StatSize,
	questwire.BonusPoints:         questwire.StatSize,
	questwire.StatSummary:         questwire.StatSummarySize,
	questwire.Scoreboard:          questwire.ScoreboardSize,
	13:                            69, 14: 69, 15: 4, 16: 12, 17: 4, 18: 4, 19: 4,
	20: 2, gauntletPlayerDetails: 8, 22: 5, 23: 5, 24: 3, 25: 7, 26: 6,
	questwire.SaveTransferStatus: questwire.SaveTransferSize,
	29:                           4, 30: 5, 31: 5, 32: 5, 33: 52,
}

func clientQuestPacket(data []byte) int {
	if len(data) < 2 || int(data[1]) >= len(clientQuestPacketSizes) {
		return -1
	}
	subtype := data[1]
	size := int(clientQuestPacketSizes[subtype])
	if size == 0 || len(data) < size {
		return -1
	}
	switch subtype {
	case questwire.GameOver:
		// GAME.EXE 00493BD8 tests for exactly 1 before opening the results window.
		if ClientConnectionWord_43C700() == 1 {
			showQuestGameOverResults_49B4B0(&data[0])
		}
		return size
	case 30, 31, 32:
		receiveQuestAwardNotice_493F8C(data)
		return size
	case 16:
		clientQuestGreenZap_493D68(data)
		return size
	case 25:
		clientQuestFireBurst_493E8A(data)
		return size
	}
	var connected bool
	switch subtype {
	case 0, 1, gauntletResetHiddenRankMode, 24:
		// The original Quest startup, participation, rank and key window
		// branches compare the connection word with one.
		connected = ClientConnectionWord_43C700() == 1
	default:
		connected = Nox_client_isConnected()
	}
	if subtype >= questwire.Scoreboard && subtype <= 14 {
		if connected {
			packet := &data[0]
			switch subtype {
			case questwire.Scoreboard:
				questWinCall450770(packet)
			case 13:
				questStageBriefingCall450980(packet, int32(data[4]&1))
			case 14:
				questStartBriefingCall450A30(packet, 1)
			}
		}
		SetQuestStartOverlayActive_750424(0)
		return size
	}
	if !connected {
		return size
	}
	word := func(index int) uint16 { return binary.LittleEndian.Uint16(data[index : index+2]) }
	switch subtype {
	case 0:
		if noxflags.HasGame(noxflags.GameHost) {
			ClearQuickbarAndAbilityLevels_460380()
			Nox_xxx_cliPrepareGameplay1_460E60()
			restoreQuestHostCharacter_493B50()
		}
		SetFloatingPlayerTubesVisible_470AA0(1)
		resetClientQuestVoteChoice_48D4A0()
		rebuildClientMeters()
		openRankViewFromFirstPage_4705B0()
	case 1:
		Nox_xxx_clientPlaySoundSpecial_452D80(1008, 100)
		if player := lookupPlayerByNetCode417040(uint32(word(2))); player != nil && !noxflags.HasGame(noxflags.GameHost) {
			player.QuestParticipation = 1
		}
	case 4:
		code := word(3)
		if player := lookupPlayerByNetCode417040(uint32(code)); player != nil {
			player.QuestClientRank = player.QuestClientRank&^255 | uint32(data[2])
		}
		if uint32(code) == uint32(ClientPlayerNetCode()) {
			setInventoryQuestExtraLives_463420(uint32(data[2]))
		}
	case 15:
		if drawable := GetClient().Cli().Objs.ByNetCodeStatic(int(word(2))); drawable != nil {
			drawable.UnionDoor().LockOverlayState = 0
		}
	case 17:
		removeClientBookSpell_45D320(int32(word(2)))
	case 18:
		disableClientBookAbility(int32(word(2)))
	case 19:
		removeClientBookGuide_45D400(int32(word(2)))
	case gauntletResetHiddenRankMode:
		if rankViewVisible_470580() == 0 {
			openRankViewFromFirstPage_4705B0()
		}
	case gauntletPlayerDetails:
		if player := lookupPlayerByNetCode417040(uint32(word(6))); player != nil {
			player.QuestClientDetails = binary.LittleEndian.Uint32(data[2:6])
		}
	case 22, 23:
		if player := lookupPlayerByNetCode417040(uint32(word(3))); player != nil {
			setPlayerQuestKeyReceived(player, byte(subtype), data[2])
		}
	case 24:
		requestServerKeySharingVisibility_4BFBB0(uintptr(data[2]))
	case 26:
		spawnPointSparks_499610(memmap.Int32(0x5D4594, 1200788), 25, 500, 25, int32(int16(word(2))), int32(int16(word(4))))
	case questwire.SaveTransferStatus:
		SetQuestSaveTransferStatus_41D1A0(int(data[2]))
	case 29:
		updateInventoryPlayerLevel(int32(word(2)))
	case 33:
		receiveQuestKeyNotice_4941C7(data)
	}
	return size
}

// GAME.EXE 00493B55 and 00493B5F pass the live path at 0085DEE4 separately
// to the server send and the local restore.
func restoreQuestHostCharacter_493B50() {
	SendServerPlayerSave_41CC00(clientSaveFileInfo().Path())
	loadClientSaveHeader(clientSaveFileInfo().Path())
}
