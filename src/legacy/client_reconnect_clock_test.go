package legacy

import "testing"

func TestWOLReconnectUsesOnePostLogFrame(t *testing.T) {
	oldFrame, oldFPS, oldLog := gameFrameHook, gameFPSHook, NetworkLogPrint
	oldScheduled, oldLogin := legacyWords.wolReconnectScheduled_655510, legacyWords.wolReconnectLoginInProgress_655514
	oldAttempt, oldStarted := legacyWords.wolReconnectAttemptFrame_655518, legacyWords.wolReconnectStartedFrame_65551C
	t.Cleanup(func() {
		gameFrameHook, gameFPSHook, NetworkLogPrint = oldFrame, oldFPS, oldLog
		legacyWords.wolReconnectScheduled_655510, legacyWords.wolReconnectLoginInProgress_655514 = oldScheduled, oldLogin
		legacyWords.wolReconnectAttemptFrame_655518, legacyWords.wolReconnectStartedFrame_65551C = oldAttempt, oldStarted
	})

	for _, retry := range []bool{false, true} {
		clearWOLReconnect_41E370()
		postLogFrame := uint32(0xfffffffe)
		frame, fpsReads := uint32(0xfffffff8), 0
		gameFrameHook = func() uint32 {
			sample := frame
			frame++
			return sample
		}
		gameFPSHook = func() uint32 {
			fpsReads++
			return 60
		}
		NetworkLogPrint = func(string) { frame = postLogFrame }
		want := postLogFrame + reconnectDelaySeconds*60
		if retry {
			if got := uint32(scheduleWOLReconnectRetry_41E470()); got != want {
				t.Fatalf("retry returned deadline %d, want %d", got, want)
			}
		} else {
			startWOLReconnect_41E400()
			if got := uint32(legacyWords.wolReconnectStartedFrame_65551C); got != postLogFrame {
				t.Fatalf("start frame %d, want %d", got, postLogFrame)
			}
		}
		if got := uint32(legacyWords.wolReconnectAttemptFrame_655518); got != want || fpsReads != 1 || frame != postLogFrame+1 {
			t.Fatalf("retry=%t deadline=%d, FPS reads=%d, next frame=%d", retry, got, fpsReads, frame)
		}
	}
}
