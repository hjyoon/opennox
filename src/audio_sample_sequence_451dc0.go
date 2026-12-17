package opennox

import (
	"slices"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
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
	chunk            []byte
	scratch          [2][]byte
	generation       uint32
	refillDelay      uint64
	bufferEndTick    uint64
	bufferEnded      bool
	reload           bool
	sourceEnded      bool
}

func (seq *nativeAudioSequence) releaseBatch_451F90() {
	if seq == nil {
		return
	}
	for _, sample := range seq.batch {
		sample.releaseSample_4BD660()
	}
	clear(seq.batch)
	clear(seq.remaining)
	seq.batch, seq.remaining = seq.batch[:0], seq.remaining[:0]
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
	seq.releaseBatch_451F90()
	random := def.playbackFlags&sound.EventRandomSampleOrder != 0
	if def.playbackFlags&sound.EventPlaySampleSequence == 0 {
		i := 0
		if random {
			i = s.randomAudioIndexLocked(len(def.sampleIDs))
		}
		if entry := s.acquireAudioEventSampleLocked(def.sampleIDs[i]); entry != nil {
			seq.batch = append(seq.batch, entry)
		}
		return
	}
	if def.delayMin < sound.EventBufferDelayBoundaryMillis {
		for _, name := range def.sampleIDs {
			if entry := s.acquireAudioEventSampleLocked(name); entry != nil {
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
	if entry := s.acquireAudioEventSampleLocked(name); entry != nil {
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
		if event.phase == audioEventPlaying && event.voices[0].Status() == ail.SampleStatusDone && !s.completeAudioSequenceBufferLocked(event, now) {
			s.finishAudioEventLocked(event, false)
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
				voice.SetUserDataWord(0, event.volume)
				s.setAudioVoicePanLocked(voice, event.pan)
			}
			s.setAudioVoiceGainLocked(voice, event.volume, fx.Timers[0].Current>>16)
		}
	}
	s.pruneAudioEventsLocked()
}

// Advance the event from GAME.EXE 004526F0 after the OpenAL voice can be reused.
func (s *nativeAudioEffectsState) completeAudioSequenceBufferLocked(event *nativeAudioEffectEvent, now uint64) bool {
	seq := event.sequence
	if seq.pending != nil {
		next := seq.pending
		seq.pending = nil
		return s.submitAudioSequenceSampleLocked(event, next)
	}
	if !seq.reload {
		return false
	}
	if seq.refillDelay == 0 {
		event.phase = audioEventReady
	} else {
		event.phase = audioEventWaiting
		// GAME.EXE 0045274A starts the delay in the EOS callback. The
		// queued tail can still be audible when OpenAL reports that boundary.
		if seq.bufferEnded {
			now = seq.bufferEndTick
		}
		seq.resumeAfter = now + seq.refillDelay
	}
	return true
}

// GAME.EXE 00452770 chooses the next sample as soon as the buffer writer
// consumes the current input. A delay or a format change waits for playback
// to finish before starting another buffer on the same voice.
func (s *nativeAudioEffectsState) nextAudioPlaybackSpanLocked(seq *nativeAudioSequence) ([]byte, bool) {
	if seq.sourceEnded {
		return nil, true
	}
	if len(seq.chunk) != 0 {
		return seq.chunk, false
	}
	next, reload, delay := s.nextAudioSequenceRefillLocked(seq)
	switch {
	case reload:
		seq.reload, seq.refillDelay = true, delay
	case next == nil:
	case !sameAudioSampleFormat(seq.format, next):
		// OpenAL requires one buffer format until the voice has drained.
		seq.pending = next
	default:
		seq.chunk = next.data
		return seq.chunk, false
	}
	seq.sourceEnded = true
	return nil, true
}

func (s *nativeAudioEffectsState) fillAudioSequenceBufferLocked(seq *nativeAudioSequence, slot int) []byte {
	next := func() ([]byte, bool) { return s.nextAudioPlaybackSpanLocked(seq) }
	if seq.format.formatFlags&sound.BankFormatADPCM != 0 && sound.SampleCopyBufferSize_43EE5A%seq.format.adpcmBlockSize != 0 {
		// Keep nonstandard ADPCM blocks intact for the OpenAL decoder.
		data, _ := next()
		seq.chunk = nil
		return data
	}
	return sound.FillSampleBuffer_43EE00(next, func(n int) {
		seq.chunk = seq.chunk[n:]
	}, func() []byte {
		if seq.scratch[slot] == nil {
			seq.scratch[slot] = make([]byte, sound.SampleCopyBufferSize_43EE5A)
		}
		return seq.scratch[slot]
	})
}

func (s *nativeAudioEffectsState) fillAudioSequenceSlotsLocked(seq *nativeAudioSequence, voice ail.Sample) bool {
	queued := false
	for slot := voice.BufferReady(); slot >= 0; slot = voice.BufferReady() {
		data := s.fillAudioSequenceBufferLocked(seq, slot)
		voice.LoadBuffer(uint32(slot), data)
		queued = queued || len(data) != 0
	}
	return queued
}

func (seq *nativeAudioSequence) beginPlayback(entry *nativeAudioBankEntry) {
	seq.format, seq.chunk = entry, entry.data
	seq.reload, seq.sourceEnded, seq.refillDelay = false, false, 0
	seq.bufferEnded = false
	seq.generation++
}

func (s *nativeAudioEffectsState) submitAudioSequenceSampleLocked(event *nativeAudioEffectEvent, entry *nativeAudioBankEntry) bool {
	if entry == nil {
		return false
	}
	seq, voice := event.sequence, event.voices[0]
	if seq.format != nil {
		s.resetAudioVoiceLocked(voice, seq.priority, true)
	}
	seq.beginPlayback(entry)
	event.phase = audioEventPlaying
	rate := s.configureAudioVoiceLocked(voice, entry, event.volume, event.pan, seq.pitch)
	if !s.fillAudioSequenceSlotsLocked(seq, voice) {
		return false
	}
	if audioEffectsDebug {
		audioEffectsLog.Printf("playing %s via %s (%d bytes, %d Hz)", event.id, entry.name, len(entry.data), rate)
	}
	generation := seq.generation
	isCurrent := func() bool {
		return s.bank == event.bank && event.phase == audioEventPlaying && seq.generation == generation &&
			len(event.voices) != 0 && event.voices[0] == voice
	}
	voice.RegisterEOBCallback(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if isCurrent() {
			s.fillAudioSequenceSlotsLocked(seq, voice)
		}
	})
	voice.RegisterEOSCallback(func() {
		now := timer.PlatformTicks()
		s.mu.Lock()
		defer s.mu.Unlock()
		if isCurrent() {
			seq.bufferEndTick, seq.bufferEnded = now, true
		}
	})
	return true
}

func sameAudioSampleFormat(a, b *nativeAudioBankEntry) bool {
	format := ail.BankSampleFormat_486AA0(a.formatFlags)
	return a.sampleRate == b.sampleRate && format == ail.BankSampleFormat_486AA0(b.formatFlags) &&
		(format&ail.SampleFormatADPCM == 0 || a.adpcmBlockSize == b.adpcmBlockSize)
}
