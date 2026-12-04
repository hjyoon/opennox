package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func Sub_43AA70() { updateWOLServerPosting() }

func updateWOLServerPosting() *byte {
	reconnecting := Get_dword_5d4594_528256() != 0
	if Get_dword_5d4594_528252() != 0 && reconnecting {
		NetworkLogPrint("RECON: Posting server to WOL")
	}
	SetLobbyHostSelectionActive_69B55C(0)
	clientUIWords.wol_game_data_ready = 1

	current := cliGamedataNative416590(0)
	record := unsafe.Slice((*byte)(serverSettingsAddress_416640()), wolServerRecordBytes)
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
	if *legacyQuestStateWord(1556160) != 0 {
		stage := uint16(1)
		if reconnecting {
			stage = uint16(Nox_game_getQuestStage_4E3CC0())
		}
		binary.LittleEndian.PutUint16(record[165:], stage)
	}
	record[104] = byte(Nox_xxx_servGetPlrLimit_409FA0())
	record[103] = byte(GetServer().S().Players.Count())
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		record[103]--
		record[104]--
	}
	mode := Sub_43BE50_get_video_mode_id()
	binary.LittleEndian.PutUint32(record[48:], legacyProtocolVersion)
	record[102] = record[102]&0x80 | byte(mode)
	binary.LittleEndian.PutUint32(record[44:], memmap.Uint32(0x5D4594, 814916))
	binary.LittleEndian.PutUint16(record[109:], uint16(GetServer().ServerPort()))
	ClientSetServerHost("localhost")

	result := (*byte)(cliGamedataNative416590(1))
	flags := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(result), 52)), 2)
	binary.LittleEndian.PutUint16(flags, binary.LittleEndian.Uint16(flags)&0xe90f|0x0100)
	return result
}
