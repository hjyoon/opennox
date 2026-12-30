package legacy

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/timer"
)

func audioContextServiceFixture(t *testing.T) {
	t.Helper()
	previousOwner, previousRefreshes := audioGlobalOwner, activeAudioContextRefreshes
	audioGlobalOwner = new(audioGlobalNative)
	audioGlobalOwner.Contexts.init()
	audioGlobalOwner.Devices.init()
	activeAudioContextRefreshes = nil
	t.Cleanup(func() {
		audioGlobalOwner, activeAudioContextRefreshes = previousOwner, previousRefreshes
	})
}

func installTestAudioContextRefresh(t *testing.T, context *AudioContextNative, refresh func()) {
	t.Helper()
	callback := unsafe.Pointer(new(byte))
	context.RefreshCallback = callback
	audioDeviceCallbacks[callback] = func(object unsafe.Pointer) int32 {
		if object != unsafe.Pointer(context) {
			t.Fatalf("refresh received context %p, want %p", object, context)
		}
		refresh()
		return 7
	}
	t.Cleanup(func() { delete(audioDeviceCallbacks, callback) })
}

func TestAudioServeFollowsLiveContextLinks486EF0(t *testing.T) {
	audioContextServiceFixture(t)
	contexts := new([4]AudioContextNative)
	var visited []int
	for i := range contexts {
		installTestAudioContextRefresh(t, &contexts[i], func() {
			visited = append(visited, i)
			switch i {
			case 0:
				unlinkAudioContext_4876A0(unsafe.Pointer(&contexts[1]))
			case 2:
				linkAudioContext_487310(unsafe.Pointer(&contexts[3]))
			}
		})
	}
	for i := range 3 {
		linkAudioContext_487310(unsafe.Pointer(&contexts[i]))
	}
	AudioServeNative()
	if want := []int{0, 2, 3}; !slices.Equal(visited, want) {
		t.Fatalf("visited %v, want %v after removing the successor and adding a tail", visited, want)
	}
}

func TestAudioServeUnlinkedContextStopsCurrentPass486EF0(t *testing.T) {
	audioContextServiceFixture(t)
	first, next := new(AudioContextNative), new(AudioContextNative)
	var visited []int
	installTestAudioContextRefresh(t, first, func() {
		visited = append(visited, 1)
		unlinkAudioContext_4876A0(unsafe.Pointer(first))
	})
	installTestAudioContextRefresh(t, next, func() { visited = append(visited, 2) })
	linkAudioContext_487310(unsafe.Pointer(first))
	linkAudioContext_487310(unsafe.Pointer(next))
	AudioServeNative()
	if !slices.Equal(visited, []int{1}) {
		t.Fatalf("unlinked context left this pass at %v", visited)
	}
	AudioServeNative()
	if !slices.Equal(visited, []int{1, 2}) {
		t.Fatalf("following pass failed to refresh the remaining context: %v", visited)
	}
}

func TestAudioServeDoesNotFollowReleasedContextInNestedRefresh486EF0(t *testing.T) {
	audioContextServiceFixture(t)
	first, second, last := new(AudioContextNative), new(AudioContextNative), new(AudioContextNative)
	device := &AudioDeviceNative{Class: new(AudioClassNative), ContextCount: 1}
	device.Contexts[0] = first
	first.Device = device
	first.Voices.init()
	var visited []int
	released := false
	previousRelease := audioNativeReleaseService
	audioNativeReleaseService = func(object unsafe.Pointer) {
		if object != unsafe.Pointer(first) || released {
			t.Fatalf("unexpected context release %p", object)
		}
		released = true
		// A reused allocation could have a link again by callback return.
		first.Link.Next = &second.Link
		first.Link.Head = &audioGlobalOwner.Contexts
	}
	t.Cleanup(func() { audioNativeReleaseService = previousRelease })

	installTestAudioContextRefresh(t, first, func() {
		visited = append(visited, 1)
		first.ServiceFlags = audioContextSkipRefresh
		AudioServeNative()
	})
	installTestAudioContextRefresh(t, second, func() {
		visited = append(visited, 2)
		if !released {
			destroyAudioContext_487680(unsafe.Pointer(first))
		}
	})
	installTestAudioContextRefresh(t, last, func() { visited = append(visited, 3) })
	linkAudioContext_487310(unsafe.Pointer(first))
	linkAudioContext_487310(unsafe.Pointer(second))
	linkAudioContext_487310(unsafe.Pointer(last))
	AudioServeNative()
	if !released || !slices.Equal(visited, []int{1, 2, 3}) {
		t.Fatalf("nested refresh released=%t and visited=%v", released, visited)
	}
	if len(activeAudioContextRefreshes) != 0 || device.Contexts[0] != nil || device.ContextCount != 0 {
		t.Fatal("context service or device kept a released context")
	}
}

func TestAudioContextDefersVoiceAppendedAtTail4873C0(t *testing.T) {
	now := uint64(100)
	previousClock, previousTimerClock := PlatformTicks, timer.PlatformTicks
	PlatformTicks = func() uint64 { return now }
	timer.PlatformTicks = PlatformTicks
	t.Cleanup(func() { PlatformTicks, timer.PlatformTicks = previousClock, previousTimerClock })

	context := &AudioContextNative{RefreshIntervalMillis: 33}
	context.Voices.init()
	context.MixTimers.Init()
	marker := unsafe.Pointer(new(byte))
	t.Cleanup(func() { delete(audioDeviceCallbacks, marker) })
	voices := new([2]AudioVoiceNative)
	methods, buffer := &AudioMethodsNative{Refresh: marker}, new(AudioBufferNative)
	for i := range voices {
		voice := &voices[i]
		voice.Context, voice.Methods, voice.Buffer = context, methods, buffer
		voice.Flags = audioVoicePlaying
		voice.Group.Init()
	}
	var visited []*AudioVoiceNative
	audioDeviceCallbacks[marker] = func(ptr unsafe.Pointer) int32 {
		visited = append(visited, (*AudioVoiceNative)(ptr))
		if len(visited) == 1 {
			context.Voices.append(&voices[1].Link)
		}
		return 0
	}
	context.Voices.append(&voices[0].Link)
	refreshAudioContext_4873C0(unsafe.Pointer(context))
	if !slices.Equal(visited, []*AudioVoiceNative{&voices[0]}) {
		t.Fatal("a voice appended at the tail was refreshed in the same pass")
	}
	now += 33
	context.MixTimers.Timers[0].SetRaw(0x3000)
	refreshAudioContext_4873C0(unsafe.Pointer(context))
	if !slices.Equal(visited, []*AudioVoiceNative{&voices[0], &voices[0], &voices[1]}) {
		t.Fatal("the next pass did not refresh both voices")
	}
}
