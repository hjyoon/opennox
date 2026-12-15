package legacy

import (
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestBriefingPlaybackTimerAcrossClockRollover(t *testing.T) {
	const rollover = uint64(1) << 32
	const minimumDisplayMillis = 15_000
	startTick := memmap.PtrUint64(0x5D4594, BriefingPlaybackStartedAtOffset_69F4D0)
	pageFlags := memmap.PtrUint8(0x5D4594, QuestBriefingPageFlagsOffset_69F96C)
	oldStart, oldClock, oldMinimum := *startTick, PlatformTicks, Nox_client_getBriefDuration
	oldFlags := *pageFlags
	t.Cleanup(func() {
		*startTick, PlatformTicks, Nox_client_getBriefDuration = oldStart, oldClock, oldMinimum
		*pageFlags = oldFlags
	})
	*pageFlags = 0
	var now uint64
	PlatformTicks = func() uint64 { return now }
	Nox_client_getBriefDuration = func() int { return minimumDisplayMillis }
	for _, start := range []uint64{rollover - 10, rollover + 10} {
		now = start
		startBriefingPlaybackTimer_450519()
		if *startTick != start {
			t.Errorf("briefing recorded %d as its start, want %d", *startTick, start)
		}
		for _, elapsed := range []uint64{0, 10, minimumDisplayMillis, minimumDisplayMillis + 1} {
			now = start + elapsed
			if _, got := briefingCompletionPage_44E7D3(); got != (elapsed > minimumDisplayMillis) {
				t.Errorf("briefing started at %d, completion at %d ms = %t", start, elapsed, got)
			}
		}
	}
}

func TestBriefingCompletionUsesLivePageFlags44E800(t *testing.T) {
	startTick := memmap.PtrUint64(0x5D4594, BriefingPlaybackStartedAtOffset_69F4D0)
	pageFlags := memmap.PtrUint8(0x5D4594, QuestBriefingPageFlagsOffset_69F96C)
	pageReady := memmap.PtrUint32(0x5D4594, BriefingReadyToFinishOffset_69F97C)
	stopY := memmap.PtrInt32(0x5D4594, briefingScrollStopYOffset_69F4C4)

	oldStart, oldFlags, oldReady, oldStop := *startTick, *pageFlags, *pageReady, *stopY
	oldState, oldScroll := *briefingStorage, *briefingScrollY_69F4C0()
	oldSaveWindow := legacyWords.briefingSaveWindowOpened_69F4AC
	oldStageSound := legacyAddressableWords.questStageEndSoundPending_69F974
	oldClock, oldTimeout, oldFinish := PlatformTicks, Nox_client_getBriefDuration, FinishBriefingPlayback_450580
	oldDialog, oldSound := Dialogs, game2QuickbarTestHooks
	t.Cleanup(func() {
		*startTick, *pageFlags, *pageReady, *stopY = oldStart, oldFlags, oldReady, oldStop
		*briefingStorage, *briefingScrollY_69F4C0() = oldState, oldScroll
		legacyWords.briefingSaveWindowOpened_69F4AC = oldSaveWindow
		legacyAddressableWords.questStageEndSoundPending_69F974 = oldStageSound
		PlatformTicks, Nox_client_getBriefDuration, FinishBriefingPlayback_450580 = oldClock, oldTimeout, oldFinish
		Dialogs, game2QuickbarTestHooks = oldDialog, oldSound
	})

	*startTick, *stopY, *briefingScrollY_69F4C0() = 1000, 0, 0
	briefingStorage.mode, briefingStorage.readyForDialogEnd = 0, 1
	legacyWords.briefingSaveWindowOpened_69F4AC = 1
	legacyAddressableWords.questStageEndSoundPending_69F974 = 1
	initDialog()
	DisableDialogAudio_44D960()
	Nox_client_getBriefDuration = func() int { return 15000 }

	cases := []struct {
		name   string
		drawn  byte
		live   byte
		ready  uint32
		events []string
	}{
		{name: "plain page", events: []string{"finish"}},
		{name: "wait for score", live: questBriefingPageScore},
		{name: "stage sound", drawn: questBriefingPageScore, live: questBriefingPageStage, events: []string{"sound", "finish"}},
		{name: "ready instructions", live: questBriefingPageInstructions, ready: 1, events: []string{"finish"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			*pageFlags, *pageReady = tc.drawn, tc.ready
			PlatformTicks = func() uint64 {
				*pageFlags = tc.live
				return 16001
			}
			var events []string
			game2QuickbarTestHooks = &game2QuickbarHooks{Sound: func(id, volume int32) {
				if id != 582 || volume != 100 {
					t.Errorf("stage sound = %d at %d, want 582 at 100", id, volume)
				}
				events = append(events, "sound")
			}}
			FinishBriefingPlayback_450580 = func() { events = append(events, "finish") }

			finishClientBriefingAfterDraw_44E7A0(nil)

			if !slices.Equal(events, tc.events) {
				t.Fatalf("completion callbacks = %v, want %v", events, tc.events)
			}
		})
	}
}
