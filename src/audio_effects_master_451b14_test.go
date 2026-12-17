package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func TestNativeAudioEventMasterVolume_451B14(t *testing.T) {
	ticks := uint64(1000)
	previousTicks := timer.PlatformTicks
	timer.PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { timer.PlatformTicks = previousTicks })

	const id = sound.SoundShellClick
	var state nativeAudioEffectsState
	state.defs[id].volume = VolumeMax
	var events [6]nativeAudioEffectEvent
	for i := range events {
		// A quiet, waiting emitter contributes its full definition volume.
		events[i] = nativeAudioEffectEvent{id: id, volume: 1, phase: audioEventWaiting}
	}
	timeline := []struct {
		ticks   uint64
		active  int
		target  uint32
		current uint32
		mixed   uint32
	}{
		// Captured from GAME.EXE 004519C0 and 004BD840.
		{1000, 1, 16384, 1073741824, 11046},
		{1033, 6, 8274, 1073741824, 11046},
		{1034, 6, 8274, 1072668083, 11034},
		{1067, 6, 8274, 1037234630, 10669},
		{1267, 6, 8274, 822486430, 8461},
		{1267, 3, 16384, 822486430, 8461},
		{1287, 3, 16384, 843961250, 8681},
		{1587, 3, 16384, 1073741824, 11046},
	}
	for _, point := range timeline {
		ticks = point.ticks
		state.events = state.events[:0]
		for i := 0; i < point.active; i++ {
			state.events = append(state.events, &events[i])
		}
		state.updateAudioEventMasterVolumeLocked()
		master := state.eventMasterVolume
		mixed := state.mixedAudioEventGainLocked(12939, 13987)
		if master.Target != point.target<<16 || master.Current != point.current || mixed != point.mixed {
			t.Fatalf("tick %d, %d active events: target=%d current=%d mixed=%d, want %d %d %d",
				ticks, point.active, master.Target>>16, master.Current, mixed, point.target, point.current, point.mixed)
		}
	}
}
