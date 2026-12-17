//go:build !server

package ail

import "github.com/timshannon/go-openal/openal"

const (
	milesMixFragmentMillis = 8
	milesMixRingSize       = 125 // GAME.EXE 0043EA3D sets Miles preference 35.

	// 2100E145 sizes the default DirectSound fragment from the 8 ms
	// preference and rounds device bytes up to a multiple of 16.
	milesMixFrames_2100E145 = ((milesPlaybackRate_431212*4*milesMixFragmentMillis/1000 + 15) &^ 15) / 4
)

// SamplePlayback tracks a mixed voice generation through device consumption.
// It remains readable when the sample handle is reused for another sound.
type SamplePlayback struct {
	driver    *audioDriver
	queued    uint64
	played    uint64
	discarded uint64
	finished  bool
}

// Progress returns the frames submitted, frames consumed by OpenAL and whether
// the mixer reached the sample's natural end.
func (p *SamplePlayback) Progress() (submitted, played uint64, finished bool) {
	p.driver.mu.Lock()
	defer p.driver.mu.Unlock()
	return p.queued, p.played, p.finished
}

func (h Sample) MixedPlayback() *SamplePlayback {
	if useE2EMockAudio() {
		return nil
	}
	s := h.get()
	if s == nil {
		return nil
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	return s.mixedPlayback
}

type mixedVoiceFrames struct {
	playback *SamplePlayback
	count    uint64
}

type mixedStreamFrames struct {
	pcm     [2 * milesMixFrames_2100E145]int16
	used    bool
	dialog  bool
	skipped int // Interleaved samples removed when dropping effects mid-fragment.
}

type waveOutMixer struct {
	output         audioSampleOutput
	head, used     int
	servicing      bool
	generation     uint64
	frames         [milesMixRingSize][]mixedVoiceFrames
	streams        [milesMixRingSize]mixedStreamFrames
	streamFragment mixedStreamFrames
	build          [2 * milesMixFrames_2100E145]int32
	streamBuild    [2 * milesMixFrames_2100E145]int32
	pcm            [2 * milesMixFrames_2100E145]int16
	scratch        [2 * milesMixFrames_2100E145]int16
}

func (d *audioDriver) openMixedOutput() bool {
	if d.mixer != nil {
		return true
	}
	output := newAudioSampleOutput(milesMixRingSize)
	if output.source == 0 {
		return false
	}
	if d.directChannels != 0 {
		const alDirectChannels = 0x1033
		output.source.Seti(alDirectChannels, d.directChannels)
	}
	d.mixer = &waveOutMixer{output: output}
	return true
}

func (m *waveOutMixer) reap(d *audioDriver) {
	processed := min(int(m.output.source.BuffersProcessed()), m.used)
	for range processed {
		buffer := m.output.source.UnqueueBuffer()
		if !audioCheckError() || buffer != m.output.hwbuf[m.head] {
			m.flush()
			return
		}
		m.advancePlayedFragment(d)
	}
}

func (m *waveOutMixer) advancePlayedFragment(d *audioDriver) {
	frames := m.frames[m.head]
	for _, f := range frames {
		f.playback.played += f.count
	}
	if len(frames) != 0 {
		d.stats.SampleBuffersProcessed++
	}
	if m.streams[m.head].used {
		d.stats.StreamBuffersProcessed++
	}
	if m.streams[m.head].dialog {
		d.stats.DialogBuffersProcessed++
	}
	clear(frames)
	m.frames[m.head] = frames[:0]
	m.streams[m.head].used, m.streams[m.head].dialog = false, false
	m.head = (m.head + 1) % len(m.output.hwbuf)
	m.used--
}

func (m *waveOutMixer) flush() {
	m.output.source.Stop()
	m.output.clearQueue()
	for i, f := range m.frames {
		for _, voice := range f {
			voice.playback.discarded += voice.count
		}
		clear(f)
		m.frames[i] = f[:0]
	}
	clear(m.streams[:])
	m.head, m.used = 0, 0
	m.generation++
}

// FlushMixedOutput discards already mixed effects when the whole effects
// context stops, such as at the start of a chapter briefing.
func (h Driver) FlushMixedOutput() {
	d := h.get()
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	m := d.mixer
	if m == nil {
		return
	}
	m.reap(d)
	var effects, streams bool
	for i := range m.used {
		slot := (m.head + i) % len(m.output.hwbuf)
		effects = effects || len(m.frames[slot]) != 0
		streams = streams || m.streams[slot].used
	}
	if !streams {
		if m.used != 0 || m.servicing {
			m.flush()
		}
		return
	}
	if effects || m.servicing {
		m.replaceEffectsWithSilence(d)
	}
}

// The game also stops the effects context separately at briefing entry and
// when disabling effects. Keep the remaining streams at the device play cursor.
func (m *waveOutMixer) replaceEffectsWithSilence(d *audioDriver) {
	m.output.source.Pause()
	m.reap(d)
	if m.used == 0 {
		m.flush()
		return
	}
	head := &m.streams[m.head]
	head.skipped += 2 * max(0, int(m.output.source.GetOffsetSamples()))
	m.output.source.Stop()
	m.output.clearQueue()
	if head.skipped >= len(head.pcm) {
		m.advancePlayedFragment(d)
	}
	m.generation++
	var silence [2 * milesMixFrames_2100E145]int16
	for i := range m.used {
		slot := (m.head + i) % len(m.output.hwbuf)
		voices := m.frames[slot]
		for _, voice := range voices {
			voice.playback.discarded += voice.count
		}
		clear(voices)
		m.frames[slot] = voices[:0]
		streams := &m.streams[slot]
		pcm := silence[:]
		if streams.used {
			pcm = streams.pcm[:]
		}
		if !m.queuePCM(slot, pcm[streams.skipped:]) {
			m.flush()
			return
		}
	}
	if m.used != 0 && !d.outputPaused {
		m.output.source.Play()
	}
}

func (d *audioDriver) discardMixedOutput() {
	m := d.mixer
	if m == nil {
		return
	}
	m.reap(d)
	if m.used != 0 || m.servicing {
		m.flush()
	}
}

func (d *audioDriver) serviceMixedSamples() {
	m := d.mixer
	if m == nil || d.outputPaused || m.servicing {
		return
	}
	m.servicing = true
	defer func() { m.servicing = false }()
	m.reap(d)
	// Miles 2100EDF3 keeps the ring filled while the driver is active,
	// including periods that contain no currently playing sample.
	for m.used < d.mixLead {
		slot := (m.head + m.used) % len(m.output.hwbuf)
		generation := m.generation
		frames := m.mixDriverSlots_2100EEE0(d, m.frames[slot][:0])
		streams := &m.streamFragment
		if d.mixer != m || d.outputPaused {
			clear(frames)
			return
		}
		pcm := m.pcm[:]
		flushed := m.generation != generation
		if flushed {
			// An effect callback can flush the queue after an earlier stream
			// consumed this fragment. Submit the stream at the new queue tail.
			clear(frames)
			if !streams.used {
				return
			}
			slot = (m.head + m.used) % len(m.output.hwbuf)
			frames = m.frames[slot][:0]
			pcm = streams.pcm[:]
		} else {
			copyMilesMix16_2101D7EC(pcm, m.build[:])
		}
		if !m.queuePCM(slot, pcm) {
			clear(frames)
			m.flush()
			return
		}
		m.streams[slot] = *streams
		m.frames[slot] = frames
		for _, f := range frames {
			f.playback.queued += f.count
		}
		if len(frames) != 0 {
			d.stats.SampleBuffersQueued++
		}
		if m.streams[slot].used {
			d.stats.StreamBuffersQueued++
		}
		if m.streams[slot].dialog {
			d.stats.DialogBuffersQueued++
		}
		m.used++
		if flushed {
			break
		}
	}
	if m.used != 0 && m.output.source.State() != openal.Playing {
		m.output.source.Play()
	}
}

func (m *waveOutMixer) queuePCM(slot int, pcm []int16) bool {
	buffer := m.output.hwbuf[slot]
	buffer.SetDataInt16(openal.FormatStereo16, pcm, milesPlaybackRate_431212)
	if !audioCheckError() {
		return false
	}
	m.output.source.QueueBuffer(buffer)
	return audioCheckError()
}

// mixDriverSlots_2100EEE0 processes effects and streams in their shared slot
// order. Callbacks can change playback in a later slot in the same fragment.
func (m *waveOutMixer) mixDriverSlots_2100EEE0(d *audioDriver, frames []mixedVoiceFrames) []mixedVoiceFrames {
	clear(m.build[:])
	clear(m.streamBuild[:])
	streams := &m.streamFragment
	streams.used, streams.dialog, streams.skipped = false, false, 0
	for i := range d.sampleSlots {
		slot := &d.sampleSlots[i]
		if s := slot.stream; s != nil && s.mixed != nil && s.status == SampleStatusPlaying {
			count, done := s.mixed.mixFragment(m.streamBuild[:], m.scratch[:])
			if count != 0 {
				streams.used = true
				streams.dialog = streams.dialog || s.dialog
			}
			if done {
				s.status = SampleStatusDone
			}
			continue
		}
		if s := slot.sample; s != nil && s.mixedPlayback != nil && s.IsPlaying() {
			playback := s.mixedPlayback
			if count := s.mixSample_2100E760(m.build[:], m.scratch[:]); count != 0 {
				frames = append(frames, mixedVoiceFrames{playback: playback, count: uint64(count)})
			}
			if d.mixer != m || d.outputPaused {
				break
			}
		}
	}
	if streams.used {
		copyMilesMix16_2101D7EC(streams.pcm[:], m.streamBuild[:])
		for i, value := range m.streamBuild {
			m.build[i] += value
		}
	}
	return frames
}

func copyMilesMix16_2101D7EC(dst []int16, build []int32) {
	for i, sample := range build {
		dst[i] = int16(min(32767, max(-32768, sample>>11)))
	}
}
