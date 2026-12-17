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
	quiet := &nativeAudioEffectEvent{id: sound.SoundLock, volume: 3000}
	unrelated := &nativeAudioEffectEvent{id: sound.SoundRunOnStone, volume: 12000}
	loud := &nativeAudioEffectEvent{id: sound.SoundLock, volume: 14000}
	state := &nativeAudioEffectsState{}
	for _, event := range []*nativeAudioEffectEvent{quiet, unrelated, loud} {
		state.appendAudioEventLocked(event)
	}
	if !slices.Equal(state.events, []*nativeAudioEffectEvent{quiet, unrelated, loud}) {
		t.Fatal("per-sound rank changed the order of the global playback list")
	}

	// Two moving emitters change level without reallocating their events.
	// A new event should replace the one that is quieter at admission.
	quiet.volume, loud.volume = 14000, 3000
	if !state.admitAudioEventLocked(sound.SoundLock, &def, 9000) {
		t.Fatal("addition outranks the current quiet emitter")
	}
	if !slices.Equal(state.events, []*nativeAudioEffectEvent{quiet, unrelated}) {
		t.Fatal("admission replaced the louder emitter or reordered the survivors")
	}
}
