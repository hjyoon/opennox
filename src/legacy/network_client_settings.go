package legacy

import (
	"bytes"
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const clientDecodeStringsFile = `C:\NoxPost\src\Client\Network\cdecode.c`

var (
	clientGameSettingsAcquired_62F18C uint32
	// GAME.EXE 0048F528 copies only the 58-byte settings record.
	clientPreviousGameSettings_6F97D8 [server.SettingsRecordSizePE32]byte
)

// ClientGameSettingsAcquired_4169C0 returns the original settings-acquired DWORD.
func ClientGameSettingsAcquired_4169C0() uint32 {
	return clientGameSettingsAcquired_62F18C
}

// SetClientGameSettingsAcquired_4169D0 stores and returns the entire DWORD.
func SetClientGameSettingsAcquired_4169D0(value uint32) uint32 {
	clientGameSettingsAcquired_62F18C = value
	return value
}

func clientDecodeLocalizedText_40F1D0(key string) *uint16 {
	return loadOriginalLocalizedString_40F1D0(key, clientDecodeStringsFile)
}

func clientSettingsRecordBytes(index byte) []byte {
	if index == server.GameSettingsLiveRecordIndex || index == server.GameSettingsOptionsRecordIndex {
		p := gameSettingsRecordPointer_416590(int32(index))
		return unsafe.Slice((*byte)(p), server.SettingsRecordSizePE32)
	}
	return memmap.Slice(0x5D4594, gameSettingsRecordOffset_416590(int32(index)))[:server.SettingsRecordSizePE32]
}

// ReceiveGameSettingsInWorld_48F297 checks the frame in the receiving world.
// The active game's settings and HUD use the legacy records. GAME.EXE PE32 0x8F297.
func ReceiveGameSettingsInWorld_48F297(world *server.Server, data []byte) int {
	if len(data) < server.GameSettingsPacketSize {
		return -1
	}
	active := world == activeGameSettingsWorld()
	if active {
		legacyWords.clientGameSettingsChanged_6F9814 = 0
	}
	serverFrame := binary.LittleEndian.Uint32(data[server.GameSettingsFrameOffset:])
	lastFrame := gameSettingsFrameWord_5D534C(world)
	if *lastFrame < serverFrame {
		*lastFrame = serverFrame
		if active {
			applyGameSettings_48F2B7(data)
		}
	}
	return server.GameSettingsPacketSize
}

func applyGameSettings_48F2B7(data []byte) {
	hadCTF := noxflags.HasGame(noxflags.GameModeCTF)
	hadQuest := noxflags.HasGame(noxflags.GameModeQuest)
	if noxflags.HasGame(noxflags.GameHost) {
		return
	}
	gameFlags := noxflags.GameFlag(binary.LittleEndian.Uint32(data[server.GameSettingsGameFlagsOffset:]))
	noxflags.UnsetGame(noxflags.GameServerSettings)
	noxflags.SetGame(gameFlags)
	replaceServerRuleFlags_409E40(int32(binary.LittleEndian.Uint32(data[server.GameSettingsRuleFlagsOffset:])))
	Nox_client_setVersion_409AE0(binary.LittleEndian.Uint32(data[server.GameSettingsProtocolVersionOffset:]))
	setServerPlayerLimit_409F80(int32(data[server.GameSettingsPlayerLimitOffset]))

	settings := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsLiveRecordIndex))
	scoreLimit := uint16(data[server.GameSettingsScoreLimitOffset])
	timeLimit := data[server.GameSettingsTimeLimitOffset]
	if settings.TimeLimitMinutes != timeLimit || settings.ScoreLimit != scoreLimit {
		legacyWords.clientGameSettingsChanged_6F9814 = 1
	}
	settings.ScoreLimit = scoreLimit
	settings.TimeLimitMinutes = timeLimit
	if !gameFlags.Has(noxflags.GameModeChat) {
		settings.GameFlags = uint16(gameFlags)
		settings.SetMapName(CurrentMapName_409B40())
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
	}
	// GAME.EXE 0048F436 checks the map flag after the optional Quest cleanup.
	if !noxflags.HasGame(noxflags.GameInitialMapLoaded) && GameGetPlayState() == 3 {
		Nox_game_exit_xxx2()
	}
}

// receiveGameSettingsDetails_48F468 handles MSG_GAME_SETTINGS_2 at PE32 file offset 0x8F468.
func receiveGameSettingsDetails_48F468(world *server.Server, data []byte) {
	if noxflags.HasGame(noxflags.GameHost) {
		return
	}
	wireSpells := data[server.GameSettingsDetailsSpellMaskOffset:server.GameSettingsDetailsWeaponMaskOffset]
	var mask server.SpellAllowanceMask
	for i := range mask.Words {
		mask.Words[i] = binary.LittleEndian.Uint32(wireSpells[i*4:])
	}
	if world != activeGameSettingsWorld() {
		if world != nil {
			world.Spells.ApplyAllowanceMask(&mask)
		}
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

	previousSettings := clientPreviousGameSettings_6F97D8[:]
	wireMasks := data[server.GameSettingsDetailsSpellMaskOffset:server.GameSettingsDetailsRemainingMillisOffset]
	if !bytes.Equal(previousSettings[server.SettingsSpellMaskOffset:server.SettingsModeFlagsOffset], wireMasks) {
		legacyWords.clientGameSettingsChanged_6F9814 = 1
	}
	copy(settings[server.SettingsSpellMaskOffset:server.SettingsWeaponMaskOffset], wireSpells)
	if world != nil {
		world.Spells.ApplyAllowanceMask(&mask)
	}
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
		printOriginalLocalizedCenterMessage_445490("OptionsChanged", clientDecodeStringsFile)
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
	if ClientGameSettingsAcquired_4169C0() == 0 {
		if ServerOptionsOpen_459DA0() == 0 {
			if recordIndex == server.GameSettingsOptionsRecordIndex {
				copyGameSettingsRecord_4165F0(server.GameSettingsOptionsRecordIndex, server.GameSettingsLiveRecordIndex)
			}
			if noxflags.HasGame(noxflags.GameModeChat) {
				if legacyWords.clientNameChangeNoticePending_6F9854 != 0 {
					player := LocalClientPlayer_853BB0()
					var text [128]uint16
					format := GetServer().S().OriginalLocalizedText_40F1D0("NameChange", clientDecodeStringsFile)
					FormatWideStringNotice_40202F(text[:], format, player.NameFinal[:])
					printCenteredText445490(&text[0])
					legacyWords.clientNameChangeNoticePending_6F9854 = 0
				}
				if Get_nox_server_sanctuaryHelp_54276() != 0 {
					showClientGameHelp()
				}
			}
		}
		SetClientGameSettingsAcquired_4169D0(1)
	}
	refreshServerOptionsFromRecord_459C30()
}

func dispatchClientSettingsPacket(op netmsg.Op, data []byte) (int, bool) {
	return DispatchClientSettingsPacketInWorld_48EA70(activeGameSettingsWorld(), op, data)
}

// DispatchClientSettingsPacketInWorld_48EA70 routes the game settings packets
// to their receiving world. The settings window belongs to the active world.
func DispatchClientSettingsPacketInWorld_48EA70(world *server.Server, op netmsg.Op, data []byte) (int, bool) {
	switch op {
	case netmsg.MSG_GAME_SETTINGS:
		return ReceiveGameSettingsInWorld_48F297(world, data), true
	case netmsg.MSG_GAME_SETTINGS_2:
		if len(data) >= server.GameSettingsDetailsPacketSize {
			receiveGameSettingsDetails_48F468(world, data)
			return server.GameSettingsDetailsPacketSize, true
		}
	case netmsg.MSG_UPDATE_GUI_GAME_SETTINGS:
		if len(data) >= server.ServerGUISettingsPacketSize {
			if world == activeGameSettingsWorld() {
				receiveServerGUISettings_48F576(data)
			}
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
