package opennox

import (
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/sound"
)

func TestNativeAudioEventsServiceInAllocationOrder_4519C0(t *testing.T) {
	// GAME.EXE 004519C0 starts these three events in allocation order.
	// The louder event ranks first only within its sound definition.
	def := nativeSoundDef{volume: 16384, maxConcurrentEvents: 2}
	quiet := &nativeAudioEffectEvent{id: sound.SoundLock, volume: 3000, phase: audioEventReady}
	unrelated := &nativeAudioEffectEvent{id: sound.SoundRunOnStone, volume: 12000, phase: audioEventReady}
	loud := &nativeAudioEffectEvent{id: sound.SoundLock, volume: 14000, phase: audioEventReady}
	state := &nativeAudioEffectsState{}
	state.defs[sound.SoundLock] = def
	for _, event := range []*nativeAudioEffectEvent{quiet, unrelated, loud} {
		state.appendAudioEventLocked(event)
	}
	if !slices.Equal(state.events, []*nativeAudioEffectEvent{quiet, unrelated, loud}) {
		t.Fatal("per-sound rank changed the order of the global playback list")
	}

	// Two moving emitters change level without reallocating their events.
	// The frame should keep the currently louder emitter with the newcomer.
	quiet.volume, loud.volume = 14000, 3000
	newcomer := &nativeAudioEffectEvent{id: sound.SoundLock, volume: 9000, phase: audioEventReady}
	state.appendAudioEventLocked(newcomer)
	state.enforceAudioEventLimitsLocked()
	if loud.phase != audioEventFinished || quiet.phase != audioEventReady || newcomer.phase != audioEventReady ||
		!slices.Equal(state.events, []*nativeAudioEffectEvent{quiet, unrelated, loud, newcomer}) {
		t.Fatal("ranking stopped the wrong event or changed allocation order")
	}
}
