package server

import (
	"encoding/binary"
	"math"
)

// PlayerArmorReport4D992A restores the armor-delta slice of 004D9900.
// FCOMP's C3 test skips both equal and unordered values, not only equal bits.
// The packet keeps the pre-call binary32 bits; acknowledgement reloads the
// current bits through the entry-cached update pointer even if the send fails.
func (s *Server) PlayerArmorReport4D992A(playerUpdate *PlayerUpdateData) {
	absorptionBits := playerUpdate.ArmorAbsorptionBits
	current, lastReported := math.Float32frombits(absorptionBits), math.Float32frombits(playerUpdate.ReportedArmorAbsorptionBits)
	if current == lastReported || math.IsNaN(float64(current)) || math.IsNaN(float64(lastReported)) {
		return
	}
	packet := BuildArmorValueReport4D8A30(absorptionBits)
	s.QueueUnsequencedImportantPacket_4E5420(int(playerUpdate.Player.PlayerInd), packet[:], nil, 1)
	playerUpdate.ReportedArmorAbsorptionBits = playerUpdate.ArmorAbsorptionBits
}

func BuildArmorValueReport4D8A30(absorptionBits uint32) [5]byte {
	packet := [5]byte{73}
	binary.LittleEndian.PutUint32(packet[1:], absorptionBits)
	return packet
}
