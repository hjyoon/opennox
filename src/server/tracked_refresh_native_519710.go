package server

// TrackedRefreshRuntime519710 binds the minimap count at 00417270 and the
// live server frame at GAME.EXE 0084EA04.
type TrackedRefreshRuntime519710 struct {
	MinimapCount func(recipientIndex int32) int32
	ServerFrame  func() uint32
}

const trackedRefreshCycleFrames = 60 // 00519734 and 00519746 use this bound and numerator.

// TrackedRefreshDue519710 preserves the signed quotient and unsigned elapsed
// comparison. The ordinary scalar adapter also accepts native int counts.
func TrackedRefreshDue519710(serverFrame, lastRefreshFrame uint32, trackedObjectCount int) bool {
	if trackedObjectCount == 0 {
		return false
	}
	return trackedObjectCount > trackedRefreshCycleFrames ||
		serverFrame-lastRefreshFrame > uint32(trackedRefreshCycleFrames/trackedObjectCount)
}

// TrackedRefreshNative519710 reads the player index, minimap count, last
// refresh and current frame in the order at PE32 file offset 0x119710.
func TrackedRefreshNative519710(recipientUpdate *PlayerUpdateData, runtime TrackedRefreshRuntime519710) int32 {
	trackedObjectCount := runtime.MinimapCount(int32(recipientUpdate.Player.PlayerInd))
	if trackedObjectCount == 0 {
		return 0
	}
	if trackedObjectCount > trackedRefreshCycleFrames {
		return 1
	}
	lastRefreshFrame := recipientUpdate.LastTrackedObjectRefreshFrame
	serverFrame := runtime.ServerFrame()
	if TrackedRefreshDue519710(serverFrame, lastRefreshFrame, int(trackedObjectCount)) {
		return 1
	}
	return 0
}
