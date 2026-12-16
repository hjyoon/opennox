package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func TestDialogVolume44D5C0FollowsLiveTimerSlots(t *testing.T) {
	handles.InitHigh()
	t.Cleanup(handles.Release)
	fade := memmap.PtrT[timer.TimerGroup](0x5D4594, 0x69F330-0x5D4594)
	volume := memmap.PtrT[timer.TimerGroup](0x5D4594, 0x69F398-0x5D4594)
	playingGain := memmap.PtrUint32(0x5D4594, 0x69F320-0x5D4594)
	oldFade, oldVolume, oldGain := *fade, *volume, *playingGain
	oldDialog, oldMusic := Dialogs, MusicModule
	oldState := *clientAudioStorage
	oldMaster, oldControl := audioPointers.masterVolumeTimers_59ACE8, audioPointers.dialogVolumeTimers_5A4FE4
	t.Cleanup(func() {
		*fade, *volume, *playingGain = oldFade, oldVolume, oldGain
		Dialogs, MusicModule, *clientAudioStorage = oldDialog, oldMusic, oldState
		SetMasterVolumeTimers_59ACE8(oldMaster)
		audioPointers.dialogVolumeTimers_5A4FE4 = oldControl
	})

	*fade = timer.TimerGroup{Timers: [3]timer.Timer{{Current: 0x40000000, Target: 0x40000000}}}
	*volume = *fade
	*playingGain = 100
	originalMaster, liveMaster := *fade, *fade
	originalMaster.Timers[0].Flags = 2
	liveMaster.Timers[0].Current = 0x20000000
	liveMaster.Timers[0].Target = 0x20000000
	originalControl, liveControl := *fade, *fade
	originalControl.Timers[0].Flags = 7
	liveControl.Timers[0].Flags = 7
	SetMasterVolumeTimers_59ACE8(unsafe.Pointer(&originalMaster))
	audioPointers.dialogVolumeTimers_5A4FE4 = unsafe.Pointer(&originalControl)
	initMusic()
	initDialog()

	// Playback initializes the master volume owner after building the modules.
	SetMasterVolumeTimers_59ACE8(unsafe.Pointer(&liveMaster))
	audioPointers.dialogVolumeTimers_5A4FE4 = unsafe.Pointer(&liveControl)
	clientAudioStorage.musicInitialized_69BA68 = 0
	clientAudioStorage.dialogInitialized_69F3F8 = 1
	clientAudioStorage.dialogPlaybackPhase_69F324 = 1
	Dialogs.SetStream(ail.Stream(handles.New()))
	Dialogs.UpdateDialogAudio_44D3A0()
	if originalControl.Timers[0].Flags != 7 || liveControl.Timers[0].Flags != 7 {
		t.Fatalf("original/live control flags with a clean master slot = %#x/%#x, want 7/7",
			originalControl.Timers[0].Flags, liveControl.Timers[0].Flags)
	}

	liveMaster.Timers[0].Flags = 2
	clientAudioStorage.dialogPlaybackPhase_69F324 = 1
	Dialogs.UpdateDialogAudio_44D3A0()
	if originalControl.Timers[0].Flags != 7 || liveControl.Timers[0].Flags != 5 {
		t.Fatalf("original/live control flags with a dirty master slot = %#x/%#x, want 7/5",
			originalControl.Timers[0].Flags, liveControl.Timers[0].Flags)
	}
}
