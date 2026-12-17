package opennox

import (
	"slices"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/timer"
)

type nativeAudioSequence struct {
	def              nativeSoundDef
	priority, pitch  int
	resumeAfter      uint64
	shuffle          []string
	batch, remaining []*nativeAudioBankEntry
	loops            uint32
	format, pending  *nativeAudioBankEntry
	noMoreBuffers    bool
}

func (s *nativeAudioEffectsState) audioSequenceDelayLocked(def *nativeSoundDef, refilling bool) uint64 {
	minimum := uint32(sound.EventBufferDelayBoundaryMillis)
	if refilling {
		if def.delayMax < minimum {
			return 0
		}
	} else {
		if def.playbackFlags&sound.EventUseSampleDelay == 0 {
			return 0
		}
		minimum++
	}
	delay := def.delayMin
	if def.delayMax >= delay {
		delay += uint32(s.randomAudioIndexLocked(int(uint64(def.delayMax) - uint64(delay) + 1)))
	}
	if delay < minimum {
		return 0
	}
	return uint64(delay)
}

// GAME.EXE 00451DC0 loads either a buffered batch or a single entry
// selected from the delayed shuffle at 00451E80.
func (s *nativeAudioEffectsState) loadAudioSequenceBatchLocked(seq *nativeAudioSequence) {
	def := &seq.def
	if len(seq.batch) != 0 && def.delayMin < sound.EventBufferDelayBoundaryMillis {
		return
	}
	seq.batch = seq.batch[:0]
	random := def.playbackFlags&sound.EventRandomSampleOrder != 0
	if def.playbackFlags&sound.EventPlaySampleSequence == 0 {
		i := 0
		if random {
			i = s.randomAudioIndexLocked(len(def.sampleIDs))
		}
		if entry := s.playableAudioSampleLocked(def.sampleIDs[i]); entry != nil {
			seq.batch = append(seq.batch, entry)
		}
		return
	}
	if def.delayMin < sound.EventBufferDelayBoundaryMillis {
		for _, name := range def.sampleIDs {
			if entry := s.playableAudioSampleLocked(name); entry != nil {
				seq.batch = append(seq.batch, entry)
			}
		}
		return
	}
	if len(seq.shuffle) == 0 {
		seq.shuffle = append(seq.shuffle[:0], def.sampleIDs...)
		if random {
			slices.Reverse(seq.shuffle)
		}
	}
	i := 0
	if random {
		i = s.randomAudioIndexLocked(len(seq.shuffle))
	}
	name := seq.shuffle[i]
	seq.shuffle = slices.Delete(seq.shuffle, i, i+1)
	if entry := s.playableAudioSampleLocked(name); entry != nil {
		seq.batch = append(seq.batch, entry)
	}
}

func (s *nativeAudioEffectsState) startAudioSequenceBatchLocked(seq *nativeAudioSequence) *nativeAudioBankEntry {
	s.loadAudioSequenceBatchLocked(seq)
	if len(seq.batch) == 0 {
		return nil
	}
	if seq.def.playbackFlags&sound.EventRandomSampleOrder != 0 {
		// The successful first 00451CA0 call at 00451B52 is followed by
		// another full reset at 00451B8D. Only the second choice is played.
		s.randomAudioIndexLocked(len(seq.batch))
	}
	seq.remaining = append(seq.remaining[:0], seq.batch...)
	return s.nextAudioSequenceBufferLocked(seq)
}

func (s *nativeAudioEffectsState) nextAudioSequenceBufferLocked(seq *nativeAudioSequence) *nativeAudioBankEntry {
	if len(seq.remaining) == 0 {
		if seq.def.playbackFlags&sound.EventRepeatSequence == 0 {
			return nil
		}
		if seq.def.maxLoopCycles != 0 {
			seq.loops++
			if seq.loops >= uint32(seq.def.maxLoopCycles) {
				return nil
			}
		}
		seq.remaining = append(seq.remaining[:0], seq.batch...)
	}
	i := 0
	if seq.def.playbackFlags&sound.EventRandomSampleOrder != 0 {
		i = s.randomAudioIndexLocked(len(seq.remaining))
	}
	entry := seq.remaining[i]
	seq.remaining = slices.Delete(seq.remaining, i, i+1)
	return entry
}

// The original takes the next buffered sample before choosing the delay.
// After a delayed refill, it starts the batch again at 00451B4C.
func (s *nativeAudioEffectsState) nextAudioSequenceRefillLocked(seq *nativeAudioSequence) (next *nativeAudioBankEntry, reload bool, delay uint64) {
	next = s.nextAudioSequenceBufferLocked(seq)
	if next != nil || len(seq.shuffle) != 0 || seq.def.playbackFlags&sound.EventUseSampleDelay == 0 {
		delay = s.audioSequenceDelayLocked(&seq.def, true)
	}
	reload = len(seq.shuffle) != 0 && next == nil || delay != 0 && next != nil
	return next, reload, delay
}

func (s *nativeAudioEffectsState) serviceAudioEvents() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.voices) != 0 {
		s.serviceAudioEventsLocked()
	}
}

// GAME.EXE 004519C0 ranks events first, then prepares the surviving
// reservations. Sample choice follows in a separate allocation-order pass.
func (s *nativeAudioEffectsState) serviceAudioEventsLocked() {
	s.pruneAudioEventsLocked()
	if legacy.EffectsAudioEnabled_453070() == 0 {
		for len(s.events) != 0 {
			s.removeAudioEventLocked(len(s.events) - 1)
		}
		s.updateAudioEventMasterVolumeLocked()
		return
	}
	now := timer.PlatformTicks()
	for _, event := range s.events {
		event.updateAmbientMix()
		if event.phase == audioEventPlaying && !s.refillPlayingAudioEventLocked(event, now) {
			s.finishAudioEventLocked(event, event.voices[0].Status() == 4)
		}
	}
	s.enforceAudioEventLimitsLocked()
	for _, event := range s.events {
		switch event.phase {
		case audioEventAwaitingVoice:
			s.prepareAudioEventVoiceLocked(event, now)
		case audioEventWaiting:
			if now > event.sequence.resumeAfter {
				event.phase = audioEventReady
			}
		}
	}
	s.updateAudioEventMasterVolumeLocked()
	fx := (*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C())
	fx.Update()
	for _, event := range s.events {
		switch event.phase {
		case audioEventReady:
			if !s.submitAudioSequenceSampleLocked(event, s.startAudioSequenceBatchLocked(event.sequence)) {
				s.finishAudioEventLocked(event, true)
			}
		case audioEventPlaying:
			voice := event.voices[0]
			if event.ambientMix != nil {
				voice.SetUserData(event.volume)
				s.setAudioVoicePanLocked(voice, event.pan)
			}
			s.setAudioVoiceGainLocked(voice, event.volume, fx.Timers[0].Current>>16)
		}
	}
	s.pruneAudioEventsLocked()
}

func (s *nativeAudioEffectsState) refillPlayingAudioEventLocked(event *nativeAudioEffectEvent, now uint64) bool {
	seq, voice := event.sequence, event.voices[0]
	if voice.Status() == 4 {
		if seq.pending == nil && !seq.noMoreBuffers && seq.def.delayMax < sound.EventBufferDelayBoundaryMillis {
			if slot := voice.BufferReady(); slot >= 0 {
				next := s.nextAudioSequenceBufferLocked(seq)
				switch {
				case next == nil:
					seq.noMoreBuffers = true
				case sameAudioSampleFormat(seq.format, next):
					voice.LoadBuffer(uint32(slot), next.data)
				default:
					// AIL cannot change a source's format while its data is
					// queued. Keep this exact selection for the next submission.
					seq.pending = next
				}
			}
		}
		return true
	}
	if seq.pending != nil {
		next := seq.pending
		seq.pending = nil
		return s.submitAudioSequenceSampleLocked(event, next)
	}
	if seq.noMoreBuffers {
		return false
	}
	next, reload, delay := s.nextAudioSequenceRefillLocked(seq)
	if !reload {
		return s.submitAudioSequenceSampleLocked(event, next)
	}
	if delay == 0 {
		event.phase = audioEventReady
	} else {
		event.phase = audioEventWaiting
		seq.resumeAfter = now + delay
	}
	return true
}

func (s *nativeAudioEffectsState) submitAudioSequenceSampleLocked(event *nativeAudioEffectEvent, entry *nativeAudioBankEntry) bool {
	if entry == nil {
		return false
	}
	seq, voice := event.sequence, event.voices[0]
	if seq.format != nil {
		s.resetAudioVoiceLocked(voice, seq.priority, true)
	}
	if !s.submitPreparedAudioSampleLocked(voice, event.id, entry, event.volume, event.pan, seq.pitch) {
		return false
	}
	seq.format = entry
	event.phase = audioEventPlaying
	return true
}

func sameAudioSampleFormat(a, b *nativeAudioBankEntry) bool {
	return a.sampleRate == b.sampleRate && a.formatFlags&sound.BankFormatStereo == b.formatFlags&sound.BankFormatStereo &&
		a.adpcmBlockSize == b.adpcmBlockSize
}
