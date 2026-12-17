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

type waveOutMixer struct {
	output     audioSampleOutput
	head, used int
	servicing  bool
	generation uint64
	frames     [milesMixQueueLength][]mixedVoiceFrames
	build      [2 * milesMixFrames_2100E145]int32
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
		frames := m.frames[m.head]
		for _, f := range frames {
			f.playback.played += f.count
		}
		if len(frames) != 0 {
			d.stats.SampleBuffersProcessed++
		}
		clear(frames)
		m.frames[m.head] = frames[:0]
		m.head = (m.head + 1) % len(m.output.hwbuf)
		m.used--
	}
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
	d.discardMixedOutput()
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
		copyMilesMix16_2101D7EC(m.pcm[:], m.build[:])
		buffer := m.output.hwbuf[slot]
		buffer.SetDataInt16(openal.FormatStereo16, m.pcm[:], milesPlaybackRate_431212)
		if !audioCheckError() {
			m.flush()
			return
		}
		m.output.source.QueueBuffer(buffer)
		if !audioCheckError() {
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
		m.used++
	}
	if m.used != 0 && m.output.source.State() != openal.Playing {
		m.output.source.Play()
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
