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

// GAME.EXE 0048F528 (PE32 file offset 0x8F528) copies the record to this snapshot.
const clientPreviousGameSettingsOffset_6F97D8 = 0x6F97D8 - 0x5D4594
const clientDecodeStringsFile = `C:\NoxPost\src\Client\Network\cdecode.c`

func clientSettingsRecordBytes(index byte) []byte {
	return unsafe.Slice((*byte)(gameSettingsRecordPointer_416590(int32(index))), server.SettingsRecordSizePE32)
}

// receiveGameSettings_48F297 handles MSG_GAME_SETTINGS at PE32 file offset 0x8F297.
func receiveGameSettings_48F297(data []byte) {
	legacyWords.clientGameSettingsChanged_6F9814 = 0
	serverFrame := binary.LittleEndian.Uint32(data[server.GameSettingsFrameOffset:])
	if uint32(lastGameSettingsFrame_40A350()) >= serverFrame {
		return
	}
	setLastGameSettingsFrame_40A340(int32(serverFrame))
	hadCTF := noxflags.HasGame(noxflags.GameModeCTF)
	hadQuest := noxflags.HasGame(noxflags.GameModeQuest)
	if noxflags.HasGame(noxflags.GameHost) {
		return
	}
	noxflags.UnsetGame(noxflags.GameServerSettings)
	noxflags.SetGame(noxflags.GameFlag(binary.LittleEndian.Uint32(data[server.GameSettingsGameFlagsOffset:])))
	replaceServerRuleFlags_409E40(int32(binary.LittleEndian.Uint32(data[server.GameSettingsRuleFlagsOffset:])))
	Nox_client_setVersion_409AE0(binary.LittleEndian.Uint32(data[server.GameSettingsProtocolVersionOffset:]))
	setServerPlayerLimit_409F80(int32(data[server.GameSettingsPlayerLimitOffset]))

	settings := clientSettingsRecordBytes(server.GameSettingsLiveRecordIndex)
	scoreLimit := uint16(data[server.GameSettingsScoreLimitOffset])
	timeLimit := data[server.GameSettingsTimeLimitOffset]
	if int(int8(settings[server.SettingsTimeLimitOffset])) != int(timeLimit) || binary.LittleEndian.Uint16(settings[server.SettingsScoreLimitOffset:]) != scoreLimit {
		legacyWords.clientGameSettingsChanged_6F9814 = 1
	}
	binary.LittleEndian.PutUint16(settings[server.SettingsScoreLimitOffset:], scoreLimit)
	settings[server.SettingsTimeLimitOffset] = timeLimit
	if data[server.GameSettingsGameFlagsOffset]&byte(noxflags.GameModeChat) == 0 {
		modeFlags := binary.LittleEndian.Uint16(data[server.GameSettingsGameFlagsOffset:])
		binary.LittleEndian.PutUint16(settings[server.SettingsModeFlagsOffset:], modeFlags)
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

// receiveGameSettingsDetails_48F468 handles MSG_GAME_SETTINGS_2 at PE32 file offset 0x8F468.
func receiveGameSettingsDetails_48F468(data []byte) {
	if noxflags.HasGame(noxflags.GameHost) {
		return
	}
	settings := clientSettingsRecordBytes(server.GameSettingsLiveRecordIndex)
	wireName := data[server.GameSettingsDetailsNameOffset : server.GameSettingsDetailsNameOffset+server.SettingsServerNameSize]
	if end := bytes.IndexByte(wireName, 0); end >= 0 {
		wireName = wireName[:end]
	}
	serverName := settings[server.SettingsMapNameSize:server.SettingsSpellMaskOffset]
	clear(serverName)
	copy(serverName, wireName)

	previousSettings := memmap.Slice(0x5D4594, clientPreviousGameSettingsOffset_6F97D8)[:server.SettingsRecordSizePE32]
	wireMasks := data[server.GameSettingsDetailsSpellMaskOffset:server.GameSettingsDetailsRemainingMillisOffset]
	if !bytes.Equal(previousSettings[server.SettingsSpellMaskOffset:server.SettingsModeFlagsOffset], wireMasks) {
		legacyWords.clientGameSettingsChanged_6F9814 = 1
	}
	copy(settings[server.SettingsSpellMaskOffset:server.SettingsWeaponMaskOffset],
		data[server.GameSettingsDetailsSpellMaskOffset:server.GameSettingsDetailsWeaponMaskOffset])
	applyServerSpellMask(unsafe.Pointer(&settings[server.SettingsSpellMaskOffset]))
	copy(settings[server.SettingsWeaponMaskOffset:server.SettingsModeFlagsOffset],
		data[server.GameSettingsDetailsWeaponMaskOffset:server.GameSettingsDetailsRemainingMillisOffset])
	if remainingMillis := binary.LittleEndian.Uint32(data[server.GameSettingsDetailsRemainingMillisOffset:]); remainingMillis != 0 {
		setMatchTimerEnabledNative_40A1F0(1)
		setMatchTimerDeadlineFromRemainingMillisNative_40A310(int32(remainingMillis))
	} else {
		setMatchTimerEnabledNative_40A1F0(0)
	}
	copy(previousSettings, settings)
	if Nox_client_isConnected() && legacyWords.clientGameSettingsChanged_6F9814 != 0 {
		printCenteredText445490(loadLocalizedString("OptionsChanged", clientDecodeStringsFile))
		Nox_xxx_clientPlaySoundSpecial_452D80(310, 100)
	}
}

// receiveServerGUISettings_48F576 handles the GUI record at PE32 file offset 0x8F576.
func receiveServerGUISettings_48F576(data []byte) {
	recordIndex := data[server.ServerGUISettingsIndexOffset]
	settings := clientSettingsRecordBytes(recordIndex)
	previousModeFlags := settings[server.SettingsModeFlagsOffset]
	wireSettings := data[server.ServerGUISettingsRecordOffset:server.ServerGUISettingsPacketSize]
	copy(settings, wireSettings)
	if (previousModeFlags^wireSettings[server.SettingsModeFlagsOffset])&byte(noxflags.GameModeCTF) != 0 {
		refreshClientOptionRoster()
	}
	if clientGameSettingsAcquired_4169C0() == 0 {
		if ServerOptionsOpen_459DA0() == 0 {
			if recordIndex == server.GameSettingsOptionsRecordIndex {
				copyGameSettingsRecord_4165F0(server.GameSettingsOptionsRecordIndex, server.GameSettingsLiveRecordIndex)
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

// dispatchClientSettingsPacket handles the settings cases of GAME.EXE 0048EA70.
func dispatchClientSettingsPacket(op netmsg.Op, data []byte) (int, bool) {
	switch op {
	case netmsg.MSG_GAME_SETTINGS:
		if len(data) >= server.GameSettingsPacketSize {
			receiveGameSettings_48F297(data)
			return server.GameSettingsPacketSize, true
		}
	case netmsg.MSG_GAME_SETTINGS_2:
		if len(data) >= server.GameSettingsDetailsPacketSize {
			receiveGameSettingsDetails_48F468(data)
			return server.GameSettingsDetailsPacketSize, true
		}
	case netmsg.MSG_UPDATE_GUI_GAME_SETTINGS:
		if len(data) >= server.ServerGUISettingsPacketSize {
			receiveServerGUISettings_48F576(data)
			return server.ServerGUISettingsPacketSize, true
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
