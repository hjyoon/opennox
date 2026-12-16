package opennox

import (
	"math"
	"os"
	"os/exec"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/timer"
	"github.com/opennox/opennox/v1/server"
)

func TestAudioStartup4310B0ContinuesWithoutDevice(t *testing.T) {
	const child = "OPENNOX_TEST_AUDIO_STARTUP_4310B0"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestAudioStartup4310B0ContinuesWithoutDevice$", "-test.count=1")
		// Select the existing no-output backend with no mock device. The
		// audio backend is cached on first use, so run this in a subprocess.
		cmd.Env = append(os.Environ(), child+"=1", "NOX_E2E=audio-startup-test", "NOX_E2E_AUDIO=mock", "NOX_E2E_AUDIO_HANDLES=")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("device fallback failed: %v\n%s", err, output)
		}
		return
	}

	handles.InitHigh()
	t.Cleanup(handles.Release)
	legacy.InitBlobData()
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	noxServer = &Server{Server: world}
	setConfiguredVolume_486670(0x1200, VolumeMusic)
	setConfiguredVolume_486670(0x2400, VolumeDialog)
	setConfiguredVolume_486670(0x3600, VolumeFX)

	if result := nox_audio_initall(1); result != 1 {
		t.Fatalf("audio startup without a device = %d, want 1", result)
	}
	if digitalAudioDriver_69BAC4 != 0 || audioServiceTimer_59DEF8 != math.MaxUint32 {
		t.Fatal("failed device left live hardware resources")
	}
	if !legacy.Dialogs.IsInitialized() || legacy.MusicInitialized_69BA68() == 0 {
		t.Fatal("dialog and music startup must complete without a device")
	}
	if legacy.DialogAudioEnabled_44D990() != 0 || legacy.MusicEnabled_43DC30() != 0 {
		t.Fatal("audio playback was enabled without a device")
	}
	music := (*timer.Timer)(legacy.MusicVolumeTimers_59DBEC()).Target
	dialog := (*timer.Timer)(legacy.DialogVolumeTimers_5A4FE4()).Target
	effects := (*timer.Timer)(legacy.EffectsVolumeTimers_5A601C()).Target
	if music != 0x1200<<16 || dialog != 0x2400<<16 || effects != 0x3600<<16 {
		t.Fatalf("configured volume targets = %#x/%#x/%#x", music, dialog, effects)
	}
}
