//go:build !server

package ail

import "github.com/timshannon/go-openal/openal"

const (
	// 2100E145 sizes the default DirectSound fragment from the 8 ms
	// preference and rounds device bytes up to a multiple of 16.
	milesMixFrames_2100E145 = ((milesPlaybackRate_431212*4*8/1000 + 15) &^ 15) / 4
	milesMixQueueLength     = 8 // Default lead from 210012D3 and 2100EDF3.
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

type mixedMusicFrames struct {
	pcm     [2 * milesMixFrames_2100E145]int16
	used    bool
	skipped int // Interleaved samples removed when dropping effects mid-fragment.
}

type waveOutMixer struct {
	output     audioSampleOutput
	head, used int
	servicing  bool
	generation uint64
	frames     [milesMixQueueLength][]mixedVoiceFrames
	music      [milesMixQueueLength]mixedMusicFrames
	build      [2 * milesMixFrames_2100E145]int32
	musicBuild [2 * milesMixFrames_2100E145]int32
	pcm        [2 * milesMixFrames_2100E145]int16
	scratch    [2 * milesMixFrames_2100E145]int16
}

func (d *audioDriver) openMixedOutput() bool {
	if d.mixer != nil {
		return true
	}
	output := newAudioSampleOutput(milesMixQueueLength)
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
	if m.music[m.head].used {
		d.stats.StreamBuffersProcessed++
	}
	clear(frames)
	m.frames[m.head] = frames[:0]
	m.music[m.head].used = false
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
	clear(m.music[:])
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
	var effects, music bool
	for i := range m.used {
		slot := (m.head + i) % len(m.output.hwbuf)
		effects = effects || len(m.frames[slot]) != 0
		music = music || m.music[slot].used
	}
	if !music {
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
// when disabling effects. Keep the remaining music at its device play cursor.
func (m *waveOutMixer) replaceEffectsWithSilence(d *audioDriver) {
	m.output.source.Pause()
	m.reap(d)
	if m.used == 0 {
		m.flush()
		return
	}
	head := &m.music[m.head]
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
		music := &m.music[slot]
		pcm := silence[:]
		if music.used {
			pcm = music.pcm[:]
		}
		if !m.queuePCM(slot, pcm[music.skipped:]) {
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
	for m.used < len(m.output.hwbuf) {
		slot := (m.head + m.used) % len(m.output.hwbuf)
		generation := m.generation
		frames := d.mixSamples_2100EEE0(m.build[:], m.scratch[:], m.frames[slot][:0])
		if d.mixer != m || m.generation != generation {
			return
		}
		m.addMusic(d, slot)
		copyMilesMix16_2101D7EC(m.pcm[:], m.build[:])
		if !m.queuePCM(slot, m.pcm[:]) {
			m.flush()
			return
		}
		m.frames[slot] = frames
		for _, f := range frames {
			f.playback.queued += f.count
		}
		if len(frames) != 0 {
			d.stats.SampleBuffersQueued++
		}
		if m.music[slot].used {
			d.stats.StreamBuffersQueued++
		}
		m.used++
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

func (m *waveOutMixer) addMusic(d *audioDriver, slot int) {
	music := &m.music[slot]
	music.used, music.skipped = false, 0
	clear(m.musicBuild[:])
	for s := d.streamHead; s != nil; s = s.next {
		if s.music == nil || s.status != SampleStatusPlaying {
			continue
		}
		count, done := s.music.mixFragment(m.musicBuild[:], m.scratch[:])
		music.used = music.used || count != 0
		if done {
			s.status = SampleStatusDone
		}
	}
	if music.used {
		copyMilesMix16_2101D7EC(music.pcm[:], m.musicBuild[:])
		for i, value := range m.musicBuild {
			m.build[i] += value
		}
	}
}

// mixSamples_2100EEE0 follows the driver's original ascending slot order.
// Refill callbacks run after each voice's contribution to this fragment.
func (d *audioDriver) mixSamples_2100EEE0(dst []int32, scratch []int16, frames []mixedVoiceFrames) []mixedVoiceFrames {
	clear(dst)
	for slot := 0; slot < len(d.sampleSlots); slot++ {
		sample := d.sampleSlots[slot]
		if sample == nil || sample.mixedPlayback == nil || !sample.IsPlaying() {
			continue
		}
		playback := sample.mixedPlayback
		if count := sample.mixSample_2100E760(dst, scratch); count != 0 {
			frames = append(frames, mixedVoiceFrames{playback: playback, count: uint64(count)})
		}
	}
	return frames
}

func copyMilesMix16_2101D7EC(dst []int16, build []int32) {
	for i, sample := range build {
		dst[i] = int16(min(32767, max(-32768, sample>>11)))
	}
}
