package legacy

import "encoding/binary"

func timerStatusPacket4D8F50(status int32) [13]byte {
	packet := [13]byte{0xd3}
	binary.LittleEndian.PutUint32(packet[1:5], uint32(status))
	binary.LittleEndian.PutUint32(packet[5:9], uint32(matchTimerRemainingMillisNative_40A230()))
	binary.LittleEndian.PutUint32(packet[9:13], gameFrame())
	return packet
}

func timerNativeNotify40A1F0(recipient, active int32) int32 {
	packet := timerStatusPacket4D8F50(active)
	return int32(GetServer().S().QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], nil, 1))
}
