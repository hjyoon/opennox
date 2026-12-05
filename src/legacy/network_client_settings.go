package legacy

import (
	"bytes"
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	clientPreviousGameSettingsOffset_6F97D8 = 1200708 // GAME.EXE 0x48F528 copies the settings record to the comparison snapshot.
)

const clientSettingsRecordSize = 58
const clientDecodeStringsFile = `C:\NoxPost\src\Client\Network\cdecode.c`

func clientSettingsRecord(index byte) []byte {
	return unsafe.Slice((*byte)(cliGamedataNative416590(int32(index))), clientSettingsRecordSize)
}

func clientGameSettingsPacket(data []byte) {
	legacyWords.clientGameSettingsChanged_6F9814 = 0
	frame := binary.LittleEndian.Uint32(data[1:5])
	if uint32(lastGameSettingsFrame_40A350()) >= frame {
		return
	}
	setLastGameSettingsFrame_40A340(int32(frame))
	hadCTF := noxflags.HasGame(noxflags.GameModeCTF)
	hadQuest := noxflags.HasGame(noxflags.GameModeQuest)
	if noxflags.HasGame(noxflags.GameHost) {
		return
	}
	noxflags.UnsetGame(noxflags.GameFlag(524272))
	noxflags.SetGame(noxflags.GameFlag(binary.LittleEndian.Uint32(data[9:13])))
	replaceServerRuleFlags_409E40(int32(binary.LittleEndian.Uint32(data[13:17])))
	Nox_client_setVersion_409AE0(binary.LittleEndian.Uint32(data[5:9]))
	setServerPlayerLimit_409F80(int32(data[17]))

	settings := clientSettingsRecord(0)
	if int(int8(settings[56])) != int(data[19]) || binary.LittleEndian.Uint16(settings[54:56]) != uint16(data[18]) {
		legacyWords.clientGameSettingsChanged_6F9814 = 1
	}
	binary.LittleEndian.PutUint16(settings[54:56], uint16(data[18]))
	settings[56] = data[19]
	if int8(data[9]) >= 0 {
		copy(settings[52:54], data[9:11])
		alloc.StrCopy(settings[:server.SettingsMapNameSize], CurrentMapName_409B40())
	}
	if !noxflags.HasGame(noxflags.GameModeCTF) {
		hideCTFHUD455C10()
	} else if !hadCTF {
		startCTFHUD455A50(2)
	}
	// The original uses the previous CTF bit for both entry transitions.
	if !noxflags.HasGame(noxflags.GameModeFlagBall) {
		hideFlagBallHUD456050()
	} else if !hadCTF {
		startFlagBallHUD455F60()
	}
	if hadQuest && !noxflags.HasGame(noxflags.GameModeQuest) {
		s := GetServer().S()
		for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
			s.ClientPlayerRespawn417680(player, 255)
		}
		if !noxflags.HasGame(noxflags.GameInitialMapLoaded) && GameGetPlayState() == 3 {
			Nox_game_exit_xxx2()
		}
	}
}

func clientGameSettings2Packet(data []byte) {
	if noxflags.HasGame(noxflags.GameHost) {
		return
	}
	settings := clientSettingsRecord(0)
	name := data[1:16]
	if end := bytes.IndexByte(name, 0); end >= 0 {
		name = name[:end]
	}
	serverName := settings[server.SettingsMapNameSize:24]
	clear(serverName)
	copy(serverName, name)

	snapshot := unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, clientPreviousGameSettingsOffset_6F97D8)), clientSettingsRecordSize)
	if !bytes.Equal(snapshot[24:52], data[17:45]) {
		legacyWords.clientGameSettingsChanged_6F9814 = 1
	}
	copy(settings[24:44], data[17:37])
	applyServerSpellMask(unsafe.Pointer(&settings[24]))
	copy(settings[44:52], data[37:45])
	if limit := binary.LittleEndian.Uint32(data[45:49]); limit != 0 {
		setMatchTimerStateNative_40A1F0(1)
		setMatchTimerRemainingMillisNative_40A310(int32(limit))
	} else {
		setMatchTimerStateNative_40A1F0(0)
	}
	copy(snapshot, settings)
	if Nox_client_isConnected() && legacyWords.clientGameSettingsChanged_6F9814 != 0 {
		printCenteredText445490(loadLocalizedString("OptionsChanged", clientDecodeStringsFile))
		Nox_xxx_clientPlaySoundSpecial_452D80(310, 100)
	}
}

func clientGUISettingsPacket(data []byte) {
	index := data[1]
	settings := clientSettingsRecord(index)
	oldFlags := settings[52]
	copy(settings, data[2:60])
	if (oldFlags^data[54])&(1<<5) != 0 {
		refreshClientOptionRoster()
	}
	if clientGameSettingsAcquired_4169C0() == 0 {
		if ServerOptionsOpen_459DA0() == 0 {
			if index == 1 {
				copyGameSettingsRecord_4165F0(1, 0)
			}
			if noxflags.HasGame(noxflags.GameModeChat) {
				if legacyWords.clientNameChangeNoticePending_6F9854 != 0 {
					player := LocalClientPlayer_853BB0()
					var text [128]uint16
					formatWideStringArgs(text[:], loadLocalizedString("NameChange", clientDecodeStringsFile), &player.NameFinal[0], nil)
					printCenteredText445490(&text[0])
					legacyWords.clientNameChangeNoticePending_6F9854 = 0
				}
				if Get_nox_server_sanctuaryHelp_54276() != 0 {
					showClientGameHelp()
				}
			}
		}
		Nox_xxx_cliSetSettingsAcquired_4169D0(1)
	}
	refreshServerOptionsFromLive_459C30()
}

func clientSettingsPacket(op netmsg.Op, data []byte) (int, bool) {
	switch op {
	case netmsg.MSG_GAME_SETTINGS:
		if len(data) >= 20 {
			clientGameSettingsPacket(data)
			return 20, true
		}
	case netmsg.MSG_GAME_SETTINGS_2:
		if len(data) >= 49 {
			clientGameSettings2Packet(data)
			return 49, true
		}
	case netmsg.MSG_UPDATE_GUI_GAME_SETTINGS:
		if len(data) >= 60 {
			clientGUISettingsPacket(data)
			return 60, true
		}
	default:
		return 0, false
	}
	return -1, true
}

func refreshClientOptionRoster() {
	if serverWindows.players != nil {
		refreshServerRoster_456500()
	}
}

func applyServerSpellMask(mask unsafe.Pointer) int32 {
	spells := &GetServer().S().Spells
	var result bool
	for index := int32(1); index < 137; index++ {
		result = spells.Enable(spell.ID(index), serverSpellFilterHas(mask, index))
	}
	return int32(bool2int(result))
}
