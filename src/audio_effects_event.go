package opennox

import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/timer"
)

// UI and network sounds share the live FX gate, original per-event gain,
// sample selection, and native voice pool. The signed wire pan is applied
// before the first buffer is submitted, not after playback has started.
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
	def := &s.defs[ind]
	if !def.enabled || len(def.sampleIDs) == 0 || s.bank == nil || len(s.voices) == 0 {
		return 0
	}
	s.pruneAudioEventsLocked()
	if def.playbackFlags&(sound.EventPlaySampleSequence|sound.EventRepeatSequence|sound.EventUseSampleDelay) != 0 ||
		def.delayMax >= sound.EventBufferDelayBoundaryMillis {
		event := s.playAudioSequenceLocked(id, def, requestedVolume, pan, priorityBonus)
		if event == nil {
			return 0
		}
		return event.voices[0]
	}

	pitch := s.playbackPitchLocked(def)
	samples := def.sampleIDs
	choice := 0
	if def.playbackFlags&sound.EventRandomSampleOrder != 0 {
		choice = s.randomAudioIndexLocked(len(samples))
	}
	sample := samples[choice]
	if s.playableAudioSampleLocked(sample) == nil {
		return 0
	}
	volume := nativeAudioEventGain_452F10(requestedVolume, def.volume)
	if !s.admitAudioEventLocked(id, def, volume) {
		return 0
	}
	event := &nativeAudioEffectEvent{id: id, bank: s.bank, volume: volume}
	priority := int(def.voicePriorityClass) + priorityBonus
	voice := s.playSamplePannedLocked(id, def, sample, requestedVolume, pan, priority, pitch)
	if voice != 0 {
		if def.playbackFlags&sound.EventRandomSampleOrder != 0 {
			// GAME.EXE 00451B52 and 00451B8D both select from the one
			// loaded sample, even though the result cannot change.
			s.randomAudioIndexLocked(1)
			s.randomAudioIndexLocked(1)
		}
		s.trackAudioEventVoiceLocked(event, voice)
		s.insertAudioEventLocked(event, def)
	}
	return voice
}

func (s *nativeAudioEffectsState) playAudioSequenceLocked(id sound.ID, def *nativeSoundDef, requestedVolume, pan, priorityBonus int) *nativeAudioEffectEvent {
	if !s.hasPlayableEventSamplesLocked(def.sampleIDs) {
		return nil
	}
	volume := nativeAudioEventGain_452F10(requestedVolume, def.volume)
	if !s.admitAudioEventLocked(id, def, volume) {
		return nil
	}
	priority := int(def.voicePriorityClass) + priorityBonus
	voice := s.selectVoiceLocked(priority)
	if voice == 0 {
		return nil
	}
	seq := &nativeAudioSequence{
		def: *def, requestedVolume: requestedVolume, pan: pan,
		priority: priority, pitch: s.playbackPitchLocked(def),
	}
	delay := s.audioSequenceDelayLocked(def, false)
	now := timer.PlatformTicks()
	if delay != 0 {
		seq.resumeAfter = now + delay
	}
	event := &nativeAudioEffectEvent{id: id, bank: s.bank, volume: volume, sequence: seq, voices: []ail.Sample{voice}}
	if delay == 0 {
		if !s.submitAudioSequenceSampleLocked(event, s.startAudioSequenceBatchLocked(seq)) {
			return nil
		}
	} else {
		e2eObserveShopAudioVoiceReuseLocked(s, voice)
		e2eObserveDoorAudioVoiceReuseLocked(s, voice)
		voice.Init()
		if s.voiceMix == nil {
			s.voiceMix = make(map[ail.Sample]nativeAudioVoiceMix, len(s.voices))
		}
		s.voiceMix[voice] = nativeAudioVoiceMix{priority: int32(priority), reserved: true}
	}
	s.trackAudioEventVoiceLocked(event, voice)
	s.insertAudioEventLocked(event, def)
	return event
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
