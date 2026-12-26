package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
)

// MatchTimerState owns the three DWORDs used by the match countdown.
type MatchTimerState struct {
	Enabled_588234      uint32
	DeadlineLow_5D5320  uint32
	DeadlineHigh_5D5324 uint32
}

func (t *MatchTimerState) DeadlineMillis() uint64 {
	return uint64(t.DeadlineHigh_5D5324)<<32 | uint64(t.DeadlineLow_5D5320)
}

func (t *MatchTimerState) SetDeadlineMillis(deadline uint64) {
	t.DeadlineLow_5D5320 = uint32(deadline)
	t.DeadlineHigh_5D5324 = uint32(deadline >> 32)
}

const (
	MatchTimerStatusPacketSize            = 13   // GAME.EXE 004D8F7B.
	MatchTimerStatusEnabledOffset         = 0x01 // 004D8F5C stores the enabled DWORD.
	MatchTimerStatusRemainingMillisOffset = 0x05 // 004D8F6D stores the signed result of 0040A230.
	MatchTimerStatusServerFrameOffset     = 0x09 // 004D8F7F stores the frame sampled at 004D8F65.
)

// EncodeMatchTimerStatus_4D8F50 writes MSG_TIMER_STATUS at PE32 file offset 0xD8F50.
func EncodeMatchTimerStatus_4D8F50(enabled int32, remainingMillis int32, serverFrame uint32) [MatchTimerStatusPacketSize]byte {
	packet := [MatchTimerStatusPacketSize]byte{byte(netmsg.MSG_TIMER_STATUS)}
	binary.LittleEndian.PutUint32(packet[MatchTimerStatusEnabledOffset:], uint32(enabled))
	binary.LittleEndian.PutUint32(packet[MatchTimerStatusRemainingMillisOffset:], uint32(remainingMillis))
	binary.LittleEndian.PutUint32(packet[MatchTimerStatusServerFrameOffset:], serverFrame)
	return packet
}
