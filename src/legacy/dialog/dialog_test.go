//go:build !server

package dialog

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/shoenig/test/must"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func platformTicks() uint64 {
	return uint64(platform.Ticks() / time.Millisecond)
}

func newTestDialog(t *testing.T) *Dialog {
	oldClock := timer.PlatformTicks
	timer.PlatformTicks = platformTicks
	t.Cleanup(func() { timer.PlatformTicks = oldClock })

	handles.InitHigh()
	t.Cleanup(func() {
		handles.Release()
	})
	// Initialize audio.
	ail.Startup()
	dr := ail.WaveOutOpen()
	t.Cleanup(ail.Shutdown)

	pushMusicPause := func() {}
	popMusicPause := func() {}
	musicStreamActive := func() bool { return false }
	setInitWord_69F3FC := func(v uint32) {
	}
	musicUsingCDInstallPath := func() uint32 {
		return 0
	}

	var (
		playbackPhase_69F324      uint32
		initialized_69F3F8        uint32
		musicPauseHeld_69F400     uint32
		audioDriver_69F408        ail.Driver
		usingCDInstallPath_5A4FE8 uint32
		enabled_5A4FE0            uint32
		playingVolume_69F320      uint32
	)

	sm := strman.New()
	err := sm.ReadJSON("testdata/dialogs.json")
	must.NoError(t, err)
	return NewDialog(
		"testdata",
		&enabled_5A4FE0,
		&playbackPhase_69F324,
		&musicPauseHeld_69F400,
		&usingCDInstallPath_5A4FE8,
		&initialized_69F3F8,
		&audioDriver_69F408,
		&playingVolume_69F320,
		func() *strman.StringManager {
			return sm
		},
		new(timer.TimerGroup),
		new(timer.TimerGroup),
		new(timer.TimerGroup),
		new(timer.TimerGroup),
		nil,

		func() ail.Driver {
			return dr
		},
		pushMusicPause,
		popMusicPause,
		musicStreamActive,

		setInitWord_69F3FC,
		musicUsingCDInstallPath,
	)
}

func TestDialogIntegration(t *testing.T) {
	// The dialog state machine needs a working stream but no physical device.
	// OpenAL Soft's null backend makes this deterministic on headless hosts.
	t.Setenv("ALSOFT_DRIVERS", "null")
	d := newTestDialog(t)

	must.EqOp(t, false, d.IsInitialized())
	must.EqOp(t, 0, d.State())
	must.EqOp(t, "", d.RequestedFile())
	must.EqOp(t, "", d.CurrentPlayingFile())

	d.InitDialogAudio_44D810() // Part of init, one file being load with volume 0
	must.EqOp(t, 0, d.State())
	must.EqOp(t, "empty", d.RequestedFile())
	must.EqOp(t, "", d.CurrentPlayingFile())
	must.EqOp(t, true, d.IsInitialized())

	d.UpdateDialogAudio_44D3A0()
	must.EqOp(t, 2, d.State())
	d.UpdateDialogAudio_44D3A0()
	must.EqOp(t, 3, d.State())
	must.EqOp(t, "empty", d.RequestedFile())
	must.EqOp(t, "empty", d.CurrentPlayingFile())

	must.EqOp(t, 4, d.GetStream().Status())
	must.EqOp(t, 0, d.GetStream().Position())
}

func TestMissingDialogFileReturnsDirectlyToIdle(t *testing.T) {
	t.Setenv("ALSOFT_DRIVERS", "null")
	for _, tc := range []struct {
		name string
		cd   func() string
	}{
		{"without_cd_lookup", nil},
		{"without_cd_path", func() string { return "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newTestDialog(t)
			d.cdInstallDir = tc.cd
			d.InitDialogAudio_44D810()
			d.QueueDialogFile_44D900("missing-dialog-fixture", 100)
			d.UpdateDialogAudio_44D3A0()
			if d.State() != dialogIdle || d.DialogAudioActive_44D930() {
				t.Fatalf("missing file left phase %d and request %q", d.State(), d.RequestedFile())
			}
		})
	}
}

func TestDialogReplacesEqualFilenamesFromDistinctReferences(t *testing.T) {
	t.Setenv("ALSOFT_DRIVERS", "null")
	d := newTestDialog(t)
	d.dir = filepath.Join(t.TempDir(), "release.v1")
	if err := os.Mkdir(d.dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/empty.wav")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d.dir, "empty.wav"), data, 0600); err != nil {
		t.Fatal(err)
	}
	first, next := []byte("empty\x00"), []byte("empty\x00")
	d.InitDialogAudio_44D810()
	d.QueueDialogFileRef_44D900(&first[0], 100)
	d.UpdateDialogAudio_44D3A0()
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogPlaying {
		t.Fatalf("first request phase = %d, want playing", d.State())
	}
	d.QueueDialogFileRef_44D900(&first[0], 100)
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogPlaying {
		t.Fatalf("same reference changed playing phase to %d", d.State())
	}
	d.QueueDialogFileRef_44D900(&next[0], 100)
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogFadingOut {
		t.Fatalf("different reference kept phase %d, want fading out", d.State())
	}
	d.fadeTimers_69F330.Timers[0].Current = 0
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogIdle || !d.DialogAudioActive_44D930() {
		t.Fatalf("old dialogue closed in phase %d with request %q", d.State(), d.RequestedFile())
	}
}
