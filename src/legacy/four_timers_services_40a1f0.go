package legacy

import "github.com/opennox/opennox/v1/server"

func encodeLiveMatchTimerStatus_4D8F50(enabled int32) [server.MatchTimerStatusPacketSize]byte {
	remainingMillis := matchTimerRemainingMillisNative_40A230()
	return server.EncodeMatchTimerStatus_4D8F50(enabled, remainingMillis, gameFrame())
}

func sendMatchTimerStatus_4D8F50(recipient, enabled int32) int32 {
	packet := encodeLiveMatchTimerStatus_4D8F50(enabled)
	return int32(GetServer().S().QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], nil, 1))
}
