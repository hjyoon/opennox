package legacy

import "github.com/opennox/opennox/v1/server"

func encodeLiveMatchTimerStatus_4D8F50(enabled int32) [server.MatchTimerStatusPacketSize]byte {
	return encodeMatchTimerStatusInWorld_4D8F50(activeGameSettingsWorld(), gameFrame, enabled)
}

func encodeMatchTimerStatusInWorld_4D8F50(world *server.Server, frame func() uint32, enabled int32) [server.MatchTimerStatusPacketSize]byte {
	remainingMillis := MatchTimerRemainingMillisInWorld_40A230(world)
	return server.EncodeMatchTimerStatus_4D8F50(enabled, remainingMillis, frame())
}

func sendMatchTimerStatusInWorld_4D8F50(world *server.Server, frame func() uint32, recipient, enabled int32) int32 {
	packet := encodeMatchTimerStatusInWorld_4D8F50(world, frame, enabled)
	if world == nil {
		world = GetServer().S()
	}
	return int32(world.QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], nil, 1))
}
