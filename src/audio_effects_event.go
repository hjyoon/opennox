package opennox

import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/timer"
)

// GAME.EXE 00452DC0 and 00452E10 acquire a voice on request. The frame
// service ranks the event before choosing and submitting its first sample.
func (s *nativeAudioEffectsState) playPanned(id sound.ID, requestedVolume, pan, priorityBonus int) ail.Sample {
	ind := int(id)
	if ind <= 0 || ind >= len(s.defs) {
		return 0
	}
	if requestedVolume < 0 {
		requestedVolume = 0
	} else if requestedVolume > 100 {
		requestedVolume = 100
	}
	// Like the original effect allocator, admission follows the live FX
	// enabled flag. The configuration scalar is only a startup value.
	if requestedVolume == 0 || legacy.EffectsAudioEnabled_453070() == 0 {
		return 0
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneAudioEventsLocked()
	event := s.allocateAudioEventLocked_452300(id, &s.defs[ind], requestedVolume, pan, priorityBonus)
	if event == nil || !s.prepareAudioEventVoiceLocked(event, timer.PlatformTicks()) {
		return 0
	}
	return event.voices[0]
}

func (s *nativeAudioEffectsState) allocateAudioEventLocked_452300(id sound.ID, def *nativeSoundDef, requestedVolume, pan, priorityBonus int) *nativeAudioEffectEvent {
	const eventPoolSize = 200 // GAME.EXE 004518AF allocates 200 events.
	if !def.enabled || s.bank == nil || len(s.voices) == 0 || len(s.events) >= eventPoolSize ||
		!s.hasPlayableEventSamplesLocked(def.sampleIDs) {
		return nil
	}
	event := &nativeAudioEffectEvent{
		id: id, bank: s.bank, volume: nativeAudioEventGain_452F10(requestedVolume, def.volume),
		pan:      sound.EventPan_452FA0(pan),
		sequence: &nativeAudioSequence{def: *def, priority: int(def.voicePriorityClass) + priorityBonus},
	}
	s.appendAudioEventLocked(event)
	return event
}

func (s *nativeAudioEffectsState) prepareAudioEventVoiceLocked(event *nativeAudioEffectEvent, now uint64) bool {
	seq := event.sequence
	voice := s.selectVoiceLocked(seq.priority)
	if voice == 0 {
		s.finishAudioEventLocked(event, false)
		return false
	}
	s.resetAudioVoiceLocked(voice, seq.priority, true)
	s.trackAudioEventVoiceLocked(event, voice)
	seq.pitch = s.playbackPitchLocked(&seq.def)
	event.phase = audioEventReady
	if delay := s.audioSequenceDelayLocked(&seq.def, false); delay != 0 {
		event.phase = audioEventWaiting
		seq.resumeAfter = now + delay
	}
	s.applyAudioEventMixLocked(voice, event.volume, event.pan)
	return true
}

func (s *nativeAudioEffectsState) playbackPitchLocked(def *nativeSoundDef) int {
	// The original applies the AUD/AVNT pitch offset as a percentage of the
	// sample's rate. Keep the rate positive for external audio definitions.
	minimum := max(1, 100+int(def.pitchMin))
	return minimum + s.randomAudioIndexLocked(100+int(def.pitchMax)-minimum+1)
}

func (s *nativeAudioEffectsState) randomAudioIndexLocked(count int) int {
	if count <= 0 {
		return 0
	}
	// GAME.EXE 00415FF0 advances the cosmetic table even for one choice.
	if noxServer != nil && noxServer.Rand.Other != nil {
		return noxServer.Rand.Other.Int(0, count-1)
	}
	index := int(s.sequence % uint32(count))
	s.sequence++
	return index
}
