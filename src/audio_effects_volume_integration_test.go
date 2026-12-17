//go:build !server

package opennox

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/env"
	"github.com/timshannon/go-openal/openal"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/timer"
)

const nativeFXVolumeChild = "NOX_TEST_NATIVE_FX_VOLUME_CHILD"

// Read the actual OpenAL gains from silent generated PCM and ADPCM. The
// isolated child owns its own blob and timer state. ALSOFT_DRIVERS=null can
// select OpenAL Soft's headless backend.
func TestNativeAudioEffectsLiveVolume(t *testing.T) {
	if os.Getenv("NOX_TEST_NATIVE_FX") != "true" {
		t.Skip("set NOX_TEST_NATIVE_FX=true to test real native FX sample gain")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestNativeAudioEffectsLiveVolumeChild$", "-test.count=1", "-test.v")
	cmd.Dir = t.TempDir()
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(key, "NOX_TEST_NATIVE_FX_") || strings.HasPrefix(key, "NOX_E2E") || key == "NOX_DATA" {
			continue
		}
		cmd.Env = append(cmd.Env, kv)
	}
	cmd.Env = append(cmd.Env, nativeFXVolumeChild+"=true")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native FX volume subprocess failed: %v\n%s", err, out)
	}
	t.Logf("%s", out)
}

func TestNativeAudioEffectsLiveVolumeChild(t *testing.T) {
	if os.Getenv(nativeFXVolumeChild) != "true" {
		t.Skip("only run in the isolated native FX subprocess")
	}
	if env.IsE2E() {
		t.Fatal("native FX gain test must not use E2E mock audio")
	}
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	legacy.InitBlobData()
	prevTicks := timer.PlatformTicks
	timer.PlatformTicks = func() uint64 { return 0 }
	t.Cleanup(func() { timer.PlatformTicks = prevTicks })
	handles.InitHigh()
	t.Cleanup(handles.Release)
	driver := ail.WaveOutOpen()
	if driver == 0 {
		t.Fatal("cannot open the configured OpenAL playback device")
	}
	t.Cleanup(func() {
		if err := driver.Close(); err != nil {
			t.Errorf("close native FX driver: %v", err)
		}
	})
	voice := driver.AllocateSample()
	if voice == 0 || voice.GetSource() == nil {
		t.Fatal("native FX sample has no real OpenAL source")
	}
	entry := &nativeAudioBankEntry{name: "silence", sampleRate: 22050, formatFlags: 8, adpcmBlockSize: 256, data: make([]byte, 256)}
	state := nativeAudioEffectsState{
		bank:   &nativeAudioBank{entries: map[string]*nativeAudioBankEntry{"silence": entry}},
		voices: []ail.Sample{voice},
	}
	t.Cleanup(state.close)
	source := openal.Source(*voice.GetSource())
	if got := voice.UserData(); got != nil {
		t.Fatalf("fresh native FX sample already has user data: %T", got)
	}
	t.Logf("native FX driver=%#x sample=%#x source=%d renderer=%q ALSOFT_DRIVERS=%q", driver, voice, source, openal.GetString(0xB003 /* AL_RENDERER */), os.Getenv("ALSOFT_DRIVERS"))
	fx := (*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C())
	if fx == nil {
		t.Fatal("FX timer group was not bound by blob initialization")
	}
	def := defaultNativeSoundDef()
	check := func(name string, live, requested int) {
		t.Helper()
		event := uint32(uint64(163*requested) * uint64(def.volume) >> 14)
		mixed := uint64(event) * uint64(live) / VolumeMax
		want := int(127 * mixed >> 14)
		if want > 127 {
			want = 127
		}
		if !state.playSampleLocked(sound.SoundShellClick, &def, "SILENCE", requested) {
			t.Fatalf("%s: valid silent sample was not submitted", name)
		}
		left, right := voice.OutputGains()
		expected := expectedCenteredMilesGain(want)
		if left != expected || right != expected {
			t.Fatalf("%s: submitted OpenAL gains=%g/%g, want %g in each speaker", name, left, right, expected)
		}
		if saved, ok := voice.UserData().(uint32); !ok || saved != event {
			t.Fatalf("%s: original event volume=%v (%T), want DWORD %d before the live FX mix", name, voice.UserData(), voice.UserData(), event)
		}
		if err := openal.Err(); err != nil {
			t.Fatalf("%s: OpenAL error: %v", name, err)
		}
	}
	zeroSilence := entry.data
	unsignedSilence := bytes.Repeat([]byte{0x80}, len(zeroSilence))
	formats := []uint32{
		0, sound.BankFormatStereo,
		sound.BankFormatPCM16, sound.BankFormatPCM16 | sound.BankFormatStereo,
		sound.BankFormatADPCM, sound.BankFormatADPCM | sound.BankFormatStereo,
	}
	count := 0
	for _, flags := range formats {
		entry.formatFlags = flags
		entry.data = zeroSilence
		if flags&(sound.BankFormatPCM16|sound.BankFormatADPCM) == 0 {
			entry.data = unsignedSilence
		}
		for _, startup := range []int{VolumeMax, VolumeMax / 3, 1, 0} {
			setConfiguredVolume_486670(startup, VolumeFX)
			for _, live := range []int{0, 1, 100, 4850, 8126, 8192, 12000, VolumeMax} {
				for _, requested := range []int{100, 33, 1} {
					for _, eventDef := range []uint32{0x4000, 163 * 80, 163 * 255, 1} {
						def.volume = eventDef
						*fx = timer.TimerGroup{}
						fx.Timers[0].Current = uint32((live+1)%(VolumeMax+1)) << 16
						// A real GUI slider sends SetRaw. Do not advance its timer
						// in the fixture: production sample submission must do so.
						fx.Timers[0].SetRaw(uint32(live))
						name := fmt.Sprintf("flags=%d startup=%d live=%d requested=%d def=%d", flags, startup, live, requested, eventDef)
						check(name, live, requested)
						if fx.Timers[0].Current != uint32(live)<<16 || fx.Timers[0].Flags&2 == 0 {
							t.Fatalf("%s: pending raw FX timer was not updated: %+v", name, fx.Timers[0])
						}
						if fx.Timers[0].Target != uint32(live)<<16 || configuredVolume_4866A0(VolumeFX) != startup {
							t.Fatalf("%s: sample submission changed the target or startup scalar", name)
						}
						count++
					}
				}
			}
		}
	}
	// An interpolated timer must use Current, not jump directly to Target.
	// The fractional part is discarded before mixing, as in TimerGroup.Mix.
	*fx = timer.TimerGroup{}
	fx.Timers[0].Current = 8126<<16 | 0xffff
	fx.Timers[0].Target = VolumeMax << 16
	def.volume = 0x4000
	check("interpolated current, not target", 8126, 100)
	if fx.Timers[0].Current != 8126<<16|0xffff || fx.Timers[0].Target != VolumeMax<<16 {
		t.Fatalf("interpolated FX timer was snapped to its target: %+v", fx.Timers[0])
	}
	// Invalid entries must not replace a previously submitted event's metadata.
	saved := voice.UserData()
	state.bank.entries["empty"] = &nativeAudioBankEntry{}
	state.bank.entries["no-block"] = &nativeAudioBankEntry{data: []byte{0}, formatFlags: sound.BankFormatADPCM}
	for _, sample := range []string{"missing", "empty", "no-block"} {
		if state.playSampleLocked(sound.SoundShellClick, &def, sample, 33) || voice.UserData() != saved {
			t.Fatalf("invalid %q entry admitted a sample or replaced its saved event volume", sample)
		}
	}
	t.Logf("checked %d raw mono/stereo submissions plus interpolated current, original mix-before-127 quantization and per-submission event volume", count)
}

// The stock WaveOut mixer bypasses scaling at maximum centered volume.
func expectedCenteredMilesGain(volume int) float32 {
	if volume == 127 {
		return 1
	}
	return float32(volume) / 128
}
