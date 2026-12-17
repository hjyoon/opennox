//go:build !server

package ail

import (
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/timshannon/go-openal/openal"
)

// Every input block is valid in its declared IMA ADPCM channel layout. In a
// mono block, byte6 is payload0x93, not a right-channel header index147.
func sampleReuseADPCM(t *testing.T, stereo bool, blocks int) []byte {
	t.Helper()
	data := make([]byte, 1024*blocks)
	for off := 0; off < len(data); off += 1024 {
		binary.LittleEndian.PutUint16(data[off:], 1000)
		data[off+2] = 7
		if stereo {
			binary.LittleEndian.PutUint16(data[off+4:], 2000)
			data[off+6] = 5
		} else {
			data[off+6] = 147
		}
		var pcm []int16
		if stereo {
			pcm = decodeADPCMStereo(nil, data[off:off+1024])
		} else {
			pcm = decodeADPCMMono(nil, data[off:off+1024])
		}
		want := 2041
		if stereo {
			want = 2034
		}
		if len(pcm) != want {
			t.Fatalf("valid source block values=%d want=%d", len(pcm), want)
		}
	}
	return data
}

func TestOpenALSampleReuseDoesNotDecodePreviousFormat(t *testing.T) {
	const child = "NOX_TEST_ADPCM_SAMPLE_REUSE_CHILD"
	mode := os.Getenv(child)
	if mode == "" {
		if os.Getenv("NOX_TEST_OPENAL") != "true" {
			t.Skip("set NOX_TEST_OPENAL=true for native sample reuse")
		}
		for _, mode := range []string{"mono-stereo", "stereo-mono", "mono-mono", "stereo-stereo"} {
			t.Run(mode, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestOpenALSampleReuseDoesNotDecodePreviousFormat$", "-test.v")
				cmd.Dir = t.TempDir()
				for _, kv := range os.Environ() {
					k, _, _ := strings.Cut(kv, "=")
					if k == child || strings.HasPrefix(k, "NOX_E2E") {
						continue
					}
					cmd.Env = append(cmd.Env, kv)
				}
				cmd.Env = append(cmd.Env, child+"="+mode)
				out, err := cmd.CombinedOutput()
				t.Logf("%s", out)
				if err != nil {
					t.Fatalf("actual sample reuse %s: %v", mode, err)
				}
			})
		}
		return
	}
	parts := strings.Split(mode, "-")
	if len(parts) != 2 {
		t.Fatal("mode")
	}
	oldStereo, newStereo := parts[0] == "stereo", parts[1] == "stereo"
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("native sample")
	}
	defer voice.Release()
	configure := func(stereo bool) {
		voice.Init()
		format := int32(5)
		if stereo {
			format = 7
		}
		voice.SetType(format, 0)
		voice.SetADPCMBlockSize(1024)
		voice.SetPlaybackRate(22050)
		voice.SetVolume(0)
	}
	configure(oldStereo)
	first, second := sampleReuseADPCM(t, oldStereo, 8), sampleReuseADPCM(t, oldStereo, 1)
	if ready := voice.BufferReady(); ready != 0 {
		t.Fatal("first old buffer")
	}
	voice.LoadBuffer(0, first)
	if ready := voice.BufferReady(); ready != 1 {
		t.Fatal("second old buffer")
	}
	voice.LoadBuffer(1, second)
	driver.get().doWork()
	old := voice.get()
	if old.buffers[0].pos == 0 || len(old.buffers[1].buf) == 0 || old.buffers[1].pos != 0 || old.source.BuffersQueued() != 4 {
		t.Fatal("old playback must retain an unconsumed second input and four real queued buffers")
	}
	queued := driver.PlaybackStats().SampleBuffersQueued
	configure(newStereo)
	if old.source.BuffersQueued() != 0 {
		t.Fatal("reinitialization retained old hardware buffers")
	}
	if old.buffers[0].buf != nil || old.buffers[1].buf != nil {
		t.Fatal("reinitialization retained old encoded blocks")
	}
	if ready := voice.BufferReady(); ready != 0 {
		t.Fatal("first new buffer")
	}
	voice.LoadBuffer(0, sampleReuseADPCM(t, newStereo, 1))
	// A stale mono block has 147 in byte six, where stereo stores its
	// right-channel index. The empty-slot assertion keeps this a queue test.
	driver.get().doWork()
	if delta := driver.PlaybackStats().SampleBuffersQueued - queued; delta != 1 {
		t.Fatalf("new generation submitted%d blocks, want only its one new block", delta)
	}
	if old.buffers[0].buf != nil || old.buffers[1].buf != nil {
		t.Fatal("completed/newly-reset inputs retain old bytes")
	}
	if err := openal.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("reuse=%s native=%+v; old queue discarded, new block decoded in its declared format", mode, driver.PlaybackStats())
}

func TestOpenALSampleInitResetsPlaybackConfiguration(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("native sample")
	}
	defer voice.Release()
	sample := voice.get()
	checkDefaults := func(stage string) {
		t.Helper()
		if sample.format != 0 || sample.playbackRate != 11025 || sample.blockSize != 256 ||
			sample.volume != 127 || sample.pan != 64 || voice.Status() != SampleStatusDone {
			t.Fatalf("%s: format=%d rate=%d block=%d volume=%d pan=%d status=%d", stage,
				sample.format, sample.playbackRate, sample.blockSize, sample.volume, sample.pan, voice.Status())
		}
	}
	checkDefaults("allocation")

	owner := new(int)
	voice.SetUserData(owner)
	voice.SetType(SampleFormatStereoADPCM, 0)
	voice.SetPlaybackRate(48000)
	voice.SetADPCMBlockSize(1024)
	voice.SetVolume(31)
	voice.SetPan(93)
	var callbacks int
	voice.RegisterEOBCallback(func() { callbacks++ })
	voice.RegisterEOSCallback(func() { callbacks++ })
	if !voice.LoadOneShot(sampleReuseADPCM(t, true, 1)) {
		t.Fatal("submit old sample")
	}
	voice.Init()
	checkDefaults("reinitialization")
	if voice.UserData() != owner {
		t.Fatal("reinitialization discarded the sample owner")
	}

	// Direct slot playback uses the default terminal marker in slot 1.
	voice.LoadBuffer(0, []byte{128})
	driver.get().doWork()
	if callbacks != 0 || sample.IsPlaying() || driver.PlaybackStats().SampleBuffersQueued != 1 {
		t.Fatalf("default PCM did not finish cleanly: callbacks=%d active=%t stats=%+v",
			callbacks, sample.IsPlaying(), driver.PlaybackStats())
	}

	voice.Init()
	if first, second := voice.BufferReady(), voice.BufferReady(); first != 0 || second != 1 {
		t.Fatalf("initial ready slots = %d, %d, want 0, 1", first, second)
	}
	voice.LoadBuffer(0, []byte{128})
	driver.get().doWork()
	if !sample.IsPlaying() || driver.PlaybackStats().SampleBuffersQueued != 2 {
		t.Fatal("the first BufferReady must clear the implicit terminal marker")
	}
	if err := openal.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenALMilesSampleUserWordsSurviveSlotReuse(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	first, second, owned := driver.AllocateSample(), driver.AllocateMixedSample(), driver.AllocateSample()
	if first == 0 || second == 0 || owned == 0 {
		t.Fatal("cannot allocate three samples")
	}

	left := [8]uint32{0, 1, 0x80000000, 0x7fffffff, 0xffffffff, 13, 101, 0x987fedab}
	right := [8]uint32{0x00c0ffee, 82, 0, 0x89abcdef, 72, 0x7fff0000, 88, 0xfffffffe}
	checkWords := func(h Sample, values [8]uint32, written bool) {
		t.Helper()
		for i, want := range values {
			got, ok := h.UserDataWord(uint32(i))
			if got != want || ok != written {
				t.Errorf("sample %v word %d = (%#x, %t), want (%#x, %t)", h, i, got, ok, want, written)
			}
		}
	}
	checkWords(first, [8]uint32{}, false)
	checkWords(second, [8]uint32{}, false)
	for i := range left {
		first.SetUserDataWord(uint32(i), left[i])
		second.SetUserDataWord(uint32(i), right[i])
	}
	first.SetUserData(uint32(0))
	first.Init()
	second.Init()
	checkWords(first, left, true)
	checkWords(second, right, true)
	if first.UserData() != uint32(0) {
		t.Fatal("explicitly stored zero did not round-trip")
	}

	owner := new(int)
	owned.SetUserData(owner)
	owned.SetUserDataWord(7, 0xfedcba98)
	owned.Init()
	if owned.UserData() != owner {
		t.Fatal("initialization detached the live callback owner")
	}

	loadSilentPlaybackSample(t, first, false, 1)
	loadSilentPlaybackSample(t, second, false, 1)
	second.Stop()
	for _, h := range []Sample{first, second} {
		h.RegisterEOBCallback(func() { t.Error("release invoked EOB") })
		h.RegisterEOSCallback(func() { t.Error("release invoked EOS") })
	}
	second.Release()
	first.Release()
	owned.Release()

	reusedFirst, reusedSecond, reusedOwned := driver.AllocateMixedSample(), driver.AllocateSample(), driver.AllocateSample()
	if reusedFirst == 0 || reusedSecond == 0 || reusedOwned == 0 {
		t.Fatal("cannot reallocate the samples")
	}
	if reusedFirst == first || reusedSecond == second || reusedOwned == owned {
		t.Fatal("allocation revived a released Go handle")
	}
	first.SetUserDataWord(0, 321)
	first.Release()
	checkWords(first, [8]uint32{}, false)
	checkWords(reusedFirst, left, true)
	checkWords(reusedSecond, right, true)
	if reusedOwned.UserData() != nil {
		t.Fatal("the new handle inherited a previous callback owner")
	}
	if word, ok := reusedOwned.UserDataWord(7); word != 0xfedcba98 || !ok {
		t.Fatalf("last word of reused owner slot = (%#x, %t)", word, ok)
	}
	reusedOwned.SetUserDataWord(8, 123)
	if value, ok := reusedOwned.UserDataWord(8); value != 0 || ok {
		t.Fatalf("out-of-range word = (%#x, %t)", value, ok)
	}

	if err := driver.Close(); err != nil {
		t.Fatal(err)
	}
	freshDriver := WaveOutOpen()
	if freshDriver == 0 {
		t.Fatal("cannot reopen the driver")
	}
	t.Cleanup(func() {
		if err := freshDriver.Close(); err != nil {
			t.Error(err)
		}
	})
	fresh := freshDriver.AllocateSample()
	if fresh == 0 {
		t.Fatal("cannot allocate a sample on the reopened driver")
	}
	checkWords(fresh, [8]uint32{}, false)
}

func TestOpenALSampleWithInvalidADPCMHeader(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("native sample")
	}
	defer voice.Release()
	voice.Init()
	voice.SetType(7, 0)
	voice.SetADPCMBlockSize(1024)
	voice.SetPlaybackRate(22050)
	voice.SetVolume(0)
	block := sampleReuseADPCM(t, true, 1)
	block[6] = 147
	if ready := voice.BufferReady(); ready != 0 {
		t.Fatalf("initial ready slot = %d, want 0", ready)
	}
	before := driver.PlaybackStats().SampleBuffersQueued
	voice.LoadBuffer(0, block)
	driver.get().doWork()
	if after := driver.PlaybackStats().SampleBuffersQueued; after != before+1 {
		t.Fatalf("native sample queued %d additional blocks, want 1", after-before)
	}
	if err := openal.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenALSampleCompletesOnlySubmittedBuffers(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("native sample")
	}
	defer voice.Release()
	voice.Init()
	voice.SetType(5, 0)
	voice.SetADPCMBlockSize(1024)
	voice.SetPlaybackRate(22050)
	voice.SetVolume(0)
	for i := 0; i < 2; i++ {
		if got := voice.BufferReady(); got != i {
			t.Fatal("input sequence")
		}
		voice.LoadBuffer(uint32(i), sampleReuseADPCM(t, false, 1))
	}
	driver.get().doWork()
	if stats := driver.PlaybackStats(); stats.SampleBuffersQueued != 2 {
		t.Fatalf("submitted=%d want2", stats.SampleBuffersQueued)
	}
	if s := voice.get(); s.buffers[0].buf != nil || s.buffers[1].buf != nil {
		t.Fatal("completed source slots must be empty")
	}
}

func TestOpenALSampleReadySlotAfterDrain(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("native sample")
	}
	defer voice.Release()
	voice.Init()
	voice.SetType(5, 0)
	voice.SetADPCMBlockSize(1024)
	voice.SetPlaybackRate(22050)
	voice.SetVolume(0)
	var endOfInput int
	voice.RegisterEOSCallback(func() { endOfInput++ })
	if got := voice.BufferReady(); got != 0 {
		t.Fatal("initial ready slot")
	}
	voice.LoadBuffer(0, sampleReuseADPCM(t, false, 1))
	driver.get().doWork()
	driver.get().doWork()
	if endOfInput != 0 || !voice.get().IsPlaying() {
		t.Fatal("an unsubmitted slot ended input")
	}
	if got := voice.BufferReady(); got != 1 {
		t.Fatalf("after drain current ready slot=%d want1", got)
	}
	voice.LoadBuffer(1, sampleReuseADPCM(t, false, 1))
	driver.get().doWork()
	if got := driver.PlaybackStats().SampleBuffersQueued; got != 2 {
		t.Fatalf("refill submitted=%d want2", got)
	}
	if got := voice.BufferReady(); got != 0 {
		t.Fatalf("end marker ready slot=%d, want 0", got)
	}
	voice.LoadBuffer(0, nil)
	driver.get().doWork()
	driver.get().doWork()
	if endOfInput != 1 || voice.get().IsPlaying() {
		t.Fatalf("an explicit end marker produced %d notifications, active=%t", endOfInput, voice.get().IsPlaying())
	}
}

func TestOpenALSamplePauseResume(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("native sample")
	}
	defer voice.Release()
	voice.Resume()
	if status := voice.Status(); status != SampleStatusDone {
		t.Fatalf("resume on a new sample status=%d", status)
	}
	voice.SetType(SampleFormatMonoADPCM, 0)
	voice.SetADPCMBlockSize(1024)
	voice.SetPlaybackRate(22050)
	voice.SetVolume(0)
	var ends int
	voice.RegisterEOSCallback(func() { ends++ })
	voice.RegisterEOBCallback(func() {
		if slot := voice.BufferReady(); slot >= 0 {
			voice.LoadBuffer(uint32(slot), nil)
		}
	})
	voice.LoadBuffer(uint32(voice.BufferReady()), sampleReuseADPCM(t, false, 8))
	voice.LoadBuffer(uint32(voice.BufferReady()), sampleReuseADPCM(t, false, 4))
	driver.get().doWork()
	sample := voice.get()
	pos := sample.buffers[0].pos
	queued := driver.PlaybackStats().SampleBuffersQueued
	if pos == 0 || pos >= len(sample.buffers[0].buf) || queued != 4 {
		t.Fatalf("pause fixture cursor=%d queued=%d", pos, queued)
	}
	voice.Stop()
	if voice.Status() != SampleStatusPaused || !sample.outputPlaying() {
		t.Fatal("pause should retain the already mixed output")
	}
	deadline := time.Now().Add(3 * time.Second)
	for sample.outputPlaying() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		driver.get().doWork()
	}
	if sample.outputPlaying() || sample.buffers[0].pos != pos || ends != 0 || voice.Status() != SampleStatusPaused {
		t.Fatalf("pause changed input: cursor=%d want=%d ends=%d status=%d", sample.buffers[0].pos, pos, ends, voice.Status())
	}
	if driver.SetPlaybackPaused(true) {
		t.Cleanup(func() { driver.SetPlaybackPaused(false) })
		if voice.Status() != SampleStatusPaused {
			t.Fatal("releasing the device changed an independently paused sample")
		}
		voice.Resume()
		voice.Stop()
		driver.get().doWork()
		if voice.Status() != SampleStatusDeviceReleased || sample.buffers[0].pos != pos {
			t.Fatal("resume advanced input while the device was released")
		}
		if !driver.SetPlaybackPaused(false) {
			t.Fatal("cannot reacquire OpenAL output")
		}
	} else {
		voice.Resume()
	}
	if voice.Status() != SampleStatusPlaying {
		t.Fatalf("resumed status=%d", voice.Status())
	}
	deadline = time.Now().Add(3 * time.Second)
	for voice.Status() != SampleStatusDone && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		driver.get().doWork()
	}
	stats := driver.PlaybackStats()
	if voice.Status() != SampleStatusDone || ends != 1 || stats.SampleBuffersQueued != 12 || stats.SampleBuffersProcessed != 12 {
		t.Fatalf("resume did not finish both slots once: status=%d ends=%d %+v", voice.Status(), ends, stats)
	}
}

func TestOpenALSampleResumeFromEndedSlot(t *testing.T) {
	driver := openPlaybackTestDriver(t)
	voice := driver.AllocateSample()
	if voice == 0 {
		t.Fatal("native sample")
	}
	defer voice.Release()
	voice.SetType(SampleFormatMonoADPCM, 0)
	voice.SetADPCMBlockSize(1024)
	voice.SetPlaybackRate(22050)
	voice.SetVolume(0)
	var ends int
	voice.RegisterEOSCallback(func() { ends++ })
	voice.LoadBuffer(0, sampleReuseADPCM(t, false, 6))
	voice.LoadBuffer(1, sampleReuseADPCM(t, false, 2))
	driver.get().doWork()
	voice.End()
	voice.Resume()
	deadline := time.Now().Add(3 * time.Second)
	for voice.Status() != SampleStatusDone && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		driver.get().doWork()
	}
	stats := driver.PlaybackStats()
	if voice.Status() != SampleStatusDone || ends != 2 || stats.SampleBuffersQueued != 6 || stats.SampleBuffersProcessed != 6 {
		t.Fatalf("resume from done should read only its current slot: status=%d ends=%d %+v", voice.Status(), ends, stats)
	}
}
