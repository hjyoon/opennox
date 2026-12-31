//go:build !server

package opennox

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestAudioVoiceSample43EC30(t *testing.T) {
	if os.Getenv("NOX_TEST_OPENAL") != "true" {
		t.Skip("set NOX_TEST_OPENAL=true to exercise native voice handles with null output")
	}
	const child = "OPENNOX_TEST_VOICE_SAMPLE_43EC30"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestAudioVoiceSample43EC30$", "-test.count=1", "-test.v")
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), child+"=1", "ALSOFT_DRIVERS=null", "ALSOFT_CONF="+cmd.Dir+"/openal.ini", "NOX_E2E=", "NOX_E2E_AUDIO=")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("audio sample child: %v\n%s", err, out)
		}
		t.Logf("%s", out)
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	handles.InitHigh()
	defer handles.Release()
	driver := ail.WaveOutOpen()
	if driver == 0 {
		t.Fatal("OpenAL null driver unavailable")
	}
	defer func() {
		if err := driver.Close(); err != nil {
			t.Error(err)
		}
	}()
	for _, d := range []ail.Driver{0, driver, driver} {
		digitalAudioDriver_69BAC4 = d
		voice := new(legacy.AudioVoiceNative)
		ptr := unsafe.Pointer(voice)
		result := allocateAudioVoiceSample_43EC30(ptr)
		s := voice.Sample
		if s == nil || s.OwnerVoice != ptr || s.Driver != d || s.Buffer0 == nil || s.Buffer1 == nil || s.Buffer0 == s.Buffer1 {
			t.Fatalf("incomplete sample for driver %v", d)
		}
		handle := s.Handle
		if d == 0 {
			if uint32(result) != 0x80040000 || handle != 0 {
				t.Fatalf("driver failure: %#x handle %v", result, handle)
			}
		} else if result != 0 || handle == 0 || handle.UserData() != s {
			t.Fatalf("sample owner not registered, result %#x", result)
		}
		if result := freeAudioVoiceSample_43ECB0(ptr); result != 0 || voice.Sample != nil {
			t.Fatal("sample remained attached to voice")
		}
		if driver.PlaybackStats().SampleSources != 0 || handle != 0 && handle.UserData() != nil {
			t.Fatal("released sample still owns a source or callback")
		}
	}
}
