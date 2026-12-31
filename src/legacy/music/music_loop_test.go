//go:build !server

package music

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/env"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/timer"
)

const musicLoopChild = "NOX_TEST_MUSIC_LOOP_CHILD"

// Isolate the cached E2E backend and timer globals from other package tests.
func runMusicLoopChild(t *testing.T, mode string, extra ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMusicLoopChild$", "-test.count=1", "-test.v", "-test.timeout=85s")
	cmd.Dir = t.TempDir()
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(key, "NOX_E2E") || strings.HasPrefix(key, "ALSOFT_") || strings.HasPrefix(key, "NOX_TEST_MUSIC_") || key == "NOX_DATA" {
			continue
		}
		cmd.Env = append(cmd.Env, kv)
	}
	cmd.Env = append(cmd.Env, musicLoopChild+"="+mode)
	if mode == "mock" {
		cmd.Env = append(cmd.Env, "NOX_E2E=music-loop-state", "NOX_E2E_AUDIO=mock")
	} else {
		cmd.Env = append(cmd.Env, "ALSOFT_DRIVERS=null", "ALSOFT_CONF="+filepath.Join(cmd.Dir, "isolated-openal.ini"))
	}
	cmd.Env = append(cmd.Env, extra...)
	out, err := cmd.CombinedOutput()
	t.Logf("%s", out)
	if err != nil {
		t.Fatalf("music loop child %s: %v", mode, err)
	}
}

func TestMusicUpdatePersistsResumeAndLoopState(t *testing.T) {
	runMusicLoopChild(t, "mock")
}

func TestMusicStartWithoutDriverClearsPreviousPlayback_43D6C0(t *testing.T) {
	var tick uint64
	m := newMusicLoopModule(t, "music", 1, &tick)
	m.playingTrack_69B970.TrackIndex = 25
	*m.usingCDInstallPath_59DBE8 = 1
	*m.musicDriver_69BA8C = 0

	request := MusicState{TrackIndex: 1, Volume: 90, Position: 123}
	if m.startTrack_43D6C0(&request) {
		t.Fatal("started a track with no audio driver")
	}
	if m.playingTrack_69B970.TrackIndex != 0 || *m.usingCDInstallPath_59DBE8 != 0 || request.Position != 123 {
		t.Fatalf("after the failed start: track %d, CD path %d, requested position %d",
			m.playingTrack_69B970.TrackIndex, *m.usingCDInstallPath_59DBE8, request.Position)
	}
}

// Opt-in actual decoding/queueing on OpenAL's null device, never speakers or
// a GUI. Read-only stock input and an isolated child directory/configuration.
func TestMusicChap1NativeResumeThenFullLoop(t *testing.T) {
	path := os.Getenv("NOX_TEST_MUSIC_WAV")
	if path == "" {
		t.Skip("set NOX_TEST_MUSIC_WAV to the unchanged stock music/chap1.wav")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	runMusicLoopChild(t, "native", "NOX_TEST_MUSIC_WAV="+path)
}

func newMusicLoopModule(t *testing.T, dir string, driver ail.Driver, tick *uint64) *Module {
	t.Helper()
	oldClock := timer.PlatformTicks
	timer.PlatformTicks = func() uint64 { return *tick }
	t.Cleanup(func() { timer.PlatformTicks = oldClock })
	var enabled, ready, fallback, initialized, pending, unused1, unused2 uint32
	var actualDriver ail.Driver
	var volume timer.TimerGroup
	volume.Init()
	volumePtr := &volume
	m := NewModule(dir, &unused1, &unused2, &actualDriver, &enabled, &fallback, &initialized,
		&volume, &volumePtr, &pending, func() ail.Driver { return driver }, func() bool { return false },
		func() string { return "" }, func() uint64 { return *tick })
	m.InitPlayback_43D8E0()
	ready = *m.musicEnabled_59DBE4
	if ready != 1 || *m.musicDriver_69BA8C != driver {
		t.Fatal("fixture must use the actual initialization path")
	}
	t.Cleanup(m.CloseMusicStream_43D650)
	return m
}

func TestMusicLoopChild(t *testing.T) {
	mode := os.Getenv(musicLoopChild)
	if mode == "" {
		t.Skip("isolated music-loop subprocess only")
	}
	handles.InitHigh()
	t.Cleanup(handles.Release)
	if mode == "mock" {
		if !env.IsE2E() {
			t.Fatal("mock state test requires isolated E2E audio")
		}
		for _, slot := range []uint32{0, 1} {
			for _, position := range []uint32{0, 1, 22050, 725469} {
				t.Run(fmt.Sprintf("slot-%d/resume-%d", slot, position), func(t *testing.T) {
					var tick uint64
					m := newMusicLoopModule(t, "music", ail.Driver(handles.New()), &tick)
					m.trackSlotIndex_69BA74 = 1 - slot
					untouched := MusicBlock{Request: MusicState{TrackIndex: 29, Volume: 17, Position: 123, SavedWord12: 71}, Started: 9}
					m.trackSlots_69B980[m.trackSlotIndex_69BA74] = untouched
					m.QueueMusicRequest_43D9E0(MusicState{TrackIndex: 1, Volume: 80, Position: position, SavedWord12: 99})
					m.UpdatePlayback_43D440()
					if m.playingStream_69BA80 == 0 || m.playingTrack_69B970.Position != position {
						t.Fatal("first playback must resume at the saved position")
					}
					if got := m.trackSlots_69B980[slot]; got.Request.Position != 0 || got.Started != 1 || got.Request.TrackIndex != 1 || got.Request.Volume != 80 || got.Request.SavedWord12 != 99 {
						t.Fatalf("resume position/Started must persist in the selected block, got %+v", got)
					}
					for loop := 0; loop < 4; loop++ {
						// Mock streams report EOF; exercise the actual state1->2->0
						// transitions and startTrack_43D6C0 rather than resetting test state.
						m.UpdatePlayback_43D440()
						m.UpdatePlayback_43D440()
						m.UpdatePlayback_43D440()
						if m.playingStream_69BA80 == 0 || m.playingTrack_69B970.Position != 0 || m.trackSlots_69B980[slot].Request.Position != 0 || *m.playbackPhase_69BA70 != 1 {
							t.Fatalf("loop %d reused a stale resume position: playing=%+v block=%+v", loop, m.playingTrack_69B970, m.trackSlots_69B980[slot])
						}
					}
					if m.trackSlots_69B980[1-slot] != untouched {
						t.Fatal("inactive block changed")
					}
				})
			}
		}
		for _, index := range []uint32{0, uint32(len(trackFiles_59DA78)), ^uint32(0)} {
			t.Run(fmt.Sprintf("invalid-%d", index), func(t *testing.T) {
				var tick uint64
				m := newMusicLoopModule(t, "music", ail.Driver(handles.New()), &tick)
				m.QueueMusicRequest_43D9E0(MusicState{TrackIndex: index, Volume: 75, Position: 123})
				m.UpdatePlayback_43D440()
				if m.playingStream_69BA80 != 0 || m.trackSlots_69B980[m.trackSlotIndex_69BA74].Request.TrackIndex != 0 || *m.playbackPhase_69BA70 != 0 {
					t.Fatal("invalid music selection must be cleared in the persistent block")
				}
			})
		}
		return
	}
	if mode != "native" || env.IsE2E() || os.Getenv("ALSOFT_DRIVERS") != "null" {
		t.Fatal("native test requires OpenAL null output, not mock audio or speakers")
	}
	path := os.Getenv("NOX_TEST_MUSIC_WAV")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "chap1.wav" || len(data) != 753804 || string(data[8:16]) != "WAVEfmt " || binary.LittleEndian.Uint16(data[20:22]) != 0x11 || binary.LittleEndian.Uint16(data[22:24]) != 2 {
		t.Fatal("expected unchanged stock stereo IMA ADPCM chap1.wav")
	}
	const frames = 747519
	const rate = 22050
	const dataBytes = 753664
	if binary.LittleEndian.Uint32(data[24:28]) != rate || string(data[40:44]) != "fact" || binary.LittleEndian.Uint32(data[48:52]) != frames {
		t.Fatal("stock sample rate/fact duration mismatch")
	}
	if string(data[52:56]) != "data" || binary.LittleEndian.Uint32(data[56:60]) != dataBytes {
		t.Fatal("stock compressed data chunk mismatch")
	}
	before := sha256.Sum256(data)
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	driver := ail.WaveOutOpen()
	if driver == 0 {
		t.Fatal("cannot open actual OpenAL null device")
	}
	t.Cleanup(func() {
		if err := driver.Close(); err != nil {
			t.Error(err)
		}
	})
	var tick uint64
	// The child's directory is empty. Only the fallback path can reach
	// the supplied file. The dialog guard must run before the path lookup.
	t.Run("install-file-fallback", func(t *testing.T) {
		m := newMusicLoopModule(t, ".", driver, &tick)
		request := MusicState{TrackIndex: 1, Volume: 50}
		blocked, lookups := true, 0
		m.dialogBlocksCDFallback = func() bool { return blocked }
		m.LegacyCDInstallPath_413890 = func() string {
			lookups++
			return filepath.Dir(path)
		}
		if m.startTrack_43D6C0(&request) || lookups != 0 || *m.usingCDInstallPath_59DBE8 != 0 {
			t.Fatal("blocked fallback reached the install directory")
		}
		blocked = false
		if !m.startTrack_43D6C0(&request) || lookups != 1 || *m.usingCDInstallPath_59DBE8 != 1 {
			t.Fatal("missing local file did not fall back to the install directory")
		}
	})
	m := newMusicLoopModule(t, filepath.Dir(path), driver, &tick)
	const savedBytePosition = dataBytes - 22050
	const resumedBlock = 731136
	m.QueueMusicRequest_43D9E0(MusicState{TrackIndex: 1, Volume: 50, Position: savedBytePosition})
	m.UpdatePlayback_43D440()
	if m.playingTrack_69B970.Position != savedBytePosition || m.trackSlots_69B980[m.trackSlotIndex_69BA74].Request.Position != 0 || m.trackSlots_69B980[m.trackSlotIndex_69BA74].Started != 1 {
		t.Fatalf("native first resume did not consume its position: playing=%+v block=%+v", m.playingTrack_69B970, m.trackSlots_69B980[m.trackSlotIndex_69BA74])
	}
	if request := m.CurrentMusicRequest_43DD10(); request.Position != resumedBlock {
		t.Fatalf("music snapshot after seek = %d bytes, want %d", request.Position, resumedBlock)
	}
	firstStream := m.playingStream_69BA80
	ail.Serve()
	pausedPosition := firstStream.Position()
	m.trackFadeTimers_69B9A8.Timers[0].Current = 0x40000000
	m.PushMusicPause_43DBD0()
	m.PushMusicPause_43DBD0()
	if *m.playbackPhase_69BA70 != PlaybackPausing || firstStream.Status() != ail.SampleStatusPlaying {
		t.Fatal("music paused before the fade reached zero")
	}
	m.trackFadeTimers_69B9A8.Timers[0].Current = 0xffff
	m.UpdatePlayback_43D440()
	ail.Serve()
	m.PopMusicPause_43DBE0()
	if *m.playbackPhase_69BA70 != PlaybackPaused || firstStream.Status() != ail.SampleStatusPaused || firstStream.Position() != pausedPosition {
		t.Fatal("first pop failed to preserve the nested pause and mixer position")
	}
	m.PopMusicPause_43DBE0()
	if *m.playbackPhase_69BA70 != PlaybackPlaying || m.playingStream_69BA80 != firstStream ||
		firstStream.Status() != ail.SampleStatusPlaying || firstStream.Position() != pausedPosition {
		t.Fatal("last pop failed to resume the same stream from the paused position")
	}
	var fullStream ail.Stream
	var fullStarted time.Time
	maxPosition := 0
	deadline := time.Now().Add(70 * time.Second)
	for time.Now().Before(deadline) {
		ail.Serve()
		tick += 10
		m.UpdateMusicVolume_43D2D0()
		m.UpdatePlayback_43D440()
		if m.playingStream_69BA80 != 0 && m.playingStream_69BA80 != firstStream {
			if fullStream == 0 {
				fullStream, fullStarted = m.playingStream_69BA80, time.Now()
				if m.playingTrack_69B970.Position != 0 {
					t.Fatal("after resumed tail, next loop must start at zero")
				}
			} else if m.playingStream_69BA80 != fullStream {
				elapsed := time.Since(fullStarted)
				if m.playingTrack_69B970.Position != 0 || maxPosition != dataBytes || elapsed < 33*time.Second || driver.PlaybackStats().StreamBuffersProcessed == 0 {
					t.Fatalf("shortened native loop: next=%+v bytes=%d elapsed=%s stats=%+v", m.playingTrack_69B970, maxPosition, elapsed, driver.PlaybackStats())
				}
				after, err := os.ReadFile(path)
				if err != nil || sha256.Sum256(after) != before {
					t.Fatal("stock audio changed during playback")
				}
				t.Logf("actual OpenAL null ADPCM: resumed byte %d -> full %d bytes (observed %s) -> next loop at zero; stats=%+v", resumedBlock, dataBytes, elapsed, driver.PlaybackStats())
				return
			}
		}
		if m.playingStream_69BA80 == fullStream && fullStream != 0 {
			maxPosition = max(maxPosition, m.playingStream_69BA80.Position())
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("native resume/full-loop timeout: stats=%+v max position=%d", driver.PlaybackStats(), maxPosition)
}
