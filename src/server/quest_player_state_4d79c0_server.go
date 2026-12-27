package server

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/ntype"
)

const questPlayerStateSlots4D79C0 = 32

// QuestPlayerStateRuntime4D79C0 supplies the timestamp storage and legacy
// integration calls that are still owned by the Quest runtime. Object and
// update-data pointers remain native-width throughout the restored routines.
type QuestPlayerStateRuntime4D79C0 struct {
	LoadTimestamp  func(index int) uint32
	StoreTimestamp func(index int, value uint32)
	Notify         func(recipient int, unit *Object) int
	Reset          func(unit *Object)
}

func (update *PlayerUpdateData) clearQuestPeerReports(recipientIndex int) {
	update.ReportedQuestExtraLives[recipientIndex] = 0
	update.QuestPeerResetWords[recipientIndex] = 0
	update.ReportedQuestSilverKey[recipientIndex] = 0
	update.ReportedQuestGoldKey[recipientIndex] = 0
}

// ClearQuestPeerReports_4DE965 clears a departed recipient's report slots
// in each remaining player at GAME.EXE PE32 file offset 0xDE965.
func (s *Server) ClearQuestPeerReports_4DE965(recipientIndex int) {
	for peerUnit := s.Players.FirstUnit(); peerUnit != nil; peerUnit = s.questNextPlayerUnit4DA7F0(peerUnit) {
		peerUpdate := (*PlayerUpdateData)(peerUnit.UpdateData)
		peerUpdate.clearQuestPeerReports(recipientIndex)
	}
}

// QuestPlayerStateRemove4D79C0 notifies Quest exit and resets the departing
// recipient's report slots at PE32 file offset 0xD79C0. 004D79EC reloads
// the player's slot from the entry update for each remaining peer.
func (s *Server) QuestPlayerStateRemove4D79C0(unit *Object, runtime QuestPlayerStateRuntime4D79C0) int32 {
	departingUpdate := (*PlayerUpdateData)(unit.UpdateData)
	runtime.Notify(255, unit)
	runtime.Reset(unit)

	for peerUnit := s.Players.FirstUnit(); peerUnit != nil; peerUnit = s.questNextPlayerUnit4DA7F0(peerUnit) {
		recipientIndex := int(departingUpdate.Player.PlayerInd)
		peerUpdate := (*PlayerUpdateData)(peerUnit.UpdateData)
		peerUpdate.clearQuestPeerReports(recipientIndex)
	}
	return 0
}

// QuestPlayerStateMark4D7A60 preserves GAME.EXE 004D7A60.
func (s *Server) QuestPlayerStateMark4D7A60(index int, runtime QuestPlayerStateRuntime4D79C0) int32 {
	runtime.StoreTimestamp(index, s.Frame())
	return int32(index)
}

// QuestPlayerStateExpire4D7A80 preserves GAME.EXE 004D7A80. Active Quest
// participants clear their join timestamp immediately; other marked slots
// expire after a strict 30-second unsigned frame interval.
func (s *Server) QuestPlayerStateExpire4D7A80(runtime QuestPlayerStateRuntime4D79C0) int32 {
	for index := 0; index < questPlayerStateSlots4D79C0; index++ {
		player := s.Players.ByIndRaw(ntype.PlayerInd(index))
		if player != nil && player.Active != 0 && player.PlayerUnit != nil && player.QuestParticipation == 1 {
			runtime.StoreTimestamp(index, 0)
			continue
		}

		timestamp := runtime.LoadTimestamp(index)
		// 004D7ACF and 004D7AD7 read the live frame and tick rate for each
		// nonzero timestamp that still needs checking.
		if timestamp == 0 || s.Frame()-timestamp <= 30*s.TickRate() {
			continue
		}
		s.ClearQuestPeerReports_4DE965(index)
		runtime.StoreTimestamp(index, 0)
	}
	return questPlayerStateSlots4D79C0
}

// QuestPlayerStateClear4D7B40 preserves GAME.EXE 004D7B40.
func (s *Server) QuestPlayerStateClear4D7B40(runtime QuestPlayerStateRuntime4D79C0) int32 {
	for index := 0; index < questPlayerStateSlots4D79C0; index++ {
		runtime.StoreTimestamp(index, 0)
	}
	return 0
}

// QuestNotifyPlayer4D9D20 preserves the reliable four-byte Quest player
// notification emitted by GAME.EXE 004D9D20.
func (s *Server) QuestNotifyPlayer4D9D20(recipient int, unit *Object) int {
	var packet [4]byte
	packet[0] = 0xf0
	packet[1] = 0x01
	binary.LittleEndian.PutUint16(packet[2:], uint16(unit.NetCode))
	return s.QueueSequencedImportantPacket_4E5390(recipient, packet[:], nil, 1)
}
