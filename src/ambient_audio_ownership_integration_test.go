//go:build !server

package opennox

import (
	"image"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/object"
	"github.com/timshannon/go-openal/openal"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func TestNativeAmbientVoiceOwnership45A9B0(t *testing.T) {
	const child = "NOX_TEST_AMBIENT_OWNERSHIP_CHILD"
	if os.Getenv(child) != "true" {
		if os.Getenv("NOX_TEST_NATIVE_FX") != "true" {
			t.Skip("set NOX_TEST_NATIVE_FX=true for actual native ambient ownership")
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestNativeAmbientVoiceOwnership45A9B0$", "-test.v")
		cmd.Dir = t.TempDir()
		for _, kv := range os.Environ() {
			k, _, _ := strings.Cut(kv, "=")
			if strings.HasPrefix(k, "NOX_E2E") || k == child || k == "NOX_DATA" {
				continue
			}
			cmd.Env = append(cmd.Env, kv)
		}
		cmd.Env = append(cmd.Env, child+"=true")
		out, err := cmd.CombinedOutput()
		t.Logf("%s", out)
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	legacy.InitBlobData()
	previousTicks, ticks := timer.PlatformTicks, uint64(1000)
	timer.PlatformTicks = func() uint64 { return ticks }
	defer func() { timer.PlatformTicks = previousTicks }()
	handles.InitHigh()
	defer handles.Release()
	driver := ail.WaveOutOpen()
	if driver == 0 {
		t.Fatal("native device")
	}
	defer driver.Close()
	defer nativeAudioFX.close()
	entry := &nativeAudioBankEntry{name: "owned", sampleRate: 1000, formatFlags: 8, adpcmBlockSize: 256, data: make([]byte, 256*256)}
	nativeAudioFX.bank = &nativeAudioBank{entries: map[string]*nativeAudioBankEntry{"owned": entry}}
	for i := 0; i < 2; i++ {
		voice := driver.AllocateSample()
		if voice == 0 {
			t.Fatal("voice")
		}
		nativeAudioFX.voices = append(nativeAudioFX.voices, voice)
	}
	nativeAudioFX.resetDefs()
	def := defaultNativeSoundDef()
	def.enabled, def.playbackFlags, def.sampleIDs = true, 7, []string{"owned"}
	nativeAudioFX.defs[sound.SoundLoopAmbBrook2] = def
	oneShot := def
	oneShot.playbackFlags = sound.EventRandomSampleOrder
	for _, id := range []sound.ID{sound.SoundShellClick, sound.SoundShellSelect} {
		nativeAudioFX.defs[id] = oneShot
	}
	fx := (*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C())
	*fx = timer.TimerGroup{}
	fx.Timers[0].SetRaw(1)
	first := nativeAudioFX.playPanned(sound.SoundShellClick, 80, 0, 0)
	second := nativeAudioFX.playPanned(sound.SoundShellClick, 10, 0, 0)
	nativeAudioFX.serviceAudioEvents()
	if first == 0 || second == 0 || first == second ||
		nativeAudioFX.playPanned(sound.SoundShellSelect, 100, 0, 0) != first {
		t.Fatal("equal post-mix gains did not retain the first native-list candidate")
	}
	nativeAudioFX.stopPlayback()
	fx.Timers[0].SetRaw(VolumeMax)
	listener, freeListener := alloc.NewHigh(client.Drawable{})
	t.Cleanup(freeListener)
	a, freeA := alloc.NewHigh(client.Drawable{})
	t.Cleanup(freeA)
	b, freeB := alloc.NewHigh(client.Drawable{})
	t.Cleanup(freeB)
	for _, dr := range []*client.Drawable{a, b} {
		dr.AmbientLoopSoundID = uint32(sound.SoundLoopAmbBrook2)
		dr.ObjFlags = object.Flags(0x1000000)
	}
	update := func(dr *client.Drawable) {
		nativeAudioFX.updateDrawableLoop(dr, listener, 0, 0, 640)
		nativeAudioFX.serviceAudioEvents()
	}
	first = nativeAudioFX.playPanned(sound.SoundShellClick, 30, 0, 2)
	second = nativeAudioFX.playPanned(sound.SoundShellClick, 70, 0, 2)
	update(a)
	if first == 0 || second == 0 || nativeAudioFX.ambient[a] != nil {
		t.Fatal("the saturated pool admitted lower-priority ambient audio or advanced the sequence")
	}
	equalPriority := def
	equalPriority.voicePriorityClass += 2
	nativeAudioFX.defs[sound.SoundLoopAmbBrook2] = equalPriority
	update(a)
	if event := nativeAudioFX.ambient[a]; event == nil || len(event.voices) != 1 || event.voices[0] != first {
		t.Fatal("the ambient event did not reuse the quietest equally ranked voice")
	}
	nativeAudioFX.stopPlayback()
	nativeAudioFX.defs[sound.SoundLoopAmbBrook2] = def
	update(a)
	owner := nativeAudioFX.ambient[a]
	if owner == nil {
		t.Fatal("initial ambient owner")
	}
	stolen := owner.voices[0]
	if !nativeAudioFX.play(sound.SoundShellClick, 100) {
		t.Fatal("gameplay voice reservation")
	}
	nativeAudioFX.serviceAudioEvents()
	if !nativeAudioFX.play(sound.SoundShellSelect, 100) {
		t.Fatal("gameplay voice stealing")
	}
	nativeAudioFX.serviceAudioEvents()
	if nativeAudioFX.ambient[a] != nil || len(owner.voices) != 0 || stolen.Status() != 4 {
		t.Fatal("stolen voice retains ambient ownership")
	}
	nativeAudioFX.stopDrawableLoop(a)
	if stolen.Status() != 4 {
		t.Fatal("deleting old owner stopped the replacement gameplay effect")
	}
	nativeAudioFX.stopPlayback()
	nativeAudioFX.defs[sound.SoundLoopAmbBrook2].maxConcurrentEvents = 1
	a.WorldPosition = image.Pt(0, 0)
	b.WorldPosition = image.Pt(150, 0)
	update(a)
	old := nativeAudioFX.ambient[a]
	a.WorldPosition = image.Pt(400, 0)
	update(a)
	update(b)
	if nativeAudioFX.ambient[a] != old || nativeAudioFX.ambient[b] != nil {
		t.Fatal("ambient rank used the moved emitter's target gain before interpolation")
	}
	ticks += 500
	update(b)
	current := nativeAudioFX.ambient[b]
	if current == nil || current == old || len(current.voices) != 1 {
		t.Fatal("louder ambient did not displace old same-sound event")
	}
	backgroundVoice := current.voices[0]
	// Reuse the freed sample for a gameplay event before unlinking the stale
	// old owner. It must never stop or retune that new sample generation.
	afterReuse := nativeAudioFX.playPanned(sound.SoundShellClick, 100, 0, 0)
	if afterReuse == 0 {
		t.Fatal("replacement gameplay event")
	}
	nativeAudioFX.serviceAudioEvents()
	nativeAudioFX.stopDrawableLoop(a)
	for _, v := range nativeAudioFX.voices {
		if v.Status() != 4 {
			t.Fatal("stale owner stopped a current voice")
		}
	}
	nativeAudioFX.resetDefs()
	if len(nativeAudioFX.ambient) != 0 || backgroundVoice.Status() == 4 {
		t.Fatal("definition reload retained positional playback")
	}
	if afterReuse.Status() != 4 {
		t.Fatal("definition reload stopped unrelated gameplay audio")
	}
	nativeAudioFX.defs[sound.SoundLoopAmbBrook2] = def
	update(b)
	if nativeAudioFX.ambient[b] == nil {
		t.Fatal("reloaded bank has no owner")
	}
	{
		spare := driver.AllocateSample()
		if spare == 0 {
			t.Fatal("allocate spare FX voice for silent reservation")
		}
		nativeAudioFX.voices = append(nativeAudioFX.voices, spare)
		delay := def
		delay.playbackFlags |= sound.EventUseSampleDelay
		delay.delayMin, delay.delayMax = 60000, 60000
		a.WorldPosition = b.WorldPosition
		a.AmbientLoopSoundID = uint32(sound.SoundLoopAmbBrook3)
		nativeAudioFX.defs[a.AmbientLoopSoundID] = delay
		update(a)
		if event := nativeAudioFX.ambient[a]; event == nil || event.sequence.resumeAfter <= timer.PlatformTicks() ||
			event.voices[0] != spare || spare.Status() == 4 || !nativeAudioFX.voiceMix[spare].reserved {
			t.Fatal("background sound did not reserve the silent voice during its sample delay")
		}

		// Briefing narration uses a separate sample. The gameplay stop must
		// leave playback outside the FX pool running.
		narration := driver.AllocateSample()
		if narration == 0 {
			t.Fatal("allocate narration sample")
		}
		narration.Init()
		narration.SetType(5, 0)
		narration.SetADPCMBlockSize(entry.adpcmBlockSize)
		narration.SetPlaybackRate(int(entry.sampleRate))
		ready := narration.BufferReady()
		if ready < 0 {
			t.Fatal("narration sample has no ready buffer")
		}
		narration.LoadBuffer(uint32(ready), entry.data)
		narrationSource := openal.Source(*narration.GetSource())
		playing := func() bool {
			for _, voice := range nativeAudioFX.voices {
				if voice == spare {
					continue
				}
				if openal.Source(*voice.GetSource()).State() != openal.Playing {
					return false
				}
			}
			return narrationSource.State() == openal.Playing
		}
		for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
			ail.Serve()
			if playing() {
				break
			}
			time.Sleep(2 * time.Millisecond)
		}
		if !playing() {
			t.Fatal("gameplay, background and separate narration samples did not reach OpenAL playback")
		}

		legacy.StopPlaybackAudioVoices_431290()
		for _, voice := range nativeAudioFX.voices {
			if voice.Status() == 4 || openal.Source(*voice.GetSource()).BuffersQueued() != 0 {
				t.Fatal("briefing's gameplay stop retained a playing or queued FX sample")
			}
		}
		if len(nativeAudioFX.events) != 0 || len(nativeAudioFX.ambient) != 0 {
			t.Fatal("briefing's gameplay stop retained FX events or scheduled background loops")
		}
		if narrationSource.State() != openal.Playing || legacy.EffectsAudioEnabled_453070() != 1 {
			t.Fatal("briefing's gameplay stop interrupted separate narration or changed the FX setting")
		}
		narration.Release()
		update(b)
		if nativeAudioFX.ambient[b] == nil {
			t.Fatal("a fresh background event could not start after the stop")
		}
	}
	t.Run("33ms refill", func(t *testing.T) {
		nativeAudioFX.stopPlayback()
		platformTicks := timer.PlatformTicks
		now := platformTicks()
		timer.PlatformTicks = func() uint64 { return now }
		t.Cleanup(func() {
			nativeAudioFX.stopDrawableLoop(a)
			timer.PlatformTicks = platformTicks
		})

		delay := def
		delay.playbackFlags = sound.EventPlaySampleSequence
		delay.delayMin, delay.delayMax = 33, 33
		delay.sampleIDs = []string{"owned", "owned"}
		nativeAudioFX.defs[a.AmbientLoopSoundID] = delay
		update(a)
		event := nativeAudioFX.ambient[a]
		if event == nil || len(event.sequence.shuffle) != 1 {
			t.Fatal("first sample must start with its successor still waiting")
		}
		voice := event.voices[0]
		voice.Init()
		update(a)
		if nativeAudioFX.ambient[a] != event || voice.Status() == 4 || event.sequence.resumeAfter != now+33 {
			t.Fatalf("refill after %d, want %d on the reserved voice", event.sequence.resumeAfter, now+33)
		}
		now += 33
		update(a)
		if voice.Status() == 4 {
			t.Fatal("second sample started at the refill deadline")
		}
		now++
		update(a)
		if nativeAudioFX.ambient[a] != event || voice.Status() != 4 || len(event.sequence.shuffle) != 0 {
			t.Fatal("second sample did not start on the original voice after the deadline")
		}
	})
	update(b)
	legacy.DisableEffectsAudio_453050()
	update(b)
	if len(nativeAudioFX.ambient) != 0 {
		t.Fatal("FX mute retained ambient owner")
	}
	nativeAudioFX.close()
	if len(nativeAudioFX.events) != 0 || len(nativeAudioFX.ambient) != 0 || driver.PlaybackStats().SampleSources != 0 {
		t.Fatal("closed driver retained voices/events/owners")
	}
	t.Logf("actual native pool: gameplay stealing, same-sound replacement, stale-owner deletion, definition reload, briefing stop, mute and close verified")
}
