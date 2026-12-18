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
)

func copyWOLPublishedMapRules(record []byte, live *server.GameSettingsRecord) []byte {
	rules := record[server.PublishedServerRulesOffsetPE32:server.PublishedServerRecordSizePE32]
	encoded := live.PE32Bytes()
	copy(rules, encoded[:])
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

	current := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsLiveRecordIndex))
	recordAddress := serverSettingsAddress_416640()
	record := unsafe.Slice((*byte)(recordAddress), server.PublishedServerRecordSizePE32)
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
	roster := &GetServer().S().Players
	players, maxPlayers := server.AdvertisedPlayerCounts(roster.Count(), int(settings.MaxPlayerCount),
		noxflags.HasEngine(noxflags.EngineNoRendering), roster.ByIndRaw(server.HostPlayerIndex).IsActive())
	settings.CurrentPlayerCount, settings.MaxPlayerCount = byte(players), byte(maxPlayers)
	mode := CurrentVideoModeID_43BE50()
	settings.ProtocolVersion = legacyProtocolVersion
	// GAME.EXE 0043AB94 retains the resolution limit bit before inserting the current mode.
	settings.DisplayModeAndFlags = settings.DisplayModeAndFlags&server.ServerLimitMaxRes | server.ServerFlags2(mode)
	settings.PackedMapPosition = memmap.Uint32(0x5D4594, lobbyHostMapXOffset_69B4D8)
	binary.LittleEndian.PutUint16(settings.ListenPort[:], uint16(GetServer().ServerPort()))
	ClientSetServerHost("localhost")

	options := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
	options.GameFlags = options.GameFlags&0xe90f | uint16(noxflags.GameModeArena)
	return &options.MapAndServerName[0]
}

// PublishUpdatedWOLRules_416690 refreshes the shared Westwood rules record.
// GAME.EXE passes its encoded record to the retired WOL transport at 00416700.
func PublishUpdatedWOLRules_416690() {
	if ConnectionMode_43AF70() != 1 {
		return
	}
	live := (*server.GameSettingsRecord)(indexedGameSettingsRecord_416590(server.GameSettingsLiveRecordIndex))
	refreshGameSettings_4161E0()
	record := unsafe.Slice((*byte)(serverSettingsAddress_416640()), server.PublishedServerRecordSizePE32)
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
