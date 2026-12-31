package legacy

import (
	"testing"
	"unsafe"
)

func TestAudioSourceFinishCallback43EDB0(t *testing.T) {
	voice := new(AudioVoiceNative)
	key := unsafe.Pointer(new(byte))
	voice.Finish = key
	sample := &AudioSample{OwnerVoice: unsafe.Pointer(voice)}
	voice.Sample = sample
	calls := 0
	audioDeviceCallbacks[key] = func(p unsafe.Pointer) int32 {
		calls++
		if p != sample.OwnerVoice || sample.EndNotified != 0 {
			t.Error("unexpected owner or end flag during notification")
		}
		return 0
	}
	t.Cleanup(func() { delete(audioDeviceCallbacks, key) })
	AudioSampleFinishNative(sample)
	AudioSampleFinishNative(sample)
	if calls != 1 || sample.EndNotified != 1 {
		t.Fatalf("calls %d, end flag %d", calls, sample.EndNotified)
	}
}

func TestAudioEventCompletion4526F0(t *testing.T) {
	const tick = 0x1fffffff0
	for _, tc := range []struct {
		state, delay, remaining uint32
		next                    bool
		wantState, wantDelay    uint32
		wantResume              uint64
	}{
		{3, 40, 0, false, 4, 0, 0},
		{4, 40, 1, false, 4, 40, 0},
		{3, 0, 1, false, 1, 0, 0},
		{3, 40, 0, true, 2, 0, tick + 40},
		{3, 0xffffffff, 1, false, 2, 0, tick + 0xffffffff},
	} {
		e := &game2AudioEvent{LifecycleFlags: 7, PlaybackState: tc.state, RefillDelayMillis: tc.delay, ShuffleRemaining: tc.remaining}
		if tc.next {
			e.PendingBuffer = unsafe.Pointer(new(byte))
		}
		v := &game2AudioVoice{Owner: e}
		completeAudioEventBufferAt(v, tick)
		if e.LifecycleFlags != 5 || e.PlaybackState != tc.wantState || e.RefillDelayMillis != tc.wantDelay ||
			e.ResumeAtMillis != tc.wantResume || tc.wantResume != 0 && e.ResumeState != 1 {
			t.Errorf("%+v: flags %d, state %d, delay %d, resume %d at %#x", tc, e.LifecycleFlags, e.PlaybackState, e.RefillDelayMillis, e.ResumeState, e.ResumeAtMillis)
		}
		markAudioEventFinished_4526D0(v)
		if e.PlaybackState != 4 {
			t.Error("end callback did not finish playback")
		}
	}
	for _, v := range []*game2AudioVoice{nil, {}} {
		if markAudioEventFinished_4526D0(v) != 0 || completeAudioEventBufferAt(v, tick) != 0 {
			t.Error("detached voice changed callback status")
		}
	}
}

func TestAudioDrainUsesNotificationTime452690(t *testing.T) {
	old, queue := game2Audio, game2AudioPending
	t.Cleanup(func() { game2Audio, game2AudioPending = old, queue })
	e := &game2AudioEvent{LifecycleFlags: 2, PlaybackState: 3, RefillDelayMillis: 40, ShuffleRemaining: 1}
	v := &game2AudioVoice{Owner: e, Flags: audioVoiceActiveMask}
	orphan := &game2AudioVoice{}
	b := &game2AudioBank{Generations: map[*game2AudioVoice]uint64{v: 3, orphan: 4}}
	game2Audio = game2AudioState{Bank: b}
	game2AudioPending = []game2AudioCompletion{
		{voice: v, bank: &game2AudioBank{}, generation: 3, tick: 50},
		{voice: v, bank: b, generation: 2, tick: 100},
		{voice: orphan, bank: b, generation: 4, tick: 200},
		{voice: v, bank: b, generation: 3, tick: 500},
	}
	game2AudioDrainCompletions()
	if len(game2AudioPending) != 0 || v.Flags != 0 || e.LifecycleFlags != 0 || e.PlaybackState != audioEventWaiting ||
		e.ResumeState != audioEventReadyToPlay || e.ResumeAtMillis != 540 {
		t.Fatalf("pending %d voice %#x flags %#x state %d resume %d at %d", len(game2AudioPending), v.Flags, e.LifecycleFlags, e.PlaybackState, e.ResumeState, e.ResumeAtMillis)
	}
}
