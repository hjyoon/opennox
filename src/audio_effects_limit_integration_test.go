//go:build !server

package opennox

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/env"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/prand"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/timer"
	"github.com/opennox/opennox/v1/server"
	"github.com/timshannon/go-openal/openal"
)

const nativeFXLimitChild = "NOX_TEST_NATIVE_FX_LIMIT_CHILD"

func TestNativeAudioEffectsEventLimit(t *testing.T) {
	if os.Getenv("NOX_TEST_NATIVE_FX") != "true" {
		t.Skip("set NOX_TEST_NATIVE_FX=true to test real OpenAL event limits")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestNativeAudioEffectsEventLimitChild$", "-test.count=1", "-test.v")
	cmd.Dir = t.TempDir()
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(key, "NOX_TEST_NATIVE_FX_") || strings.HasPrefix(key, "NOX_E2E") || key == "NOX_DATA" {
			continue
		}
		cmd.Env = append(cmd.Env, kv)
	}
	cmd.Env = append(cmd.Env, nativeFXLimitChild+"=true")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native FX limit subprocess failed: %v\n%s", err, out)
	}
	t.Logf("%s", out)
}

// Generated silent ADPCM and real OpenAL sources, never mock audio. The stock
// male heavy-exertion AUD record has behavior=2, volume=30 and maximum=1.
// GAME.EXE 00451BE0 keeps an equally loud active event unless behavior bit
// 0x10 requests replacement. Server movement must keep sending its events.
func TestNativeAudioEffectsEventLimitChild(t *testing.T) {
	if os.Getenv(nativeFXLimitChild) != "true" {
		t.Skip("only run in the isolated native FX limit subprocess")
	}
	if env.IsE2E() {
		t.Fatal("native event limit test must not use mock audio")
	}
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	legacy.InitBlobData()
	previousTicks := timer.PlatformTicks
	timer.PlatformTicks = func() uint64 { return 0 }
	t.Cleanup(func() { timer.PlatformTicks = previousTicks })
	handles.InitHigh()
	t.Cleanup(handles.Release)
	driver := ail.WaveOutOpen()
	if driver == 0 {
		t.Fatal("cannot open native OpenAL playback device")
	}
	t.Cleanup(func() { _ = driver.Close() })
	fx := (*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C())
	*fx = timer.TimerGroup{}
	fx.Timers[0].SetRaw(VolumeMax)
	if legacy.EffectsAudioEnabled_453070() == 0 {
		t.Fatal("fresh FX gate is disabled")
	}
	fixture := func(t *testing.T, limit uint8, behavior uint8, multi bool) *nativeAudioEffectsState {
		t.Helper()
		entry := &nativeAudioBankEntry{name: "long", sampleRate: 1000, formatFlags: 8, adpcmBlockSize: 256, data: make([]byte, 256)}
		s := &nativeAudioEffectsState{bank: &nativeAudioBank{entries: map[string]*nativeAudioBankEntry{"long": entry}}}
		for i := 0; i < 4; i++ {
			voice := driver.AllocateSample()
			if voice == 0 || voice.GetSource() == nil {
				t.Fatal("fixture has no real OpenAL voice")
			}
			s.voices = append(s.voices, voice)
		}
		t.Cleanup(s.close)
		def := defaultNativeSoundDef()
		def.enabled, def.playbackFlags, def.maxConcurrentEvents, def.volume = true, behavior, limit, 163*30
		def.sampleIDs = []string{"long"}
		if multi {
			def.sampleIDs = []string{"long", "long"}
		}
		s.defs[sound.SoundHumanMaleExertionHeavy] = def
		s.defs[sound.SoundShellClick] = def
		return s
	}
	queued := func() uint64 {
		// LoadBuffer marks a sample ready; the unchanged 20 Hz AIL service
		// must submit it before native hardware counters can be asserted.
		time.Sleep(60 * time.Millisecond)
		ail.Serve()
		return driver.PlaybackStats().SampleBuffersQueued
	}
	const heavy = sound.SoundHumanMaleExertionHeavy
	t.Run("event-master-gain-on-playing-voice", func(t *testing.T) {
		oldTicks, now := timer.PlatformTicks, uint64(1000)
		timer.PlatformTicks = func() uint64 { return now }
		t.Cleanup(func() { timer.PlatformTicks = oldTicks })
		s := fixture(t, 0, 0, false)
		s.defs[heavy].volume = VolumeMax
		voice := s.playPanned(heavy, 100, 0, 0)
		if voice == 0 {
			t.Fatal("first effect did not reserve a voice")
		}
		s.serviceAudioEvents()
		source := openal.Source(*voice.GetSource())
		checkVolume := func(want int) {
			t.Helper()
			if got, expected := source.Getf(openal.AlGain), expectedCenteredMilesGain(want); got != expected {
				t.Fatalf("tick %d: source gain=%g, want %g", now, got, expected)
			}
		}
		checkVolume(126)
		now = 1033
		for i := 0; i < 3; i++ {
			if !s.play(heavy, 100) {
				t.Fatal("additional effect did not reserve a voice")
			}
		}
		s.serviceAudioEvents()
		checkVolume(126)
		now = 1066
		s.serviceAudioEvents()
		checkVolume(122)
		now = 1233
		s.serviceAudioEvents()
		checkVolume(101)
		for len(s.events) > 1 {
			s.removeAudioEventLocked(len(s.events) - 1)
		}
		s.serviceAudioEvents()
		checkVolume(101)
		now = 1433
		s.serviceAudioEvents()
		checkVolume(126)
		if voice.Status() != 4 || s.events[0].voices[0] != voice {
			t.Fatal("master gain correction replaced the playing voice")
		}
	})
	t.Run("single-buffer-cosmetic-cursor", func(t *testing.T) {
		oldServer := noxServer
		world := &server.Server{}
		noxServer = &Server{Server: world}
		t.Cleanup(func() { noxServer = oldServer })
		world.Rand.Other = prand.New(4095)
		s := fixture(t, 0, sound.EventRandomSampleOrder, false)
		if !s.play(sound.SoundShellClick, 100) {
			t.Fatal("single-buffer effect did not reserve a voice")
		}
		if got := world.Rand.Other.Index(); got != 0 {
			t.Fatalf("cosmetic cursor = %d, want 0 after the pitch choice", got)
		}
		s.serviceAudioEvents()
		// Original 004525D7 selects pitch, 00451E4D chooses the single
		// sample, and the first-buffer path advances the cursor twice again.
		if got := world.Rand.Other.Index(); got != 3 {
			t.Fatalf("cosmetic cursor = %d, want 3 after starting one random buffer", got)
		}
	})
	t.Run("frame-sample-choice-follows-allocation", func(t *testing.T) {
		oldServer := noxServer
		world := &server.Server{}
		noxServer = &Server{Server: world}
		t.Cleanup(func() { noxServer = oldServer })
		world.Rand.Other = prand.New(2)
		s := fixture(t, 2, sound.EventPlaySampleSequence|sound.EventRandomSampleOrder, true)
		for _, name := range []string{"a", "b", "c", "d", "e", "f", "g"} {
			entry := *s.bank.entries["long"]
			entry.name = name
			entry.data = make([]byte, len(entry.data))
			entry.data[0] = name[0]
			s.bank.entries[name] = &entry
		}
		s.defs[heavy].sampleIDs = []string{"a", "b", "c"}
		click := &s.defs[sound.SoundShellClick]
		click.sampleIDs = []string{"d", "e", "f", "g"}
		click.playbackFlags, click.maxConcurrentEvents = sound.EventRandomSampleOrder, 0
		for i, id := range []sound.ID{heavy, sound.SoundShellClick, heavy} {
			voice := s.playPanned(id, []int{18, 73, 86}[i], 0, 0)
			if voice == 0 || voice.Status() == 4 {
				t.Fatal("request must reserve a voice before the audio frame")
			}
		}
		if got := world.Rand.Other.Index(); got != 5 {
			t.Fatalf("before frame cursor=%d, want 5 after three pitch draws", got)
		}
		s.serviceAudioEvents()
		if got := world.Rand.Other.Index(); got != 16 {
			t.Fatalf("after frame cursor=%d, want 16", got)
		}
		// GAME.EXE 00451B41 visits the quieter first event before the
		// intervening click. Its 0043EE00 refill also precedes the click.
		for i, want := range []string{"a", "d", "a"} {
			if got := s.events[i].sequence.format; got == nil || got.name != want {
				t.Fatalf("first sample of event %d = %v, want %s", i, got, want)
			}
		}
		for _, joined := range []struct {
			event int
			order string
		}{{0, "acb"}, {2, "abc"}} {
			data := s.events[joined.event].sequence.scratch[0]
			if len(data) < len(joined.order)*256 {
				t.Fatalf("event %d did not assemble its original buffer", joined.event)
			}
			for i := range len(joined.order) {
				if data[i*256] != joined.order[i] {
					t.Fatalf("event %d sample %d = %c, want %c", joined.event, i, data[i*256], joined.order[i])
				}
			}
		}
	})
	t.Run("overweight-repeated-movement", func(t *testing.T) {
		s := fixture(t, 1, 2, false)
		before := queued()
		voice := s.playPanned(heavy, 100, -40, 0)
		s.serviceAudioEvents()
		if voice == 0 || voice.Status() != 4 {
			t.Fatal("first exertion did not reach a real active source")
		}
		for range 120 {
			s.playPanned(heavy, 100, 40, 0)
		}
		s.serviceAudioEvents()
		if got := queued() - before; got != 1 {
			t.Fatalf("repeated movement submitted %d buffers, want one", got)
		}
		if !s.play(sound.SoundShellClick, 100) {
			t.Fatal("exertion limit suppressed an unrelated sound ID")
		}
		voice.Init() // End the sample, then a later movement may play again.
		restarted := s.play(heavy, 100)
		s.serviceAudioEvents()
		if !restarted || queued()-before != 3 {
			t.Fatal("completed exertion retained its event slot")
		}
	})
	t.Run("louder-event-and-replacement-flag", func(t *testing.T) {
		s := fixture(t, 1, 2, false)
		before := queued()
		playFrame := func(volume int) uint64 {
			t.Helper()
			if !s.play(heavy, volume) {
				t.Fatal("no voice reserved for the new request")
			}
			s.serviceAudioEvents()
			return queued() - before
		}
		if playFrame(25) != 1 || playFrame(100) != 2 || playFrame(25) != 2 || playFrame(95) != 2 {
			t.Fatal("original louder-first/equal-active ordering was not retained")
		}
		s.defs[heavy].playbackFlags |= sound.EventPreferNewAtSimilarVolume
		if playFrame(100) != 3 {
			t.Fatal("explicit newest-event behavior did not replace the old event")
		}
	})
	t.Run("event-limit-not-sample-limit", func(t *testing.T) {
		s := fixture(t, 1, 4, true)
		before := queued()
		voice := s.playPanned(heavy, 100, 0, 0)
		s.play(heavy, 100)
		s.serviceAudioEvents()
		if voice == 0 || queued()-before != 2 || len(s.events) != 1 {
			t.Fatal("the original buffer must include both samples and occupy one event")
		}
		event := s.events[0]
		s.play(heavy, 100)
		s.serviceAudioEvents()
		if len(event.voices) != 1 || event.voices[0] != voice || queued()-before != 2 || len(s.events) != 1 {
			t.Fatal("the joined buffer must retain the same event and voice")
		}
		voice.Init()
		s.serviceAudioEvents()
		if len(s.events) != 0 || !s.play(heavy, 100) {
			t.Fatal("fully completed multi-sample event did not release its slot")
		}
		s.serviceAudioEvents()
		if queued()-before != 4 {
			t.Fatal("the next event did not submit its joined buffer")
		}
	})
	t.Run("sequence-delays-reserve-one-voice", func(t *testing.T) {
		s := fixture(t, 1, sound.EventPlaySampleSequence|sound.EventUseSampleDelay, true)
		s.defs[heavy].delayMin, s.defs[heavy].delayMax = 34, 34
		var now uint64
		oldTicks := timer.PlatformTicks
		timer.PlatformTicks = func() uint64 { return now }
		t.Cleanup(func() { timer.PlatformTicks = oldTicks })

		voice := s.playPanned(heavy, 100, 0, 0)
		s.play(heavy, 100)
		s.serviceAudioEvents()
		if voice == 0 || voice.Status() == 4 || !s.voiceMix[voice].reserved || len(s.events) != 1 {
			t.Fatal("initial delay must reserve one silent voice and count toward the event limit")
		}
		event := s.events[0]
		now = 34
		s.serviceAudioEvents()
		if voice.Status() == 4 {
			t.Fatal("voice started at the delay boundary")
		}
		now++
		s.serviceAudioEvents()
		if voice.Status() != 4 || len(event.sequence.shuffle) != 1 {
			t.Fatal("first delayed sample did not start")
		}
		voice.Init()
		s.serviceAudioEvents()
		if voice.Status() == 4 || len(s.events) != 1 || !s.voiceMix[voice].reserved {
			t.Fatal("voice ownership was lost during refill wait")
		}
		now += 34
		s.serviceAudioEvents()
		if voice.Status() == 4 {
			t.Fatal("refill started at the delay boundary")
		}
		now++
		s.serviceAudioEvents()
		if voice.Status() != 4 || len(event.sequence.shuffle) != 0 || event.voices[0] != voice {
			t.Fatal("second delayed sample did not use the original voice")
		}
		voice.Init()
		s.serviceAudioEvents()
		if len(s.events) != 0 || s.voiceMix[voice].reserved {
			t.Fatal("last buffer completion did not release the reserved voice")
		}
	})
	t.Run("refill-deadline-starts-at-input-end", func(t *testing.T) {
		s := fixture(t, 1, sound.EventPlaySampleSequence, true)
		s.defs[heavy].delayMin, s.defs[heavy].delayMax = 33, 33
		oldTicks, now := timer.PlatformTicks, uint64(1000)
		timer.PlatformTicks = func() uint64 { return now }
		t.Cleanup(func() { timer.PlatformTicks = oldTicks })
		voice := s.playPanned(heavy, 100, 0, 0)
		if voice == 0 {
			t.Fatal("could not reserve the delayed event's voice")
		}
		s.serviceAudioEvents()
		event := s.events[0]

		if driver.SetPlaybackPaused(true) {
			t.Cleanup(func() { driver.SetPlaybackPaused(false) })
			s.serviceAudioEvents()
			if event.phase != audioEventPlaying || event.voices[0] != voice || voice.Status() != ail.SampleStatusDeviceReleased {
				t.Fatal("releasing the device completed or replaced the in-flight event")
			}
			if !driver.SetPlaybackPaused(false) || voice.Status() != ail.SampleStatusPlaying {
				t.Fatal("device reacquisition did not resume the original voice")
			}
		}
		deadline := time.Now().Add(2 * time.Second)
		for !event.sequence.bufferEnded && time.Now().Before(deadline) {
			time.Sleep(2 * time.Millisecond)
			ail.Serve()
		}
		if !event.sequence.bufferEnded || event.sequence.bufferEndTick != now || voice.Status() != 4 {
			t.Fatal("the input must reach EOS while the device is still draining audio")
		}

		now += 33
		for voice.Status() == 4 && time.Now().Before(deadline) {
			time.Sleep(2 * time.Millisecond)
			ail.Serve()
		}
		if voice.Status() != 2 {
			t.Fatal("the audio device did not drain the first buffer")
		}
		s.serviceAudioEvents()
		if event.phase != audioEventWaiting || event.sequence.resumeAfter != now {
			t.Fatalf("phase=%d deadline=%d, want a wait through %d", event.phase, event.sequence.resumeAfter, now)
		}
		now++
		s.serviceAudioEvents()
		if event.phase != audioEventPlaying || event.voices[0] != voice || voice.Status() != 4 {
			t.Fatal("the next sample did not start on the reserved voice after the original deadline")
		}
	})
	t.Run("sequence-keeps-selected-buffer-across-format-change", func(t *testing.T) {
		s := fixture(t, 1, sound.EventPlaySampleSequence, true)
		first := s.bank.entries["long"]
		second := *first
		second.name, second.sampleRate = "fast", 2000
		s.bank.entries[second.name] = &second
		s.defs[heavy].sampleIDs = []string{first.name, second.name}
		voice := s.playPanned(heavy, 100, 0, 0)
		if voice == 0 {
			t.Fatal("first mixed-format sample did not start")
		}
		event := s.events[0]
		s.serviceAudioEvents()
		s.serviceAudioEvents()
		if event.sequence.pending != &second || event.sequence.format != first {
			t.Fatal("selected buffer was replaced before the format could change")
		}
		voice.Init()
		s.serviceAudioEvents()
		if event.sequence.format != &second || event.voices[0] != voice || voice.Status() != 4 {
			t.Fatal("format change did not start the selected buffer on the same voice")
		}
	})
	t.Run("sequence-plays-both-pcm-widths-on-the-same-voice", func(t *testing.T) {
		s := fixture(t, 1, sound.EventPlaySampleSequence, true)
		first := &nativeAudioBankEntry{name: "pcm8", sampleRate: 1000, data: make([]byte, 20)}
		second := &nativeAudioBankEntry{name: "pcm16", sampleRate: 1000, formatFlags: sound.BankFormatPCM16, data: make([]byte, 40)}
		s.bank.entries[first.name], s.bank.entries[second.name] = first, second
		s.defs[heavy].sampleIDs = []string{first.name, second.name}
		before := driver.PlaybackStats()
		voice := s.playPanned(heavy, 100, 0, 0)
		if voice == 0 {
			t.Fatal("PCM effect did not reserve a voice")
		}
		event := s.events[0]
		s.serviceAudioEvents()
		if event.sequence.format != first || event.sequence.pending != second {
			t.Fatal("changing PCM width must preserve the selected sample until the preceding format drains")
		}
		deadline := time.Now().Add(2 * time.Second)
		for len(s.events) != 0 && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
			ail.Serve()
			s.serviceAudioEvents()
		}
		after := driver.PlaybackStats()
		if len(s.events) != 0 || event.sequence.format != second || after.SampleBuffersQueued-before.SampleBuffersQueued != 2 ||
			after.SampleBuffersProcessed-before.SampleBuffersProcessed != 2 {
			t.Fatalf("both PCM samples must play and finish: events=%d before=%+v after=%+v", len(s.events), before, after)
		}
	})
	t.Run("unlimited-and-stolen-voice", func(t *testing.T) {
		s := fixture(t, 1, 2, false)
		s.defs[sound.SoundShellClick].maxConcurrentEvents = 0
		if !s.play(heavy, 100) {
			t.Fatal("initial limited event rejected")
		}
		for i := 0; i < 4; i++ {
			if !s.play(sound.SoundShellClick, 100) {
				t.Fatal("zero limit should preserve voice-pool stealing")
			}
		}
		if !s.play(heavy, 100) {
			t.Fatal("stolen voice retained the previous sound ID")
		}
	})
	t.Run("player-hurt-and-death-in-a-full-pool", func(t *testing.T) {
		s := fixture(t, 0, 0, false)
		nativeAudioFX.bank, nativeAudioFX.voices = s.bank, s.voices
		t.Cleanup(func() {
			// The fixture owns these handles.
			nativeAudioFX.bank, nativeAudioFX.voices = nil, nil
			nativeAudioFX.close()
		})
		const world, hurt, death = sound.SoundRunOnStone, sound.SoundHumanMaleHurtMedium, sound.SoundHumanMaleDie
		def := defaultNativeSoundDef()
		def.enabled, def.sampleIDs = true, []string{"long"}
		nativeAudioFX.defs[hurt] = def
		def.voicePriorityClass = 2
		nativeAudioFX.defs[world], nativeAudioFX.defs[death] = def, def
		legacy.SwapClientConnectionWord_69B828(1)
		t.Cleanup(func() { legacy.SwapClientConnectionWord_69B828(0) })
		c := &Client{}
		send := func(op netmsg.Op, id sound.ID, volume uint16) {
			packet := [4]byte{byte(op), 0, 0, 0}
			binary.LittleEndian.PutUint16(packet[2:], uint16(id)|volume/2<<10)
			if size := c.handleAudioEventPacketNative48EA70(op, packet[:]); size != len(packet) {
				t.Fatalf("%s %s consumed %d bytes, want %d", op, id, size, len(packet))
			}
			nativeAudioFX.serviceAudioEvents()
		}
		for _, volume := range []uint16{60, 40, 70, 80} {
			send(netmsg.MSG_AUDIO_EVENT, world, volume)
		}
		send(netmsg.MSG_AUDIO_PLAYER_EVENT, hurt, 50)
		if got := s.voices[1].UserData(); got != uint32(50*163) {
			t.Fatalf("own hurt sound should replace the quietest world sound, gain=%v", got)
		}
		for _, volume := range []uint16{52, 54, 56} {
			send(netmsg.MSG_AUDIO_PLAYER_EVENT, hurt, volume)
		}
		send(netmsg.MSG_AUDIO_EVENT, death, 100)
		if got := s.voices[1].UserData(); got != uint32(50*163) {
			t.Fatalf("another player's death interrupted own hurt sound, gain=%v", got)
		}
		send(netmsg.MSG_AUDIO_PLAYER_EVENT, death, 90)
		send(netmsg.MSG_AUDIO_EVENT, world, 100)
		if got := s.voices[1].UserData(); got != uint32(90*163) {
			t.Fatalf("own death sound lost its voice, gain=%v", got)
		}
		for i, voice := range s.voices {
			if i != 1 {
				voice.Init()
			}
		}
		before := driver.PlaybackStats()
		if got := queued() - before.SampleBuffersQueued; got != 1 {
			t.Fatalf("death sound submitted %d buffers, want one", got)
		}
		deadline := time.Now().Add(2 * time.Second)
		for driver.PlaybackStats().SampleBuffersProcessed == before.SampleBuffersProcessed {
			if time.Now().After(deadline) {
				t.Fatal("OpenAL did not consume the death sound")
			}
			time.Sleep(10 * time.Millisecond)
			ail.Serve()
		}
	})
	t.Run("low-health-heartbeat-after-frame-reset", func(t *testing.T) {
		previousServer, previousTimeouts := noxServer, legacyInputSlotFrames_62EFD8
		previousPlay := legacy.ClientPlaySoundSpecial
		previousNetCode := legacy.ClientPlayerNetCode()
		previousConnection := legacy.ClientConnectionWord_43C700()
		t.Cleanup(func() {
			noxServer, legacyInputSlotFrames_62EFD8 = previousServer, previousTimeouts
			legacy.ClientPlaySoundSpecial = previousPlay
			legacy.ClientSetPlayerNetCode(previousNetCode)
			legacy.SwapClientConnectionWord_69B828(previousConnection)
		})
		noxServer = &Server{Server: new(server.Server)}
		noxServer.SetTickRate(30)
		clear(legacyInputSlotFrames_62EFD8[:])
		legacy.ClientSetPlayerNetCode(2)
		legacy.SwapClientConnectionWord_69B828(1)
		var beats []int
		legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) {
			if id != sound.SoundHeartBeat {
				t.Fatalf("low health requested %s", id)
			}
			beats = append(beats, volume)
		}
		check := func(frame uint32, health byte, count, volume int) {
			t.Helper()
			noxServer.SetFrame(frame)
			op := netmsg.MSG_REPORT_TOTAL_HEALTH
			packet := [7]byte{byte(op), 2, 0, health, 0, 100, 0}
			if got := legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, op, packet[:]); got != len(packet) {
				t.Fatalf("health packet consumed %d bytes, want %d", got, len(packet))
			}
			legacy.PlayLowHealthHeartbeat_470DE0()
			if len(beats) != count || count != 0 && beats[count-1] != volume {
				t.Fatalf("frame %d, health %d: beats=%v, want %d with last volume %d", frame, health, beats, count, volume)
			}
		}
		check(100, 40, 0, 0)
		check(100, 36, 1, 39)
		check(128, 36, 1, 39)
		check(129, 36, 2, 39)
		check(141, 4, 3, 92)
		check(5, 4, 4, 92)
		check(^uint32(0)-2, 4, 5, 92)
		check(8, 4, 5, 92)
		check(9, 4, 6, 92)
		check(100, 0, 6, 92)

		// Compare all dispatches, including silence after death, against
		// game_exe_player_sounds.py. Max health 101 exercises truncation.
		for _, tc := range []struct {
			rate   uint32
			count  int
			digest string
		}{
			{30, 22, "ce4f7b91a6271b1e310946301dc4772249a4a8d6fd50ec5bd00bacb3c5758e56"},
			{60, 11, "a8f28c8838edd2a28db326b32b81a3160e37b74fea7635d466a770d175a48d92"},
		} {
			noxServer.SetTickRate(tc.rate)
			clear(legacyInputSlotFrames_62EFD8[:])
			beats = nil
			h := sha256.New()
			for frame := 0; frame < 1200; frame++ {
				noxServer.SetFrame(uint32(frame))
				op := netmsg.MSG_REPORT_TOTAL_HEALTH
				health := max(0, 100-frame/10)
				packet := [7]byte{byte(op), 2, 0, byte(health), 0, 101, 0}
				if got := legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, op, packet[:]); got != len(packet) {
					t.Fatalf("frame %d: consumed %d health bytes", frame, got)
				}
				before := len(beats)
				legacy.PlayLowHealthHeartbeat_470DE0()
				for _, volume := range beats[before:] {
					var event [8]byte
					binary.LittleEndian.PutUint32(event[:], uint32(frame))
					binary.LittleEndian.PutUint32(event[4:], uint32(volume))
					h.Write(event[:])
				}
			}
			if got := fmt.Sprintf("%x", h.Sum(nil)); len(beats) != tc.count || got != tc.digest {
				t.Errorf("%d Hz: got %d beats with digest %s, want %d and %s", tc.rate, len(beats), got, tc.count, tc.digest)
			}
		}
	})
}
