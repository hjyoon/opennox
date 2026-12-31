//go:build !server

package ail

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/opennox/libs/env"
	"github.com/timshannon/go-openal/openal"

	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

// Run in a fresh process with no enabled OpenAL Soft backend. An open
// failure must unwind the driver timer, even on repeated caller attempts.
func TestOpenALFailedOpenReleasesTimer(t *testing.T) {
	if os.Getenv("ALSOFT_DRIVERS") != "unavailable" {
		t.Skip("set ALSOFT_DRIVERS=unavailable for isolated driver failure")
	}
	if useE2EMockAudio() {
		t.Fatal("driver failure test needs the real backend")
	}
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	initTimerTest(t)
	for i := range milesTimerSlotCount + 1 {
		if d := WaveOutOpen(); d != 0 {
			_ = d.Close()
			t.Fatal("unexpected playback device")
		}
		for _, slot := range audioTimers.slots {
			if slot.handle != 0 || slot.callback != nil {
				t.Fatalf("attempt %d leaked timer %v", i, slot.handle)
			}
		}
	}
}

// These tests use the actual default playback device, not OpenAL's null driver.
// The generated PCM is silent so desktop verification does not produce a tone.
func openPlaybackTestDriver(t *testing.T) Driver {
	t.Helper()
	if os.Getenv("NOX_TEST_OPENAL") != "true" {
		t.Skip("set NOX_TEST_OPENAL=true to test the default OpenAL playback device")
	}
	if env.IsE2E() {
		t.Fatal("unset NOX_E2E and NOX_E2E_RECORD for real OpenAL tests")
	}
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	handles.InitHigh()
	t.Cleanup(handles.Release)
	h := WaveOutOpen()
	if h == 0 {
		t.Fatal("cannot open the default OpenAL playback device")
	}
	t.Logf("native playback driver=%#x renderer=%q", h, openal.GetString(0xB003 /* AL_RENDERER */))
	t.Cleanup(func() {
		if err := h.Close(); err != nil {
			t.Errorf("close playback driver: %v", err)
		}
	})
	return h
}

func silentPlaybackWAV(t *testing.T, duration time.Duration) string {
	t.Helper()
	const rate = 22050
	pcmSize := int(duration*rate/time.Second) * 2
	b := make([]byte, 44+pcmSize)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:8], uint32(len(b)-8))
	copy(b[8:16], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:20], 16)
	binary.LittleEndian.PutUint16(b[20:22], 1)
	binary.LittleEndian.PutUint16(b[22:24], 1)
	binary.LittleEndian.PutUint32(b[24:28], rate)
	binary.LittleEndian.PutUint32(b[28:32], rate*2)
	binary.LittleEndian.PutUint16(b[32:34], 2)
	binary.LittleEndian.PutUint16(b[34:36], 16)
	copy(b[36:40], "data")
	binary.LittleEndian.PutUint32(b[40:44], uint32(pcmSize))
	path := filepath.Join(t.TempDir(), "silence.wav")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOpenALStreamPause(t *testing.T) {
	h := openPlaybackTestDriver(t)
	s := h.OpenStream(silentPlaybackWAV(t, time.Second))
	if s == 0 {
		t.Fatal("cannot open PCM stream")
	}
	t.Cleanup(func() { _ = s.Close() })
	s.SetVolume(0)
	s.Start()
	h.get().doWork()
	if got := s.get().source.State(); got != openal.Playing {
		t.Fatalf("started source = %v, want Playing", got)
	}
	s.Pause(true)
	if got := s.get().source.State(); got != openal.Paused || s.Status() != SampleStatusPaused {
		t.Fatalf("paused source = %v, stream status = %d, want Paused", got, s.Status())
	}
	pos := s.get().source.Geti(openal.AlSampleOffset)
	time.Sleep(40 * time.Millisecond)
	if got := s.get().source.Geti(openal.AlSampleOffset); got != pos {
		t.Fatalf("paused hardware position = %d, want unchanged %d", got, pos)
	}
	s.Pause(false)
	if got := s.get().source.State(); got != openal.Playing || s.Status() != SampleStatusPlaying {
		t.Fatalf("resumed source = %v, stream status = %d, want Playing", got, s.Status())
	}
}

func TestOpenALDeviceFocusPause(t *testing.T) {
	h := openPlaybackTestDriver(t)
	path := silentPlaybackWAV(t, 2*time.Second)
	active, paused := h.OpenStream(path), h.OpenStream(path)
	for _, stream := range []Stream{active, paused} {
		if stream == 0 {
			t.Fatal("cannot open PCM stream")
		}
		t.Cleanup(func() { _ = stream.Close() })
		stream.SetVolume(0)
		stream.Start()
	}
	h.get().doWork()
	paused.Pause(true)
	source := active.get().source
	if source.State() != openal.Playing || paused.get().source.State() != openal.Paused {
		t.Fatal("focus fixture needs playing and independently paused sources")
	}
	if !h.SetPlaybackPaused(true) {
		t.Skip("OpenAL playback device does not support pausing output")
	}
	t.Cleanup(func() { h.SetPlaybackPaused(false) })
	cursor := source.Geti(openal.AlSampleOffset)
	stats := h.PlaybackStats()
	for range 8 {
		time.Sleep(10 * time.Millisecond)
		h.get().doWork()
	}
	if got := source.Geti(openal.AlSampleOffset); got != cursor {
		t.Fatalf("unfocused source advanced from %d to %d", cursor, got)
	}
	if got := h.PlaybackStats(); got != stats {
		t.Fatalf("unfocused device serviced audio buffers: %+v -> %+v", stats, got)
	}
	if !h.SetPlaybackPaused(false) {
		t.Fatal("cannot resume OpenAL output")
	}
	deadline := time.Now().Add(500 * time.Millisecond)
	for source.Geti(openal.AlSampleOffset) == cursor && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := source.Geti(openal.AlSampleOffset); got == cursor {
		t.Fatal("focused playback did not resume")
	}
	if got := paused.get().source.State(); got != openal.Paused {
		t.Fatalf("independently paused stream became %v on focus gain", got)
	}
}

func TestOpenALMilesMusicRefillsBetweenTicksAndReleasesOnFocusLoss(t *testing.T) {
	h := openPlaybackTestDriver(t)
	d := h.get()
	// Drive only the explicit frame service.
	d.serviceTimer.Stop()
	s := h.OpenMusicStream(silentPlaybackWAV(t, 2*time.Second))
	if s == 0 {
		t.Fatal("cannot open Miles PCM music")
	}
	t.Cleanup(func() { _ = s.Close() })
	s.Start()
	ServiceTimers()
	if d.mixer.used != 0 {
		t.Fatal("timer service refilled the queue with the driver timer stopped")
	}
	Serve()
	pos := s.Position()
	if pos == 0 || d.mixer.used != DefaultMixLead {
		t.Fatalf("frame service did not fill the music queue: position=%d, queued=%d", pos, d.mixer.used)
	}
	s.Pause(true)
	Serve()
	if s.Status() != SampleStatusPaused || s.Position() != pos || d.mixer.output.source.State() == openal.Paused {
		t.Fatalf("Miles pause: status=%d position=%d source=%v", s.Status(), s.Position(), d.mixer.output.source.State())
	}
	s.Pause(false)
	if !h.SetPlaybackPaused(true) {
		t.Skip("OpenAL playback device does not support pausing output")
	}
	Serve()
	if got := s.Position(); got != pos || d.mixer.used != 0 {
		t.Fatalf("focus release: position=%d, want %d, queued=%d", got, pos, d.mixer.used)
	}
	if !h.SetPlaybackPaused(false) {
		t.Fatal("cannot resume OpenAL output")
	}
	Serve()
	if got := s.Position(); got <= pos || d.mixer.used != DefaultMixLead {
		t.Fatalf("focus gain did not refill from %d: position=%d, queued=%d", pos, got, d.mixer.used)
	}
}

func TestOpenALFlushEffectsKeepsPartiallyPlayedMusic(t *testing.T) {
	h := openPlaybackTestDriver(t)
	d := h.get()
	d.serviceTimer.Stop()
	music := h.OpenMusicStream(silentPlaybackWAV(t, 2*time.Second))
	effect := h.AllocateMixedSample()
	if music == 0 || effect == 0 {
		t.Fatal("cannot open shared music and effects")
	}
	t.Cleanup(func() { _ = music.Close() })
	t.Cleanup(effect.Release)
	music.Start()
	effect.SetType(SampleFormat16Bit, 0)
	effect.SetPlaybackRate(milesPlaybackRate_431212)
	effect.LoadBuffer(0, make([]byte, DefaultMixLead*milesMixFrames_2100E145*2))
	played := effect.MixedPlayback()
	Serve()
	m := d.mixer
	const heardFrames = 45
	m.output.source.Pause()
	m.output.source.SetOffsetSamples(heardFrames)
	pos := music.Position()

	effect.Init()
	h.FlushMixedOutput()

	if got := music.Position(); got != pos || m.used != DefaultMixLead || !m.streams[m.head].used {
		t.Fatalf("flush did not keep queued music: position=%d want=%d, queued=%d", got, pos, m.used)
	}
	if got := m.streams[m.head].skipped; got != 2*heardFrames {
		t.Fatalf("flush skipped %d interleaved samples, want %d", got, 2*heardFrames)
	}
	if got := played.discarded; got != DefaultMixLead*milesMixFrames_2100E145 {
		t.Fatalf("flushed effect frames = %d", got)
	}
}

func TestOpenALDialogMixesWithMusic(t *testing.T) {
	h := openPlaybackTestDriver(t)
	h.get().serviceTimer.Stop()
	music := h.OpenMusicStream(silentPlaybackWAV(t, time.Second))
	if music == 0 {
		t.Fatal("cannot open music fixture")
	}
	t.Cleanup(func() { _ = music.Close() })
	path := filepath.Join(t.TempDir(), "line.wav")
	if err := os.WriteFile(path, mp3FrameWAV(t, 0), 0600); err != nil {
		t.Fatal(err)
	}
	dialog := h.OpenDialogStream(path)
	if dialog == 0 {
		t.Fatal("cannot open MP3 dialog fixture")
	}
	t.Cleanup(func() { _ = dialog.Close() })
	dialog.SetVolume(0)
	dialog.Start()
	music.Start()
	Serve()

	if dialog.get().source != 0 || dialog.Position() == 0 {
		t.Fatal("dialog must use the shared mixer and advance its encoded cursor")
	}
	stats := h.PlaybackStats()
	if stats.DialogStreamsOpened != 1 || stats.DialogBuffersQueued == 0 || stats.StreamBuffersQueued != DefaultMixLead {
		t.Fatalf("shared music and dialog output counters = %+v", stats)
	}
}

func TestOpenALMixedFocusReleaseDiscardsQueuedOutput(t *testing.T) {
	h := openPlaybackTestDriver(t)
	d := h.get()
	active, ended, paused := h.AllocateMixedSample(), h.AllocateMixedSample(), h.AllocateMixedSample()
	for _, voice := range []Sample{active, ended, paused} {
		if voice == 0 {
			t.Fatal("cannot allocate mixed focus fixture")
		}
		t.Cleanup(voice.Release)
	}

	active.SetType(SampleFormatMonoADPCM, 0)
	active.SetPlaybackRate(16000)
	if !active.LoadOneShot(make([]byte, 6*256)) {
		t.Fatal("cannot submit active ADPCM sample")
	}
	for _, voice := range []Sample{ended, paused} {
		voice.SetType(SampleFormat16Bit, 0)
		voice.SetPlaybackRate(milesPlaybackRate_431212)
		if !voice.LoadOneShot(make([]byte, 2*61)) {
			t.Fatal("cannot submit short PCM sample")
		}
	}
	paused.Stop()
	d.doWork()

	s := active.get()
	cursor, rate, decoder := s.buffers[0].pos, s.rateState, s.mixedADPCM
	activeQueued, _, _ := active.MixedPlayback().Progress()
	endedPlayback := ended.MixedPlayback()
	if queued, _, finished := endedPlayback.Progress(); queued != 61 || !finished ||
		cursor == 0 || d.mixer.used != DefaultMixLead || active.Status() != SampleStatusPlaying {
		t.Fatalf("focus release fixture needs both an active sample and a queued ending, got cursor=%d lead=%d ending=%d/%t",
			cursor, d.mixer.used, queued, finished)
	}
	if !h.SetPlaybackPaused(true) {
		t.Skip("OpenAL playback device does not support pausing output")
	}
	t.Cleanup(func() { h.SetPlaybackPaused(false) })
	d.doWork()
	if active.Status() != SampleStatusDeviceReleased || ended.Status() != SampleStatusDone || paused.Status() != SampleStatusPaused {
		t.Fatalf("sample statuses after device release: active=%d ended=%d paused=%d", active.Status(), ended.Status(), paused.Status())
	}
	if d.mixer.used != 0 || h.PlaybackStats().PlayingSources != 0 {
		t.Fatalf("device release kept queued effects: lead=%d stats=%+v", d.mixer.used, h.PlaybackStats())
	}
	if s.buffers[0].pos != cursor || s.rateState != rate || s.mixedADPCM != decoder {
		t.Fatal("device release changed the active sample's input or decoder position")
	}
	if !h.SetPlaybackPaused(false) {
		t.Fatal("cannot resume the mixed output device")
	}
	if active.Status() != SampleStatusPlaying || ended.Status() != SampleStatusDone || paused.Status() != SampleStatusPaused {
		t.Fatalf("sample statuses after device acquire: active=%d ended=%d paused=%d", active.Status(), ended.Status(), paused.Status())
	}
	if s.buffers[0].pos != cursor || s.rateState != rate || s.mixedADPCM != decoder {
		t.Fatal("device acquire changed the active sample's input or decoder position")
	}
	_, endedPlayed, _ := endedPlayback.Progress()
	d.doWork()
	if submitted, _, _ := active.MixedPlayback().Progress(); submitted <= activeQueued || s.buffers[0].pos <= cursor {
		t.Fatalf("active sample did not continue from its stored input: submitted=%d cursor=%d", submitted, s.buffers[0].pos)
	}
	if queued, played, finished := endedPlayback.Progress(); queued != 61 || played != endedPlayed || !finished {
		t.Fatalf("device acquire replayed the discarded ending: submitted=%d played=%d ended=%t", queued, played, finished)
	}
}

func TestOpenALShortStreamDrain(t *testing.T) {
	h := openPlaybackTestDriver(t)
	s := h.OpenStream(silentPlaybackWAV(t, 40*time.Millisecond))
	if s == 0 {
		t.Fatal("cannot open short PCM stream")
	}
	t.Cleanup(func() { _ = s.Close() })
	s.SetVolume(0)
	s.Start()
	h.get().doWork()
	if got := s.get().source.State(); got != openal.Playing {
		t.Fatalf("short source = %v, want Playing even after decoder EOF", got)
	}
	if got := s.Status(); got != 4 {
		t.Fatalf("draining stream status = %d, want 4", got)
	}
	deadline := time.Now().Add(2 * time.Second)
	for s.Status() == 4 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		h.get().doWork()
	}
	if got := s.Status(); got != 2 {
		t.Fatalf("finished stream status = %d, want 2", got)
	}
	stats := h.PlaybackStats()
	if !stats.Native || stats.StreamSources != 1 || stats.StreamBuffersQueued == 0 || stats.StreamBuffersProcessed != stats.StreamBuffersQueued {
		t.Fatalf("short stream did not drain on the hardware: %+v", stats)
	}
	if got := openal.Err(); got != nil {
		t.Fatalf("playback error: %v", got)
	}
}

func loadSilentPlaybackSample(t *testing.T, sample Sample, stereo bool, blocks int) {
	t.Helper()
	sample.Init()
	format := int32(5)
	if stereo {
		format = 7
	}
	sample.SetType(format, 0)
	sample.SetADPCMBlockSize(256)
	sample.SetPlaybackRate(22050)
	sample.SetVolume(0)
	// Zero ADPCM predictors, indices and nibbles decode to silent PCM.
	if !sample.LoadOneShot(make([]byte, 256*blocks)) {
		t.Fatal("sample has no ready input buffer")
	}
}

func TestOpenALSampleRateChangePreservesQueuedAudio(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("cannot allocate native sample")
	}
	defer voice.Release()
	const blockSize = 1024
	voice.SetType(SampleFormatStereoADPCM, 0)
	voice.SetADPCMBlockSize(blockSize)
	voice.SetPlaybackRate(22050)
	voice.SetVolume(0)
	if !voice.LoadOneShot(make([]byte, blockSize*16)) {
		t.Fatal("cannot submit silent ADPCM")
	}
	driver.get().doWork()
	sample := voice.get()
	start := driver.PlaybackStats()
	if start.SampleBuffersQueued != 4 {
		t.Fatalf("need a full queue before changing rate: %+v", start)
	}

	for _, rate := range []int{11025, 44100} {
		voice.SetPlaybackRate(rate)
		deadline := time.Now().Add(2 * time.Second)
		for sample.processedBuffers() == 0 && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		processed := sample.processedBuffers()
		if processed == 0 || processed >= len(sample.hwbuf) {
			t.Fatalf("need a partially drained queue, got %d processed", processed)
		}
		driver.get().doWork()
		after := driver.PlaybackStats()
		if after.SampleBuffersQueued <= start.SampleBuffersQueued || !sample.IsPlaying() {
			t.Fatalf("at %d Hz the previous queue did not accept more output: before=%+v after=%+v", rate, start, after)
		}
		start = after
	}
}

func TestOpenALSamplePansInFront(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("cannot allocate a native playback sample")
	}
	t.Cleanup(voice.Release)
	source := openal.Source(*voice.GetSource())
	for _, sample := range []struct {
		pan int
		x   float32
	}{
		{31, -0.5},
		{63, 0},
		{95, 0.5},
	} {
		voice.SetPan(sample.pan)
		x, y, z := source.Get3f(openal.AlPosition)
		if x != sample.x || y != 0 || z >= 0 {
			t.Errorf("pan %d: position=(%g,%g,%g), want x=%g on the front semicircle", sample.pan, x, y, z, sample.x)
		}
	}
}

func TestOpenALSamplePCMFormats(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("cannot allocate native PCM sample")
	}
	defer voice.Release()
	const frames = 1103 // Two full 20ms chunks and one partial chunk.
	for _, tc := range []struct {
		name       string
		format     int32
		frameBytes int
	}{
		{"mono-pcm8", 0, 1},
		{"stereo-pcm8", SampleFormatStereo, 2},
		{"mono-pcm16", SampleFormat16Bit, 2},
		{"stereo-pcm16", SampleFormatStereo | SampleFormat16Bit, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			voice.Init()
			voice.SetType(tc.format, 0)
			voice.SetPlaybackRate(22050)
			voice.SetVolume(0)
			before := driver.PlaybackStats()
			var ended int
			voice.RegisterEOSCallback(func() { ended++ })
			if !voice.LoadOneShot(make([]byte, frames*tc.frameBytes)) {
				t.Fatal("cannot start native PCM sample")
			}
			deadline := time.Now().Add(2 * time.Second)
			for voice.Status() != SampleStatusDone && time.Now().Before(deadline) {
				driver.get().doWork()
				time.Sleep(5 * time.Millisecond)
			}
			after := driver.PlaybackStats()
			if voice.Status() != SampleStatusDone || ended != 1 || after.SampleBuffersQueued-before.SampleBuffersQueued != 3 ||
				after.SampleBuffersProcessed-before.SampleBuffersProcessed != 3 {
				t.Fatalf("PCM did not play all three chunks and end once: status=%d eos=%d before=%+v after=%+v", voice.Status(), ended, before, after)
			}
		})
	}
}

func TestOpenALSampleServiceUsesDriverSlotOrder(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	allocate := func() Sample {
		t.Helper()
		voice := driver.AllocateSample()
		if voice == 0 {
			t.Fatal("cannot allocate sample")
		}
		t.Cleanup(voice.Release)
		return voice
	}
	first, unused, later := allocate(), allocate(), allocate()
	unused.Release()
	second := allocate()
	if second.get().driverSlot != 1 {
		t.Fatalf("replacement used slot %d, want the lowest free slot 1", second.get().driverSlot)
	}

	var trace []int
	start := func(voice Sample) {
		loadSilentPlaybackSample(t, voice, false, 1)
		voice.RegisterEOBCallback(func() {
			trace = append(trace, voice.get().driverSlot)
		})
	}
	start(first)
	start(second)
	first.RegisterEOBCallback(func() {
		trace = append(trace, 0)
		later.Release()
		start(allocate())
	})
	driver.get().doWork()
	if !slices.Equal(trace, []int{0, 1, 2}) {
		t.Fatalf("callbacks visited %v, want ascending slots including the new sample", trace)
	}
}

func TestOpenALSampleEndNotifiesCurrentCallbacks(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("cannot allocate sample")
	}
	defer voice.Release()
	loadSilentPlaybackSample(t, voice, false, 1)
	voice.Stop()
	voice.SetUserData("owner")
	var callbacks []string
	voice.RegisterEOBCallback(func() {
		if voice.UserData() != "owner" || voice.get().status.Load() != SampleStatusDone {
			t.Fatal("the paused sample must become done with its handle still registered")
		}
		callbacks = append(callbacks, "eob")
		voice.RegisterEOSCallback(func() {
			if voice.UserData() != "owner" {
				t.Fatal("EOS must also see the live sample handle")
			}
			callbacks = append(callbacks, "replacement-eos")
		})
	})
	voice.RegisterEOSCallback(func() { t.Fatal("the old EOS callback was replaced by EOB") })
	voice.End()
	voice.End()
	if !slices.Equal(callbacks, []string{"eob", "replacement-eos"}) || voice.UserData() != "owner" {
		t.Fatalf("explicit end lost its owner or delivered the wrong callbacks: %v", callbacks)
	}
	voice.Release()
	voice.Release()
	if voice.get() != nil || driver.PlaybackStats().SampleSources != 0 {
		t.Fatal("release retained the ended sample")
	}
}

func TestOpenALMilesDriverSharesSampleSlotsWithStreams(t *testing.T) {
	path := silentPlaybackWAV(t, time.Second)
	driver := openPlaybackTestDriver(t)
	if first := driver.AllocateMixedSample(); first == 0 || first.get().driverSlot != 0 {
		t.Fatalf("first effect did not allocate slot 0: %v", first)
	}
	if music := driver.OpenMusicStream(path); music == 0 || music.get().driverSlot != 1 {
		t.Fatalf("first stream did not allocate slot 1: %v", music)
	}

	var reusable Sample
	for slot := 2; slot < 64; slot++ {
		s := driver.AllocateMixedSample()
		if s == 0 || s.get().driverSlot != slot {
			t.Fatalf("cannot allocate effect in slot %d: %v", slot, s)
		}
		if slot == 10 {
			reusable = s
		}
	}
	if driver.AllocateSample() != 0 || driver.OpenDialogStream(path) != 0 {
		t.Fatal("the full Miles pool admitted an additional effect or stream")
	}

	reusable.SetUserDataWord(3, 321)
	reusable.SetUserDataWord(4, 123)
	reusable.Release()
	dialog := driver.OpenDialogStream(path)
	if dialog == 0 || dialog.get().driverSlot != 10 {
		t.Fatalf("the dialog did not obtain the released sample slot: %v", dialog)
	}
	if driver.AllocateMixedSample() != 0 {
		t.Fatal("the dialog did not reserve the sample slot")
	}
	if err := dialog.Close(); err != nil {
		t.Fatal(err)
	}
	voice := driver.AllocateMixedSample()
	if voice == 0 || voice.get().driverSlot != 10 {
		t.Fatalf("the effect did not obtain the released dialog slot: %v", voice)
	}
	if word, ok := voice.UserDataWord(3); word != 321 || !ok {
		t.Fatalf("the dialog changed an unrelated user word: (%d, %t)", word, ok)
	}
	if word, ok := voice.UserDataWord(4); word != 0 || ok {
		t.Fatalf("the effect inherited the old stream owner's word: (%d, %t)", word, ok)
	}
	if stats := driver.PlaybackStats(); stats.SampleSources != 63 || stats.StreamSources != 1 {
		t.Fatalf("unexpected slot ownership after reuse: %+v", stats)
	}
}

func TestOpenALMilesOutputLeadDuringBlockingWork(t *testing.T) {
	path := silentPlaybackWAV(t, 3*time.Second)
	driver := openPlaybackTestDriver(t)
	d := driver.get()
	for _, test := range []struct {
		millis int
		lead   int
	}{
		{-1, 8}, {0, 8}, {7, 8}, {8, 1}, {63, 7}, {64, 8},
		{300, 37}, {500, 62}, {800, 100}, {992, 124}, {1000, 124},
	} {
		driver.SetBlockingWorkMixLead(test.millis)
		if d.mixLead != test.lead {
			t.Errorf("request %d ms queued lead %d, want %d", test.millis, d.mixLead, test.lead)
		}
	}

	music := driver.OpenMusicStream(path)
	if music == 0 {
		t.Fatal("cannot allocate music stream")
	}
	music.Start()
	driver.SetBlockingWorkMixLead(500)
	d.doWork()
	if d.mixer.used != 62 || driver.PlaybackStats().StreamBuffersQueued != 62 {
		t.Fatalf("a 500 ms request queued %d fragments: %+v", d.mixer.used, driver.PlaybackStats())
	}

	before := music.Position()
	driver.SetBlockingWorkMixLead(0)
	d.doWork()
	if d.mixer.used <= DefaultMixLead || music.Position() != before {
		t.Fatalf("normal service discarded or extended the existing lead: %d fragments, cursor %d to %d",
			d.mixer.used, before, music.Position())
	}

	driver.SetBlockingWorkMixLead(1000)
	d.doWork()
	if d.mixer.used != 124 {
		t.Fatalf("the full ring lead = %d, want 124", d.mixer.used)
	}
}

func TestOpenALMixedFlushDuringEffectCallbackKeepsEarlierStream(t *testing.T) {
	path := silentPlaybackWAV(t, time.Second)
	driver := openPlaybackTestDriver(t)
	music := driver.OpenMusicStream(path)
	effect := driver.AllocateMixedSample()
	if music == 0 || effect == 0 {
		t.Fatal("cannot allocate the music and effect slots")
	}
	music.Start()
	effect.SetPlaybackRate(milesPlaybackRate_431212)
	if !effect.LoadOneShot([]byte{128}) {
		t.Fatal("cannot load a single-frame effect")
	}
	effect.RegisterEOSCallback(driver.FlushMixedOutput)
	driver.get().doWork()
	if stats := driver.PlaybackStats(); stats.StreamBuffersQueued != 1 || stats.SampleBuffersQueued != 0 {
		t.Fatalf("the effect flush lost the stream's contribution: %+v", stats)
	}
}

func TestOpenALDriverCloseFromSampleEndCallback(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	first, second := driver.AllocateSample(), driver.AllocateSample()
	if first == 0 || second == 0 {
		t.Fatal("cannot allocate both samples")
	}
	loadSilentPlaybackSample(t, first, false, 1)
	loadSilentPlaybackSample(t, second, false, 1)
	firstEnded := false
	second.RegisterEOSCallback(func() {
		t.Error("driver teardown invoked the second sample's EOS")
	})
	first.RegisterEOSCallback(func() {
		firstEnded = true
		if err := driver.Close(); err != nil {
			t.Errorf("driver close during an explicit end callback: %v", err)
		}
		if driver.AllocateSample() != 0 {
			t.Fatal("allocated another source after driver teardown")
		}
	})
	first.End()
	if !firstEnded || first.get() != nil || second.get() != nil {
		t.Fatal("driver teardown did not release both samples")
	}
}

func TestOpenALWaveStereoBalanceOnPlayingSample(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("cannot allocate a native playback sample")
	}
	loadSilentPlaybackSample(t, voice, true, 16)
	voice.SetVolume(127)
	driver.get().doWork()
	sample := voice.get()
	if sample.right.source == 0 || sample.source.State() != openal.Playing || sample.right.source.State() != openal.Playing {
		t.Fatal("both speakers must start together")
	}
	queued := sample.source.BuffersQueued()
	for _, tc := range []struct {
		pan         int
		left, right float32
	}{
		{31, 2047.0 / 2048, 984.0 / 2048},
		{63, 1, 1},
		{64, 1, 1},
		{95, 1016.0 / 2048, 2047.0 / 2048},
		{127, 0, 2047.0 / 2048},
	} {
		voice.SetPan(tc.pan)
		if left, right := voice.OutputGains(); left != tc.left || right != tc.right {
			t.Fatalf("pan %d: left/right gains %g/%g, want %g/%g", tc.pan, left, right, tc.left, tc.right)
		}
		if sample.source.BuffersQueued() != queued || sample.right.source.BuffersQueued() != queued {
			t.Fatalf("pan %d replaced either playing buffer queue", tc.pan)
		}
	}
	voice.SetVolume(120)
	voice.SetPan(67)
	if left, right := voice.OutputGains(); left != 1800.0/2048 || right != 1920.0/2048 {
		t.Fatalf("live gain and pan = %g/%g, want the Miles scales 1800/1920", left, right)
	}

	buffers := append(append([]openal.Buffer(nil), sample.ownedBuffers...), sample.right.ownedBuffers...)
	voice.Release()
	assertNativeCloseBuffersDeleted(t, buffers)
}

func TestOpenALSamplePlaybackStats(t *testing.T) {
	for _, stereo := range []bool{false, true} {
		name := "mono"
		if stereo {
			name = "stereo"
		}
		t.Run(name, func(t *testing.T) {
			h := openPlaybackTestDriver(t)
			sample := h.AllocateSample()
			if sample == 0 {
				t.Fatal("cannot allocate sample")
			}
			loadSilentPlaybackSample(t, sample, stereo, 8)
			h.get().doWork()
			if got := sample.get().source.State(); got != openal.Playing {
				t.Fatalf("sample source = %v, want Playing", got)
			}
			deadline := time.Now().Add(2 * time.Second)
			for sample.Status() == 4 && time.Now().Before(deadline) {
				time.Sleep(10 * time.Millisecond)
				h.get().doWork()
			}
			stats := h.PlaybackStats()
			if sample.Status() != 2 || !stats.Native || stats.SampleSources != 1 || stats.SampleBuffersQueued != 8 || stats.SampleBuffersProcessed != 8 {
				t.Fatalf("sample did not finish eight native buffers: %+v", stats)
			}
			sample.Release()
			if got := h.PlaybackStats(); got.SampleSources != 0 || got.SampleBuffersProcessed != 8 {
				t.Fatalf("sample release lost or duplicated playback history: %+v", got)
			}
			if got := openal.Err(); got != nil {
				t.Fatalf("sample playback error: %v", got)
			}
		})
	}
}

func TestOpenALPlaybackStatsExcludeDiscardedBuffers(t *testing.T) {
	path := silentPlaybackWAV(t, time.Second)
	h := openPlaybackTestDriver(t)
	sample := h.AllocateSample()
	if sample == 0 {
		t.Fatal("cannot allocate sample")
	}
	loadSilentPlaybackSample(t, sample, false, 32)
	h.get().doWork()
	sample.get().source.Pause()
	before := h.PlaybackStats()
	sample.Init()
	if got := h.PlaybackStats(); got.SampleBuffersProcessed != before.SampleBuffersProcessed {
		t.Fatalf("discarded effect buffers counted as playback: before=%+v after=%+v", before, got)
	}
	s := h.OpenStream(path)
	if s == 0 {
		t.Fatal("cannot open stream")
	}
	s.SetVolume(0)
	s.Start()
	h.get().doWork()
	s.Pause(true)
	before = h.PlaybackStats()
	s.SetPosition(0)
	if got := h.PlaybackStats(); got.StreamBuffersProcessed != before.StreamBuffersProcessed {
		t.Fatalf("discarded stream buffers counted as playback: before=%+v after=%+v", before, got)
	}
	if got := openal.Err(); got != nil {
		t.Fatalf("discard error: %v", got)
	}
}

func TestOpenALPlaybackStatsExcludeExternalMovieBuffers(t *testing.T) {
	h := openPlaybackTestDriver(t)
	sample := h.AllocateSample()
	if sample == 0 {
		t.Fatal("cannot allocate sample")
	}
	source := openal.Source(*sample.GetSource())
	buffers := openal.NewBuffers(1)
	defer buffers.Delete()
	buffers[0].SetDataInt16(openal.FormatMono16, make([]int16, 2205), 22050)
	source.QueueBuffer(buffers[0])
	source.Play()
	deadline := time.Now().Add(2 * time.Second)
	for source.State() == openal.Playing && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if source.BuffersProcessed() != 1 {
		t.Fatal("external movie buffer did not finish")
	}
	if got := h.PlaybackStats(); got.SampleBuffersProcessed != 0 || got.SampleBuffersQueued != 0 {
		t.Fatalf("external movie source counted as effect playback: %+v", got)
	}
	sample.Release()
	if got := h.PlaybackStats(); got.SampleBuffersProcessed != 0 {
		t.Fatalf("external source release counted as effect playback: %+v", got)
	}
	if got := openal.Err(); got != nil {
		t.Fatalf("external source error: %v", got)
	}
}

func TestOpenALStreamCloseReleasesSource(t *testing.T) {
	h := openPlaybackTestDriver(t)
	path := silentPlaybackWAV(t, time.Second)
	for i := 0; i < 32; i++ {
		s := h.OpenStream(path)
		if s == 0 {
			t.Fatalf("cannot open stream %d", i)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		if s.get() != nil || h.PlaybackStats().StreamSources != 0 {
			t.Fatalf("closed stream %d retains its decoder/source or driver link", i)
		}
		if err := s.Close(); err != nil {
			t.Fatalf("repeated close: %v", err)
		}
	}
	if got := openal.Err(); got != nil {
		t.Fatalf("close error: %v", got)
	}
}

func TestOpenALDriverCloseReleasesHandles(t *testing.T) {
	h := openPlaybackTestDriver(t)
	s := h.OpenStream(silentPlaybackWAV(t, time.Second))
	sample := h.AllocateSample()
	if s == 0 || sample == 0 {
		t.Fatal("cannot allocate stream and sample")
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if h.get() != nil || s.get() != nil || sample.get() != nil {
		t.Fatal("closed driver retains native playback handles")
	}
	if got := h.PlaybackStats(); got != (PlaybackStats{}) {
		t.Fatalf("closed driver retained playback stats: %+v", got)
	}
	if err := h.Close(); err != nil {
		t.Fatalf("repeated driver close: %v", err)
	}
}

func TestOpenALShutdownReleasesHandles(t *testing.T) {
	h := openPlaybackTestDriver(t)
	driverTimer := h.get().serviceTimer
	audioTimers.Lock()
	state := audioTimers.timer(driverTimer)
	audioTimers.Unlock()
	if state == nil || state.periodUS != 10_000 {
		t.Fatalf("digital driver timer = %+v, want a 10000 μs period", state)
	}
	s := h.OpenStream(silentPlaybackWAV(t, time.Second))
	sample := h.AllocateSample()
	timer := RegisterTimer(func(uint32) {})
	timer.SetFrequency(30)
	timer.Start()
	Shutdown()
	audioTimers.Lock()
	timerAlive := audioTimers.timer(timer) != nil || audioTimers.timer(driverTimer) != nil
	audioTimers.Unlock()
	if h.get() != nil || s.get() != nil || sample.get() != nil || timerAlive {
		t.Fatal("shutdown retains native playback or timer handles")
	}
	Shutdown()
}
