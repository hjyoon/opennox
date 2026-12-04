//go:build !server

package dialog

import (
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
	timer.PlatformTicks = platformTicks

	handles.InitHigh()
	t.Cleanup(func() {
		handles.Release()
	})
	// Initialize audio.
	ail.Startup()
	dr := ail.WaveOutOpen()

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
