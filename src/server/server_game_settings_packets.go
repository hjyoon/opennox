package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// GAME.EXE 004DEF00 (PE32 file offset 0xDEF00) broadcasts the primary and
// details packets. The join sequence builds the same fields at 004DDBCD
// and 004DDC3E (PE32 file offsets 0xDDBCD and 0xDDC3E).
const (
	GameSettingsFrameOffset           = 0x01 // 004DEF19
	GameSettingsProtocolVersionOffset = 0x05 // 004DEF34
	GameSettingsGameFlagsOffset       = 0x09 // 004DEF27
	GameSettingsRuleFlagsOffset       = 0x0D // 004DEF30
	GameSettingsPlayerLimitOffset     = 0x11 // 004DEF43
	GameSettingsScoreLimitOffset      = 0x12 // 004DEF53
	GameSettingsTimeLimitOffset       = 0x13 // 004DEF64
	GameSettingsPacketSize            = 20

	GameSettingsDetailsNameOffset            = 0x01 // 004DEF79
	GameSettingsDetailsSpellMaskOffset       = 0x11 // 004DEF9D
	GameSettingsDetailsWeaponMaskOffset      = 0x25 // 004DEFA6
	GameSettingsDetailsArmorMaskOffset       = 0x29 // 004DEFAD
	GameSettingsDetailsRemainingMillisOffset = 0x2D // 004DEFD9
	GameSettingsDetailsPacketSize            = 49
)

// GAME.EXE 004DD9B0 (PE32 file offset 0xDD9B0) sends the record index and its
// 58-byte payload. 004DD9CF and 004DD9E1 copy 14 DWORDs and one word.
const (
	ServerGUISettingsIndexOffset  = 0x01
	ServerGUISettingsRecordOffset = 0x02
	ServerGUISettingsPacketSize   = ServerGUISettingsRecordOffset + SettingsRecordSizePE32
)

func GameSettingsPacket(frame, version, gameFlags, ruleFlags uint32, playerLimit, scoreLimit, timeLimit byte) [GameSettingsPacketSize]byte {
	packet := [GameSettingsPacketSize]byte{byte(netmsg.MSG_GAME_SETTINGS)}
	binary.LittleEndian.PutUint32(packet[GameSettingsFrameOffset:], frame)
	binary.LittleEndian.PutUint32(packet[GameSettingsProtocolVersionOffset:], version)
	binary.LittleEndian.PutUint32(packet[GameSettingsGameFlagsOffset:], gameFlags&uint32(noxflags.GameServerSettings))
	binary.LittleEndian.PutUint32(packet[GameSettingsRuleFlagsOffset:], ruleFlags)
	packet[GameSettingsPlayerLimitOffset] = playerLimit
	packet[GameSettingsScoreLimitOffset] = scoreLimit
	packet[GameSettingsTimeLimitOffset] = timeLimit
	return packet
}

func GameSettingsDetailsPacket(serverName string, settings *GameSettingsRecord) [GameSettingsDetailsPacketSize]byte {
	packet := [GameSettingsDetailsPacketSize]byte{byte(netmsg.MSG_GAME_SETTINGS_2)}
	copy(packet[GameSettingsDetailsNameOffset:GameSettingsDetailsNameOffset+SettingsServerNameSize], serverName)
	spellMask := settings.AllowedSpellMask.LittleEndianBytes()
	copy(packet[GameSettingsDetailsSpellMaskOffset:GameSettingsDetailsWeaponMaskOffset], spellMask[:])
	copy(packet[GameSettingsDetailsWeaponMaskOffset:GameSettingsDetailsArmorMaskOffset], settings.AllowedWeaponMask[:])
	binary.LittleEndian.PutUint32(packet[GameSettingsDetailsArmorMaskOffset:], settings.AllowedArmorMask)
	return packet
}
