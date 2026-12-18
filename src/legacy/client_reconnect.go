package legacy

import "fmt"

func AttemptWOLReconnect_41E390()       { attemptWOLReconnect_41E390() }
func StartWOLReconnect_41E400()         { startWOLReconnect_41E400() }
func ScheduleWOLReconnectRetry_41E470() { scheduleWOLReconnectRetry_41E470() }

const (
	wolReconnectExpiredOffset_655520 = 0x655520 - 0x5D4594 // GAME.EXE 0041E4B4 stores the expiration word.
	reconnectWindowSeconds           = 3600
	reconnectDelaySeconds            = 120
)

func clearWOLReconnect_41E370() int32 {
	legacyWords.wolReconnectScheduled_655510 = 0
	legacyWords.wolReconnectLoginInProgress_655514 = 0
	legacyWords.wolReconnectAttemptFrame_655518 = 0
	legacyWords.wolReconnectStartedFrame_65551C = 0
	return 0
}

func attemptWOLReconnect_41E390() int32 {
	if gameFrame()-uint32(legacyWords.wolReconnectStartedFrame_65551C) > reconnectWindowSeconds*gameFPS() {
		clearWOLReconnect_41E370()
		SetWOLReconnectExpired_41E4B0(1)
		return 1
	}
	if legacyWords.wolReconnectScheduled_655510 == 0 {
		return 0
	}
	if legacyWords.wolReconnectLoginInProgress_655514 != 0 {
		return int32(legacyWords.wolReconnectLoginInProgress_655514)
	}
	NetworkLogPrint("RECON: Attempting to re-login")
	enableWOLServiceCalls_40E090()
	if restoreWOLSessionRecord_41FDE0() != 1 {
		return scheduleWOLReconnectRetry_41E470()
	}
	legacyWords.wolReconnectLoginInProgress_655514 = 1
	return 1
}

func startWOLReconnect_41E400() {
	if legacyWords.wolReconnectScheduled_655510 == 1 || legacyWords.wolReconnectLoginInProgress_655514 == 1 ||
		legacyWords.wolReconnectAttemptFrame_655518 != 0 || legacyWords.wolReconnectStartedFrame_65551C != 0 {
		return
	}
	NetworkLogPrint(fmt.Sprintf("RECON: Starting reconnection process frame (%d)", int32(gameFrame())))
	delay := reconnectDelaySeconds * gameFPS()
	legacyWords.wolReconnectScheduled_655510 = 1
	legacyWords.wolReconnectLoginInProgress_655514 = 0
	frame := gameFrame()
	legacyWords.wolReconnectStartedFrame_65551C = legacyUint32(frame)
	legacyWords.wolReconnectAttemptFrame_655518 = legacyUint32(frame + delay)
}

func scheduleWOLReconnectRetry_41E470() int32 {
	NetworkLogPrint(fmt.Sprintf("RECON: TryReconnectAgain called on frame (%d)", int32(gameFrame())))
	delay := reconnectDelaySeconds * gameFPS()
	frame := gameFrame()
	legacyWords.wolReconnectLoginInProgress_655514 = 0
	attemptAt := frame + delay
	legacyWords.wolReconnectAttemptFrame_655518 = legacyUint32(attemptAt)
	return int32(attemptAt)
}
