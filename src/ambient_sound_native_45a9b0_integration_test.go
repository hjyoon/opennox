//go:build !server

package opennox

import (
	"context"
	"image"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/timer"
	"github.com/timshannon/go-openal/openal"
)

// The same C entry, native C-owned drawables and real OpenAL null device are
// exercised before and after the fix. Generated ADPCM keeps assets immutable.
func TestNativeAmbientPublicCPlayback45A9B0(t *testing.T) {
	const child = "NOX_TEST_AMBIENT_PUBLIC_C_CHILD"
	if os.Getenv(child) != "true" {
		if os.Getenv("NOX_TEST_NATIVE_FX") != "true" {
			t.Skip("set NOX_TEST_NATIVE_FX=true for actual ambient OpenAL playback")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestNativeAmbientPublicCPlayback45A9B0$", "-test.v")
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
			t.Fatalf("actual ambient C entry: %v", err)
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
	srv := NewServer(nil, nil, strman.New())
	defer srv.Close()
	c := &Client{Client: client.NewClientHigh(nil, nil, srv.Server), srv: srv}
	defer c.Client.Close()
	oldClient, oldGet, oldWidth := noxClient, legacy.GetClient, nox_win_width
	noxClient, legacy.GetClient, nox_win_width = c, func() legacy.Client { return c }, 640
	defer func() { noxClient, legacy.GetClient, nox_win_width = oldClient, oldGet, oldWidth }()
	*c.Viewport() = noxrender.Viewport{Screen: image.Rect(0, 0, 640, 480), World: image.Rect(320, 0, 960, 480), Size: image.Pt(640, 480)}
	driver := ail.WaveOutOpen()
	if driver == 0 {
		t.Fatal("real OpenAL device unavailable")
	}
	defer driver.Close()
	defer nativeAudioFX.close()
	nativeAudioFX.resetDefs()
	entry := &nativeAudioBankEntry{name: "ambient", sampleRate: 22050, formatFlags: 8, adpcmBlockSize: 256, data: make([]byte, 256*8)}
	// A nonzero predictor proves an audible PCM signal was submitted.
	for i := 0; i < len(entry.data); i += 256 {
		entry.data[i], entry.data[i+1] = 0xe8, 3
	}
	nativeAudioFX.bank = &nativeAudioBank{entries: map[string]*nativeAudioBankEntry{"ambient": entry}}
	for i := 0; i < 2; i++ {
		v := driver.AllocateSample()
		if v == 0 {
			t.Fatal("native voice")
		}
		nativeAudioFX.voices = append(nativeAudioFX.voices, v)
	}
	def := defaultNativeSoundDef()
	def.enabled, def.playbackFlags, def.sampleIDs = true, 7, []string{"ambient"}
	def.maxLoopCycles = 100
	nativeAudioFX.defs[sound.SoundLoopAmbBrook2] = def
	fx := (*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C())
	*fx = timer.TimerGroup{}
	fx.Timers[0].SetRaw(VolumeMax)
	source, listener := plasmaNativeAllocation531580[client.Drawable](t), plasmaNativeAllocation531580[client.Drawable](t)
	source.AmbientLoopSoundID = uint32(sound.SoundLoopAmbBrook2)
	source.ObjFlags = object.Flags(0x1000000)
	source.WorldPosition, listener.WorldPosition = image.Pt(320, 200), image.Pt(320, 200)
	c.Objs.LinkAmbientLoopDrawable_459F40(source)
	legacy.UpdateDrawableAudioLoop_45A9B0(source, listener)
	pending := nativeAudioFX.ambient[source]
	if pending == nil || pending.phase != audioEventAwaitingVoice || len(pending.voices) != 0 {
		t.Fatal("ambient drawable must join the frame list before reserving a voice")
	}
	until := time.Now().Add(250 * time.Millisecond)
	for time.Now().Before(until) {
		nativeAudioFX.serviceAudioEvents()
		ail.Serve()
		if driver.PlaybackStats().SampleBuffersQueued != 0 {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if stats := driver.PlaybackStats(); !stats.Native || stats.SampleBuffersQueued == 0 {
		t.Fatalf("audible nearby Amb emitter submitted no native buffers: %+v", stats)
	}
	var voice ail.Sample
	for _, v := range nativeAudioFX.voices {
		if v.Status() == 4 {
			voice = v
			break
		}
	}
	if voice == 0 {
		t.Fatal("no owned playing ambient voice")
	}
	al := openal.Source(*voice.GetSource())
	initial := driver.PlaybackStats().SampleBuffersQueued
	initialGain := al.Getf(openal.AlGain)
	source.WorldPosition = image.Pt(480, 200)
	legacy.UpdateDrawableAudioLoop_45A9B0(source, listener)
	nativeAudioFX.serviceAudioEvents()
	if voice.Status() != 4 || driver.PlaybackStats().SampleBuffersQueued != initial {
		t.Fatal("moving an emitter restarted its buffer")
	}
	if x, _, _ := al.Get3f(openal.AlPosition); al.Getf(openal.AlGain) != initialGain || x != 0 {
		t.Fatalf("moving an emitter jumped from gain %g and center pan to gain %g and x=%g", initialGain, al.Getf(openal.AlGain), x)
	}
	ticks += 34
	nativeAudioFX.serviceAudioEvents()
	// GAME.EXE's level and pan timers reach 15579 and 8749 after 34ms.
	if got, want := al.Getf(openal.AlGain), float32(120)/127; got != want {
		t.Fatalf("moving emitter gain after 34ms = %g, want %g", got, want)
	}
	if x, _, _ := al.Get3f(openal.AlPosition); x != float32(67-63)/64 {
		t.Fatalf("moving emitter pan after 34ms: x=%g, want sample pan 67", x)
	}
	if voice.Status() != 4 || driver.PlaybackStats().SampleBuffersQueued != initial {
		t.Fatal("position interpolation restarted the playing buffer")
	}
	loops := pending.sequence.loops
	until = time.Now().Add(3 * time.Second)
	for pending.sequence.loops == loops && time.Now().Before(until) {
		ail.Serve()
		time.Sleep(2 * time.Millisecond)
	}
	if pending.sequence.loops == loops || driver.PlaybackStats().SampleBuffersQueued <= initial+8 {
		t.Fatal("the OpenAL end-of-buffer callback did not refill the ambient loop")
	}
	source.WorldPosition = image.Pt(5000, 5000)
	legacy.UpdateDrawableAudioLoop_45A9B0(source, listener)
	if voice.Status() == 4 || al.BuffersQueued() != 0 {
		t.Fatal("out-of-range emitter retained playback or queued hardware buffers")
	}
	source.WorldPosition = image.Pt(320, 200)
	legacy.UpdateDrawableAudioLoop_45A9B0(source, listener)
	ail.Serve()

	c.setClientPlayerUnit(listener)
	defer c.setClientPlayerUnit(nil)
	second := plasmaNativeAllocation531580[client.Drawable](t)
	second.AmbientLoopSoundID, second.ObjFlags = source.AmbientLoopSoundID, source.ObjFlags
	second.WorldPosition = image.Pt(360, 200)
	c.Objs.LinkAmbientLoopDrawable_459F40(second)
	c.updateAmbientLoopDrawables_45AB40()
	nativeAudioFX.serviceAudioEvents()
	firstEvent := nativeAudioFX.ambient[source]
	secondEvent := nativeAudioFX.ambient[second]
	if firstEvent == nil || secondEvent == nil {
		t.Fatal("the frame did not start both emitters")
	}
	if len(firstEvent.voices) != 1 || len(secondEvent.voices) != 1 || firstEvent.voices[0] == secondEvent.voices[0] {
		t.Fatal("the frame did not keep a distinct playing voice for each emitter")
	}
	secondVoice := secondEvent.voices[0]
	secondGain := secondEvent.volume
	second.WorldPosition = image.Pt(500, 200)
	c.updateAmbientLoopDrawables_45AB40()
	ticks += 100
	nativeAudioFX.serviceAudioEvents()
	if nativeAudioFX.ambient[source] != firstEvent || nativeAudioFX.ambient[second] != secondEvent ||
		secondVoice.Status() != 4 || secondEvent.volume == 0 || secondEvent.volume >= secondGain {
		t.Fatal("updating nearby emitters did not attenuate the moved emitter in place")
	}
	second.WorldPosition = image.Pt(5000, 5000)
	c.updateAmbientLoopDrawables_45AB40()
	if nativeAudioFX.ambient[second] != nil || secondVoice.Status() == 4 ||
		nativeAudioFX.ambient[source] != firstEvent || firstEvent.voices[0].Status() != 4 {
		t.Fatal("the frame did not stop only the out-of-range emitter")
	}
	c.unlinkAmbientLoopDrawable_459F70(second)
	c.unlinkAmbientLoopDrawable_459F70(source)
	for _, v := range nativeAudioFX.voices {
		if v.Status() == 4 {
			t.Fatal("drawable unlink retained an ambient voice")
		}
	}
	if source.ParticleEffectHandle != nil {
		t.Fatal("native loop stored a channel pointer in the old PE32 handle")
	}
	t.Logf("native ambient entry=%p listener=%p OpenAL playback=%+v; movement, natural repeat, independent emitters and unlink verified", source, listener, driver.PlaybackStats())
}
