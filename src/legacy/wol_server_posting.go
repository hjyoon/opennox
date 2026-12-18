package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	lobbyHostMapXOffset_69B4D8 = 814916 // GAME.EXE 0x439DD0 stores the first map coordinate.
	lobbyHostMapYOffset_69B4DA = 814918 // GAME.EXE 0x439DD7 stores the second map coordinate.

	wolPublishedRulesOffsetPE32 = 0x6f // GAME.EXE 0043AAC5 and 004166BD copy the live rules here.
)

func copyWOLPublishedMapRules(record []byte, live unsafe.Pointer) []byte {
	rules := record[wolPublishedRulesOffsetPE32:][:server.SettingsRecordSizePE32]
	copy(rules, unsafe.Slice((*byte)(live), len(rules)))
	return rules
}

func PrepareWOLServerPosting_43AA70() { prepareWOLServerPosting_43AA70() }

func prepareWOLServerPosting_43AA70() *byte {
	reconnecting := WOLReconnectLoginInProgress_655514() != 0
	if WOLReconnectScheduled_655510() != 0 && reconnecting {
		NetworkLogPrint("RECON: Posting server to WOL")
	}
	SetLobbyHostSelectionActive_69B55C(0)
	clientUIWords.wolServerRecordReady_69B560 = 1

	current := gameSettingsRecordPointer_416590(server.GameSettingsLiveRecordIndex)
	recordAddress := serverSettingsAddress_416640()
	record := unsafe.Slice((*byte)(recordAddress), wolServerRecordBytes)
	settings := (*server.Settings)(recordAddress)
	rules := copyWOLPublishedMapRules(record, current)
	binary.LittleEndian.PutUint16(rules[server.SettingsModeFlagsOffset:], uint16(noxflags.GetGame()))
	for off := server.SettingsSpellMaskOffset; off < server.SettingsModeFlagsOffset; off++ {
		rules[off] = 0xff
	}

	serverName := rules[server.SettingsMapNameSize:][:server.SettingsServerNameSize]
	clear(serverName)
	copy(serverName, ServerName_40A4C0())
	mapName := rules[:server.SettingsMapNameSize]
	length := copy(mapName[:len(mapName)-1], CurrentMapName_409B40())
	mapName[length] = 0
	if *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 {
		stage := uint16(1)
		if reconnecting {
			stage = uint16(Nox_game_getQuestStage_4E3CC0())
		}
		binary.LittleEndian.PutUint16(rules[server.SettingsScoreLimitOffset:], stage)
	}
	settings.MaxPlayerCount = byte(ServerPlayerLimit_409FA0())
	settings.CurrentPlayerCount = byte(GetServer().S().Players.Count())
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		settings.CurrentPlayerCount--
		settings.MaxPlayerCount--
	}
	mode := CurrentVideoModeID_43BE50()
	binary.LittleEndian.PutUint32(record[48:], legacyProtocolVersion)
	// GAME.EXE 0043AB94 retains the resolution limit bit before inserting the current mode.
	settings.DisplayModeAndFlags = settings.DisplayModeAndFlags&server.ServerLimitMaxRes | server.ServerFlags2(mode)
	binary.LittleEndian.PutUint32(record[44:], memmap.Uint32(0x5D4594, lobbyHostMapXOffset_69B4D8))
	binary.LittleEndian.PutUint16(settings.ListenPort[:], uint16(GetServer().ServerPort()))
	ClientSetServerHost("localhost")

	result := (*byte)(gameSettingsRecordPointer_416590(1))
	flags := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(result), 52)), 2)
	binary.LittleEndian.PutUint16(flags, binary.LittleEndian.Uint16(flags)&0xe90f|0x0100)
	return result
}

// PublishUpdatedWOLRules_416690 refreshes the shared Westwood rules record.
// GAME.EXE passes its encoded record to the retired WOL transport at 00416700.
func PublishUpdatedWOLRules_416690() {
	if ConnectionMode_43AF70() != 1 {
		return
	}
	live := indexedGameSettingsRecord_416590(server.GameSettingsLiveRecordIndex)
	refreshGameSettings_4161E0()
	record := unsafe.Slice((*byte)(serverSettingsAddress_416640()), wolServerRecordBytes)
	rules := copyWOLPublishedMapRules(record, live)
	if *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 {
		flags := binary.LittleEndian.Uint16(rules[server.SettingsModeFlagsOffset:])
		flags = flags&^uint16(noxflags.GameModeChat) | uint16(noxflags.GameModeQuest)
		binary.LittleEndian.PutUint16(rules[server.SettingsModeFlagsOffset:], flags)
		binary.LittleEndian.PutUint16(rules[server.SettingsScoreLimitOffset:], uint16(questStageNative4E3CC0()))
	}
	clearGameSettingsDirty_4164F0()
}

// GAME.EXE 004DE141 and 004DEA00 refresh the active rules before the
// publication routine takes its own snapshot of player counts and rules.
func refreshWOLRulesAfterPlayerChange_4DE141() {
	if ConnectionMode_43AF70() == 1 {
		RefreshGameSettings_4161E0()
		PublishUpdatedWOLRules_416690()
	}
}
