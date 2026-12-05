package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
)

// MSG_INFORM subtypes in the GAME.EXE 004C9BF0 dispatch table at 004CA4D8.
const (
	InformSpellResult      = 0x00 // 004C9D34.
	InformSpellCastSuccess = 0x01 // 004C9E07.
	InformAbilityResult    = 0x02 // 004C9D4E.
	InformPlayerTimeout    = 0x03 // 004C9EA7.
	InformFlagRetrieved    = 0x04 // 004C9F00.
	InformFlagCaptured     = 0x05 // 004C9F98.
	InformFlagPickedUp     = 0x06 // 004CA00D.
	InformFlagDropped      = 0x07 // 004CA082.
	InformFlagRespawned    = 0x08 // 004C9F40.
	InformFlagBallGoal     = 0x09 // 004CA386.
	InformCrownPickedUp    = 0x0A // 004CA2CE.
	InformCrownDropped     = 0x0B // 004CA216.
	InformObservationMode  = 0x0C // 004C9E50.
	InformPlayerCondition  = 0x0D // 004C9C16.
	InformPlayerDeath      = 0x0E // 004C9D1D.
	InformSign             = 0x0F // 004CA42F.
	InformWrongTeam        = 0x10 // 004C9DBE.
	InformClassChanged     = 0x11 // 004C9CD1.
	InformPlayerExited     = 0x12 // 004CA0F3.
	InformPlayerExitedWarp = 0x13 // 004CA14C.
	InformSecretFound      = 0x14 // 004C9D68.
	InformQuestStage       = 0x15 // 004CA1A1.
)

const (
	InformSubtypeOffset     = 1  // GAME.EXE 004DA205 and 004C9C03.
	InformFirstValueOffset  = 2  // GAME.EXE 004DA1B3 writes the first 32-bit value.
	InformSecondValueOffset = 6  // GAME.EXE 004CA386 reads the goal team's ID.
	InformSingleValueSize   = 6  // GAME.EXE 004DA1D0.
	InformTwoValueSize      = 10 // GAME.EXE 004DA21B.
	InformDeathSize         = 11 // GAME.EXE 004DA264.
	InformSignSpeakerOffset = 2  // GAME.EXE 004CA44C selects the "SignSays" prefix.
	InformSignKeyOffset     = 3  // GAME.EXE 004CA430 reads the NUL-terminated string key.
)

// EncodeInformSingleValue packs the 004DA1A4 MSG_INFORM branch.
func EncodeInformSingleValue(subtype uint8, value uint32) [InformSingleValueSize]byte {
	packet := [InformSingleValueSize]byte{byte(netmsg.MSG_INFORM), subtype}
	binary.LittleEndian.PutUint32(packet[InformFirstValueOffset:], value)
	return packet
}

// EncodeInformTwoValues packs the 004DA1FE MSG_INFORM branch. The second
// value contains a flag material index or a team ID, depending on subtype.
func EncodeInformTwoValues(subtype uint8, firstValue, secondValue uint32) [InformTwoValueSize]byte {
	packet := [InformTwoValueSize]byte{byte(netmsg.MSG_INFORM), subtype}
	binary.LittleEndian.PutUint32(packet[InformFirstValueOffset:], firstValue)
	binary.LittleEndian.PutUint32(packet[InformSecondValueOffset:], secondValue)
	return packet
}

// BroadcastInformPacket_4DA180 visits player units in the original iterator order.
func (s *Server) BroadcastInformPacket_4DA180(packet []byte) {
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		player := (*PlayerUpdateData)(unit.UpdateData).Player
		s.NetList.AddToMsgListCli(ntype.PlayerInd(player.PlayerInd), netlist.Kind1, packet)
	}
}

func (s *Server) broadcastInformTwoValues_4DA1FE(subtype uint8, firstValue, secondValue uint32) {
	packet := EncodeInformTwoValues(subtype, firstValue, secondValue)
	s.BroadcastInformPacket_4DA180(packet[:])
}
