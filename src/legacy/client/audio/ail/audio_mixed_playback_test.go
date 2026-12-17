//go:build !server

package ail

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
)

func newMixerTestSample(d *audioDriver) *audioSample {
	s := &audioSample{d: d, driverSlot: d.firstFreeSampleSlot_21012333()}
	s.resetPlayback_21010140()
	s.mixedPlayback = &SamplePlayback{driver: d}
	d.sampleSlots[s.driverSlot].sample = s
	return s
}

func loadMixerTestPCM(s *audioSample, samples ...int16) {
	s.format = SampleFormat16Bit
	s.playbackRate = milesPlaybackRate_431212
	for _, sample := range samples {
		s.buffers[0].buf = binary.LittleEndian.AppendUint16(s.buffers[0].buf, uint16(sample))
	}
	s.status.Store(SampleStatusPlaying)
}

func TestMilesSharedMixRoundsAndClipsAfterAddingVoices(t *testing.T) {
	d := &audioDriver{mixer: &waveOutMixer{}}
	first, second := newMixerTestSample(d), newMixerTestSample(d)
	loadMixerTestPCM(first, 1, 30000, -30000)
	loadMixerTestPCM(second, 1, 30000, -30000)
	first.pan = 0
	second.volume = 1
	second.pan = 63
	// A full-volume centered voice also contributes to both limits.
	loadMixerTestPCM(newMixerTestSample(d), 0, 30000, -30000)

	m := d.mixer
	var pcm [6]int16
	d.mu.Lock()
	m.mixDriverSlots_2100EEE0(d, nil)
	d.mu.Unlock()
	copyMilesMix16_2101D7EC(pcm[:], m.build[:len(pcm)])
	if want := [6]int16{1, 0, 32767, 30234, -32768, -30235}; pcm != want {
		t.Fatalf("mixed PCM = %v, want %v", pcm, want)
	}
}

func TestMilesMusicAndEffectsClipTogether(t *testing.T) {
	d := &audioDriver{mixer: &waveOutMixer{}}
	first, second := newMixerTestSample(d), newMixerTestSample(d)
	loadMixerTestPCM(first, 30000, -30000)
	loadMixerTestPCM(second, 30000, -30000)

	music := &milesWaveStream{inMemory: true, prepared: true}
	music.voice.d = d
	music.voice.resetPlayback_21010140()
	loadMixerTestPCM(&music.voice, -30000, 30000)
	d.sampleSlots[2].stream = &audioStream{mixed: music, status: SampleStatusPlaying}

	m := d.mixer
	d.mu.Lock()
	m.mixDriverSlots_2100EEE0(d, nil)
	d.mu.Unlock()
	copyMilesMix16_2101D7EC(m.pcm[:], m.build[:])
	if want := []int16{30000, 30000, -30000, -30000}; !slices.Equal(m.pcm[:4], want) {
		t.Fatalf("combined music and effects = %v, want %v", m.pcm[:4], want)
	}
	if want := []int16{-30000, -30000, 30000, 30000}; !m.streamFragment.used || !slices.Equal(m.streamFragment.pcm[:4], want) {
		t.Fatalf("retained music = %v, want %v", m.streamFragment.pcm[:4], want)
	}
}

func TestMilesSharedMixRunsEndCallbacksBeforeLaterVoice(t *testing.T) {
	d := &audioDriver{mixer: &waveOutMixer{}}
	first, later := newMixerTestSample(d), newMixerTestSample(d)
	loadMixerTestPCM(first, 100)
	var calls []string
	first.eob = func() {
		if first.IsPlaying() {
			t.Error("first voice is still playing in its EOB callback")
		}
		calls = append(calls, "EOB")
	}
	first.eos = func() {
		calls = append(calls, "EOS")
		loadMixerTestPCM(later, 200, 300)
	}
	later.eos = func() { calls = append(calls, "later EOS") }
	var pcm [6]int16
	d.mu.Lock()
	voices := d.mixer.mixDriverSlots_2100EEE0(d, nil)
	d.mu.Unlock()
	copyMilesMix16_2101D7EC(pcm[:], d.mixer.build[:len(pcm)])
	if want := []string{"EOB", "EOS", "later EOS"}; !slices.Equal(calls, want) {
		t.Fatalf("callbacks = %v, want %v", calls, want)
	}
	if want := [6]int16{300, 300, 300, 300, 0, 0}; pcm != want {
		t.Fatalf("mixed PCM = %v, want %v", pcm, want)
	}
	if len(voices) != 2 || voices[0].playback != first.mixedPlayback || voices[0].count != 1 ||
		voices[1].playback != later.mixedPlayback || voices[1].count != 2 {
		t.Fatalf("fragment contributions = %+v", voices)
	}
}

func TestMilesMixStartsStreamInSlotOrder(t *testing.T) {
	for _, test := range []struct {
		name       string
		effectSlot int
		mixFirst   bool
	}{
		{name: "callback before stream", effectSlot: 0, mixFirst: true},
		{name: "callback after stream", effectSlot: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := &waveOutMixer{}
			d := &audioDriver{mixer: m}
			music := &milesWaveStream{inMemory: true, prepared: true}
			music.voice.d = d
			music.voice.resetPlayback_21010140()
			loadMixerTestPCM(&music.voice, 1000, 2000)
			stream := &audioStream{mixed: music, status: SampleStatusDone}
			d.sampleSlots[1].stream = stream

			effect := &audioSample{d: d, driverSlot: test.effectSlot}
			effect.resetPlayback_21010140()
			effect.mixedPlayback = &SamplePlayback{driver: d}
			d.sampleSlots[test.effectSlot].sample = effect
			loadMixerTestPCM(effect, 10)
			effect.eos = func() { stream.status = SampleStatusPlaying }

			d.mu.Lock()
			m.mixDriverSlots_2100EEE0(d, nil)
			gotFirst := m.streamFragment.used
			m.mixDriverSlots_2100EEE0(d, nil)
			gotSecond := m.streamFragment.used
			d.mu.Unlock()
			if gotFirst != test.mixFirst || gotSecond == test.mixFirst {
				t.Fatalf("stream contributed in fragments (%t, %t), want (%t, %t)",
					gotFirst, gotSecond, test.mixFirst, !test.mixFirst)
			}
		})
	}
}

func TestMilesADPCMStagingAdvancesPastUnusedPCM(t *testing.T) {
	d := &audioDriver{mixer: &waveOutMixer{}}
	s := newMixerTestSample(d)
	s.format = SampleFormatMonoADPCM
	s.playbackRate = 16000
	block := append(make([]byte, 4), bytes.Repeat([]byte{0x11}, 252)...)
	s.buffers[0].buf = block
	s.status.Store(SampleStatusPlaying)

	m := d.mixer
	var pcm [len(m.build)]int16
	for i, want := range []struct {
		encoded     int
		first, last int16
	}{
		{72, 0, 128},
		{136, 130, 261},
	} {
		d.mu.Lock()
		m.mixDriverSlots_2100EEE0(d, nil)
		d.mu.Unlock()
		copyMilesMix16_2101D7EC(pcm[:], m.build[:])
		if s.buffers[0].pos != want.encoded || pcm[0] != want.first || pcm[len(pcm)-1] != want.last {
			t.Fatalf("fragment %d: encoded cursor %d, first PCM %d, last PCM %d, want %+v",
				i, s.buffers[0].pos, pcm[0], pcm[len(pcm)-1], want)
		}
	}
}
