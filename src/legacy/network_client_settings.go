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

var standaloneClientGameSettings server.ClientGameSettingsState

func clientGameSettingsState(world *server.Server) *server.ClientGameSettingsState {
	if world == nil {
		return &standaloneClientGameSettings
	}
	return &world.ClientSettings
}

// ClientGameSettingsAcquired_4169C0 returns the original settings-acquired DWORD.
func ClientGameSettingsAcquired_4169C0() uint32 {
	return clientGameSettingsState(activeGameSettingsWorld()).Acquired_62F18C
}

// SetClientGameSettingsAcquired_4169D0 stores and returns the entire DWORD.
func SetClientGameSettingsAcquired_4169D0(value uint32) uint32 {
	clientGameSettingsState(activeGameSettingsWorld()).Acquired_62F18C = value
	return value
}

func clientDecodeLocalizedText_40F1D0(key string) *uint16 {
	return loadOriginalLocalizedString_40F1D0(key, clientDecodeStringsFile)
}

func clientSettingsRecordBytes(world *server.Server, index byte) []byte {
	if index == server.GameSettingsLiveRecordIndex || index == server.GameSettingsOptionsRecordIndex {
		p := gameSettingsRecordInWorld_416590(world, int32(index))
		return unsafe.Slice((*byte)(p), server.SettingsRecordSizePE32)
	}
	return memmap.Slice(0x5D4594, gameSettingsRecordOffset_416590(int32(index)))[:server.SettingsRecordSizePE32]
}

func hasOwnedClientGameSettings(world *server.Server) bool {
	return world != nil && world.PackedGameSettings_62F048() != nil
}

func canApplyRemoteGameSettings(world *server.Server, active bool) bool {
	if active {
		return !noxflags.HasGame(noxflags.GameHost)
	}
	return hasOwnedClientGameSettings(world) && !world.GameFlags.Flags_5D53A4.Has(noxflags.GameHost) && !world.NetStr.IsListening()
}

// ReceiveGameSettingsInWorld_48F297 checks the frame before applying the
// receiving world's game settings. GAME.EXE PE32 0x8F297.
func ReceiveGameSettingsInWorld_48F297(world *server.Server, data []byte) int {
	if len(data) < server.GameSettingsPacketSize {
		return -1
	}
	active := world == activeGameSettingsWorld()
	clientGameSettingsState(world).Changed_6F9814 = 0
	serverFrame := binary.LittleEndian.Uint32(data[server.GameSettingsFrameOffset:])
	lastFrame := gameSettingsFrameWord_5D534C(world)
	if *lastFrame < serverFrame {
		*lastFrame = serverFrame
		if canApplyRemoteGameSettings(world, active) {
			applyGameSettings_48F2B7(world, active, data)
		}
	}
	return server.GameSettingsPacketSize
}

func applyGameSettings_48F2B7(world *server.Server, active bool, data []byte) {
	gameFlags := noxflags.GameFlag(binary.LittleEndian.Uint32(data[server.GameSettingsGameFlagsOffset:]))
	playerLimit := int32(data[server.GameSettingsPlayerLimitOffset])
	var hadCTF, hadQuest bool
	if active {
		hadCTF = noxflags.HasGame(noxflags.GameModeCTF)
		hadQuest = noxflags.HasGame(noxflags.GameModeQuest)
		noxflags.UnsetGame(noxflags.GameServerSettings)
		noxflags.SetGame(gameFlags)
	} else {
		dirty := serverRuleDirtyWordInWorld_5D5360(world)
		world.GameFlags.Unset_40A540(noxflags.GameServerSettings, dirty)
		world.GameFlags.Set_40A4D0(gameFlags, dirty)
	}
	replaceServerRuleFlagsInWorld_409E40(world, int32(binary.LittleEndian.Uint32(data[server.GameSettingsRuleFlagsOffset:])))
	SetClientProtocolVersionInWorld_409AE0(world, binary.LittleEndian.Uint32(data[server.GameSettingsProtocolVersionOffset:]))
	setServerPlayerLimitInWorld_409F80(world, playerLimit)

	settings := GameSettingsRecordInWorld_416590(world, server.GameSettingsLiveRecordIndex)
	scoreLimit := uint16(data[server.GameSettingsScoreLimitOffset])
	timeLimit := data[server.GameSettingsTimeLimitOffset]
	if settings.TimeLimitMinutes != timeLimit || settings.ScoreLimit != scoreLimit {
		clientGameSettingsState(world).Changed_6F9814 = 1
	}
	settings.ScoreLimit = scoreLimit
	settings.TimeLimitMinutes = timeLimit
	if !gameFlags.Has(noxflags.GameModeChat) {
		settings.GameFlags = uint16(gameFlags)
		if active {
			settings.SetMapName(CurrentMapName_409B40())
		} else {
			settings.SetMapName(SelectedMapNameInWorld_409B40(world))
		}
	}
	if !active {
		return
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
	active := world == activeGameSettingsWorld()
	if !canApplyRemoteGameSettings(world, active) {
		return
	}
	state := clientGameSettingsState(world)
	wireSpells := data[server.GameSettingsDetailsSpellMaskOffset:server.GameSettingsDetailsWeaponMaskOffset]
	var mask server.SpellAllowanceMask
	for i := range mask.Words {
		mask.Words[i] = binary.LittleEndian.Uint32(wireSpells[i*4:])
	}
	settings := clientSettingsRecordBytes(world, server.GameSettingsLiveRecordIndex)
	wireName := data[server.GameSettingsDetailsNameOffset : server.GameSettingsDetailsNameOffset+server.SettingsServerNameSize]
	if end := bytes.IndexByte(wireName, 0); end >= 0 {
		wireName = wireName[:end]
	}
	serverName := settings[server.SettingsMapNameSize:server.SettingsSpellMaskOffset]
	clear(serverName)
	copy(serverName, wireName)

	previousSettings := state.PreviousRules_6F97D8[:]
	wireMasks := data[server.GameSettingsDetailsSpellMaskOffset:server.GameSettingsDetailsRemainingMillisOffset]
	if !bytes.Equal(previousSettings[server.SettingsSpellMaskOffset:server.SettingsModeFlagsOffset], wireMasks) {
		state.Changed_6F9814 = 1
	}
	copy(settings[server.SettingsSpellMaskOffset:server.SettingsWeaponMaskOffset], wireSpells)
	if world != nil {
		world.Spells.ApplyAllowanceMask_4540E0(&mask)
	}
	copy(settings[server.SettingsWeaponMaskOffset:server.SettingsModeFlagsOffset],
		data[server.GameSettingsDetailsWeaponMaskOffset:server.GameSettingsDetailsRemainingMillisOffset])
	if remainingMillis := binary.LittleEndian.Uint32(data[server.GameSettingsDetailsRemainingMillisOffset:]); remainingMillis != 0 {
		setMatchTimerEnabledInWorld_40A1F0(world, active, 1)
		setMatchTimerDeadlineFromRemainingMillisInWorld_40A310(world, int32(remainingMillis))
	} else {
		setMatchTimerEnabledInWorld_40A1F0(world, active, 0)
	}
	copy(previousSettings, settings)
	if active && Nox_client_isConnected() && state.Changed_6F9814 != 0 {
		printOriginalLocalizedCenterMessage_445490("OptionsChanged", clientDecodeStringsFile)
		Nox_xxx_clientPlaySoundSpecial_452D80(310, 100)
	}
}

// receiveServerGUISettings_48F576 handles the GUI record at PE32 file offset 0x8F576.
func receiveServerGUISettings_48F576(world *server.Server, data []byte) {
	recordIndex := data[server.ServerGUISettingsIndexOffset]
	active := world == activeGameSettingsWorld()
	if !active && (!hasOwnedClientGameSettings(world) || recordIndex > server.GameSettingsOptionsRecordIndex) {
		return
	}
	state := clientGameSettingsState(world)
	settings := clientSettingsRecordBytes(world, recordIndex)
	previousModeFlags := settings[server.SettingsModeFlagsOffset]
	wireSettings := data[server.ServerGUISettingsRecordOffset:server.ServerGUISettingsPacketSize]
	copy(settings, wireSettings)
	if active && (previousModeFlags^wireSettings[server.SettingsModeFlagsOffset])&byte(noxflags.GameModeCTF) != 0 {
		refreshClientOptionRoster()
	}
	if state.Acquired_62F18C == 0 {
		if !active || ServerOptionsOpen_459DA0() == 0 {
			if recordIndex == server.GameSettingsOptionsRecordIndex {
				copyGameSettingsRecordInWorld_4165F0(world, server.GameSettingsOptionsRecordIndex, server.GameSettingsLiveRecordIndex)
			}
			if active && noxflags.HasGame(noxflags.GameModeChat) {
				if state.NameNoticePending_6F9854 != 0 {
					player := LocalClientPlayer_853BB0()
					var text [128]uint16
					format := GetServer().S().OriginalLocalizedText_40F1D0("NameChange", clientDecodeStringsFile)
					FormatWideStringNotice_40202F(text[:], format, player.NameFinal[:])
					printCenteredText445490(&text[0])
					state.NameNoticePending_6F9854 = 0
				}
				if Get_nox_server_sanctuaryHelp_54276() != 0 {
					showClientGameHelp()
				}
			}
		}
		state.Acquired_62F18C = 1
	}
	if active {
		refreshServerOptionsFromRecord_459C30()
	}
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
			receiveServerGUISettings_48F576(world, data)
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
