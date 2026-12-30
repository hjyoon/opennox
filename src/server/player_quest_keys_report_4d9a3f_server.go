package server

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

const (
	questReportSilverKeyTypeOffset_7504F8 = 0x7504F8 - 0x5D4594 // GAME.EXE 004D9A5A stores the SilverKey index.
	questReportGoldKeyTypeOffset_7504FC   = 0x7504FC - 0x5D4594 // GAME.EXE 004D9ADC stores the GoldKey index.
)

// PlayerQuestKeysReport4D9A3F binds the key report loops at PE32 offset 0xD9A3F.
// The caller retains the single Quest admission before the extra-life loop;
// do not recheck game flags here after a life/key report callback.
func (s *Server) PlayerQuestKeysReport4D9A3F(unit *Object, update *PlayerUpdateData) {
	typeCacheOffsets := [...]uintptr{questReportSilverKeyTypeOffset_7504F8, questReportGoldKeyTypeOffset_7504FC}
	keyTypeNames := [...]string{"SilverKey", "GoldKey"}
	playerQuestKeysReport4D9A3F(unit, update, playerQuestKeysReportHooks4D9A3F[*Object, *PlayerUpdateData, *Player]{
		loadCachedType: func(kind int) uint32 {
			return *memmap.PtrUint32(0x5D4594, typeCacheOffsets[kind])
		},
		lookupType: func(kind int) uint32 {
			return uint32(s.Types.IndByID(keyTypeNames[kind]))
		},
		storeCachedType: func(kind int, value uint32) {
			*memmap.PtrUint32(0x5D4594, typeCacheOffsets[kind]) = value
		},
		playerByIndex: func(index int32) *Player { return s.Players.ByInd(ntype.PlayerInd(index)) },
		firstItem:     func(unit *Object) *Object { return unit.InvFirstItem },
		nextItem:      func(item *Object) *Object { return item.InvNextItem },
		typeInd:       func(item *Object) uint16 { return uint16(item.TypeInd) },
		marker: func(update *PlayerUpdateData, kind int, index int32) uint8 {
			if kind == 0 {
				return update.ReportedQuestSilverKey[index]
			}
			return update.ReportedQuestGoldKey[index]
		},
		storeMarker: func(update *PlayerUpdateData, kind int, index int32, value uint8) {
			if kind == 0 {
				update.ReportedQuestSilverKey[index] = value
			} else {
				update.ReportedQuestGoldKey[index] = value
			}
		},
		report: s.QuestKeyReport4D9DF0,
	})
}

// QuestKeyReport4D9DF0 selects the reliable five-byte report for the key.
func (s *Server) QuestKeyReport4D9DF0(recipient int32, unit *Object, kind int, presence uint8) int32 {
	if kind == 1 {
		return s.ReportQuestGoldKey_4D9E30(recipient, unit, presence)
	}
	return s.reportQuestKey(recipient, unit, byte(22+kind), presence)
}

func (s *Server) ReportQuestGoldKey_4D9E30(recipient int32, unit *Object, presence uint8) int32 {
	return s.reportQuestKey(recipient, unit, 23, presence)
}

func (s *Server) reportQuestKey(recipient int32, unit *Object, messageType, presence uint8) int32 {
	code := uint16(unit.NetCode) // The original reads the low WORD at +36.
	packet := [5]byte{0xf0, messageType, presence}
	binary.LittleEndian.PutUint16(packet[3:], code)
	return int32(s.QueueUnsequencedImportantPacket_4E5420(int(recipient), packet[:], nil, 1))
}
