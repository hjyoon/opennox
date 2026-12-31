package opennox

import (
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
)

func TestAudioEventSkipsUnavailableSamples_452300(t *testing.T) {
	state := nativeAudioEffectsState{
		voices: []ail.Sample{1},
		bank: &nativeAudioBank{entries: map[string]*nativeAudioBankEntry{
			"empty": {},
			"ok":    {data: []byte{1}},
		}},
	}
	for _, names := range [][]string{nil, {"missing"}, {"missing", "empty"}, {"empty", "OK"}} {
		def := &nativeSoundDef{enabled: true, sampleIDs: names}
		event := state.allocateAudioEventLocked_452300(1, def, 100, 0, 0)
		if (event != nil) != slices.Contains(names, "OK") {
			t.Fatalf("unexpected admission for %q", names)
		}
	}
	if len(state.events) != 1 {
		t.Fatalf("allocated %d events, want one playable event", len(state.events))
	}
}

func TestAudioEventOwnsSubmittedVoice_452580(t *testing.T) {
	const kept, reused, unrelated ail.Sample = 101, 102, 103
	previous := &nativeAudioEffectEvent{voices: []ail.Sample{kept, reused}}
	other := &nativeAudioEffectEvent{voices: []ail.Sample{unrelated}}
	current := &nativeAudioEffectEvent{}
	state := &nativeAudioEffectsState{
		voices: []ail.Sample{kept, reused, unrelated},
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
