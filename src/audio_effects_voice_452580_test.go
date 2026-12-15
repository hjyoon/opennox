package opennox

import (
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
)

func TestAudioEventOwnsSubmittedVoice_452580(t *testing.T) {
	const kept, reused, unrelated ail.Sample = 101, 102, 103
	previous := &nativeAudioEffectEvent{voices: []ail.Sample{kept, reused}}
	other := &nativeAudioEffectEvent{voices: []ail.Sample{unrelated}}
	current := &nativeAudioEffectEvent{}
	state := &nativeAudioEffectsState{
		voices: []ail.Sample{kept, reused, unrelated},
		next:   0,
		events: []*nativeAudioEffectEvent{previous, other},
	}

	state.trackAudioEventVoiceLocked(current, reused)
	state.trackAudioEventVoiceLocked(current, reused)

	if !slices.Equal(current.voices, []ail.Sample{reused}) {
		t.Fatalf("new owner voices = %v, want the submitted voice once", current.voices)
	}
	if !slices.Equal(previous.voices, []ail.Sample{kept}) || !slices.Equal(other.voices, []ail.Sample{unrelated}) {
		t.Fatalf("prior ownership after reuse: previous = %v, other = %v", previous.voices, other.voices)
	}
}
