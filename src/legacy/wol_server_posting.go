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

func PrepareWOLServerPosting_43AA70() { prepareWOLServerPosting_43AA70() }

func prepareWOLServerPosting_43AA70() *byte {
	reconnecting := WOLReconnectLoginInProgress_655514() != 0
	if WOLReconnectScheduled_655510() != 0 && reconnecting {
		NetworkLogPrint("RECON: Posting server to WOL")
	}
	SetLobbyHostSelectionActive_69B55C(0)
	clientUIWords.wolServerRecordReady_69B560 = 1

	current := cliGamedataNative416590(0)
	recordAddress := serverSettingsAddress_416640()
	record := unsafe.Slice((*byte)(recordAddress), wolServerRecordBytes)
	settings := (*server.Settings)(recordAddress)
	copy(record[111:], unsafe.Slice((*byte)(current), len(record)-111))
	binary.LittleEndian.PutUint16(record[163:], uint16(noxflags.GetGame()))
	for off := 135; off < 163; off++ {
		record[off] = 0xff
	}

	serverName := record[120:135]
	clear(serverName)
	copy(serverName, Nox_xxx_serverOptionsGetServername_40A4C0())
	mapName := record[111:120]
	length := copy(mapName[:len(mapName)-1], Nox_xxx_mapGetMapName_409B40())
	mapName[length] = 0
	if *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 {
		stage := uint16(1)
		if reconnecting {
			stage = uint16(Nox_game_getQuestStage_4E3CC0())
		}
		binary.LittleEndian.PutUint16(record[165:], stage)
	}
	settings.MaxPlayerCount = byte(Nox_xxx_servGetPlrLimit_409FA0())
	settings.CurrentPlayerCount = byte(GetServer().S().Players.Count())
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		settings.CurrentPlayerCount--
		settings.MaxPlayerCount--
	}
	mode := Sub_43BE50_get_video_mode_id()
	binary.LittleEndian.PutUint32(record[48:], legacyProtocolVersion)
	// GAME.EXE 0043AB94 retains the resolution limit bit before inserting the current mode.
	settings.DisplayModeAndFlags = settings.DisplayModeAndFlags&server.ServerLimitMaxRes | server.ServerFlags2(mode)
	binary.LittleEndian.PutUint32(record[44:], memmap.Uint32(0x5D4594, lobbyHostMapXOffset_69B4D8))
	binary.LittleEndian.PutUint16(settings.ListenPort[:], uint16(GetServer().ServerPort()))
	ClientSetServerHost("localhost")

	result := (*byte)(cliGamedataNative416590(1))
	flags := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(result), 52)), 2)
	binary.LittleEndian.PutUint16(flags, binary.LittleEndian.Uint16(flags)&0xe90f|0x0100)
	return result
}
