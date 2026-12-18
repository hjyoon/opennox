package discover

import (
	"encoding/binary"

	wire "github.com/opennox/libs/noxnet/discover"
	"github.com/opennox/libs/noxnet/netmsg"
)

const (
	ServerInfoHeaderSize = 3

	serverInfoCurrentPlayersOffset   = 3
	serverInfoMaxPlayersOffset       = 4
	serverInfoWeaponsOffset          = 7
	serverInfoMapNameOffset          = 10
	serverInfoMapNameWidth           = 9
	serverInfoDisplayOffset          = serverInfoMapNameOffset + serverInfoMapNameWidth
	serverInfoAccessOffset           = 20
	serverInfoClosedStatusOffset     = 21
	serverInfoProtocolOffsetInAccess = 3 // Datagram bytes 24–27.
)

// ServerInfoRules describes the settings carried in the generic byte fields
// of the original UDP discovery response.
type ServerInfoRules struct {
	ExperienceLimits  byte
	AllowedWeapons    [4]byte
	ClosedStatus      byte
	ProtocolVersion   uint32
	HighGameFlags     uint16
	AllowedArmor      uint32
	RestrictedPingMin [2]byte
	RestrictedPingMax [2]byte
	PackedMapPosition uint32
	AllowedSpells     [5]uint32
	QuestStage        uint16
}

// SetWireFields_554040 fills the rule fields of the existing wire message.
// GAME.EXE 005540E4–00554185 (PE32 0x1540E4–0x154185).
func (rules ServerInfoRules) SetWireFields_554040(info *wire.MsgServerInfo) {
	info.Unk2[0] = rules.ExperienceLimits & 15
	info.Unk2[1] = rules.ExperienceLimits >> 4
	// The map name starts at the fourth byte of the original weapon DWORD.
	copy(info.Unk2[2:], rules.AllowedWeapons[:3])
	info.Unk19[0] = rules.ClosedStatus
	binary.LittleEndian.PutUint32(info.Unk19[serverInfoProtocolOffsetInAccess:], rules.ProtocolVersion)
	binary.LittleEndian.PutUint16(info.Unk27[:], rules.HighGameFlags)
	binary.LittleEndian.PutUint32(info.Unk29[:], rules.AllowedArmor)
	copy(info.Unk29[4:6], rules.RestrictedPingMin[:])
	copy(info.Unk29[6:8], rules.RestrictedPingMax[:])
	binary.LittleEndian.PutUint32(info.Unk37[:], rules.PackedMapPosition)
	for i, spells := range rules.AllowedSpells {
		binary.LittleEndian.PutUint32(info.Unk45[4*i:], spells)
	}
	binary.LittleEndian.PutUint16(info.Unk65[:], rules.QuestStage)
}

// EncodeServerInfo_554040 writes the original discovery reply. Copy the
// ninth map-name byte because the generic encoder reserves it for a NUL.
func EncodeServerInfo_554040(dst []byte, info *wire.MsgServerInfo) int {
	if info == nil || len(dst) < ServerInfoHeaderSize+info.EncodeSize() {
		return 0
	}
	length, err := info.Encode(dst[ServerInfoHeaderSize:])
	if err != nil {
		return 0
	}
	copy(dst[serverInfoMapNameOffset:serverInfoDisplayOffset], info.MapName)
	if len(info.MapName) == serverInfoMapNameWidth {
		// 00554185 (PE32 0x154185) copies this terminator after the flags.
		dst[serverInfoDisplayOffset] = 0
	}
	dst[0], dst[1], dst[2] = 0, 0, byte(netmsg.MSG_SERVER_INFO)
	return ServerInfoHeaderSize + length
}

// GAME.EXE 00437685–00437752 copies the LAN reply into the room record.
func readServerFilter_437685(info *wire.MsgServerInfo, packet []byte) (ServerFilterInfo, uint32) {
	filter := ServerFilterInfo{
		Status:                 packet[serverInfoAccessOffset] | packet[serverInfoClosedStatusOffset],
		ExperienceLimits:       info.Unk2[0] | info.Unk2[1]<<4,
		Resolution:             info.Status1,
		RestrictedPingMin:      binary.LittleEndian.Uint16(info.Unk29[4:6]),
		RestrictedPingMax:      binary.LittleEndian.Uint16(info.Unk29[6:8]),
		MapX:                   int16(binary.LittleEndian.Uint16(info.Unk37[0:2])),
		MapY:                   int16(binary.LittleEndian.Uint16(info.Unk37[2:4])),
		Flags:                  info.Flags,
		MapName:                info.MapName,
		Spells:                 info.Unk45,
		ScoreLimitOrQuestStage: binary.LittleEndian.Uint16(info.Unk65[:2]),
	}
	// GAME.EXE 00437703 (PE32 0x037703) copies all four bytes,
	// including the first map-name byte.
	copy(filter.Weapons[:], packet[serverInfoWeaponsOffset:serverInfoWeaponsOffset+len(filter.Weapons)])
	copy(filter.Armor[:], info.Unk29[:len(filter.Armor)])
	return filter, binary.LittleEndian.Uint32(info.Unk19[serverInfoProtocolOffsetInAccess:])
}
