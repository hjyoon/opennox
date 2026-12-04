package legacy

import (
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/dialog"
	"github.com/opennox/opennox/v1/legacy/music"
	"github.com/opennox/opennox/v1/legacy/timer"
)

var (
	Dialogs            *dialog.Dialog
	dialogFallbackMode uint32 = 1
)

func initDialog() {
	Dialogs = dialog.NewDialog(
		"dialog",
		&briefingStorage.dialogEnabled,
		&clientAudioStorage.dialog_state, &clientAudioStorage.dialog_flag, &dialogFallbackMode, &clientAudioStorage.dialog_initialized, &dialogAudioDriver,
		memmap.PtrUint32(0x5D4594, 830860),
		func() *strman.StringManager {
			return GetServer().S().Strings()
		},
		memmap.PtrT[timer.TimerGroup](0x5D4594, 830876),
		memmap.PtrT[timer.TimerGroup](0x5D4594, 830980),
		(*timer.TimerGroup)(audioPointers.masterVolumeTimers_59ACE8),
		(*timer.TimerGroup)(audioPointers.dialogTimer),
		LegacyCDInstallPath_413890,

		func() ail.Driver {
			drv := DigitalAudioDriver_43F130()
			setDialogAudioDriver(drv)
			return drv
		},
		func() { MusicModule.PushMusicPause_43DBD0() },
		func() { MusicModule.PopMusicPause_43DBE0() },
		func() bool { return MusicModule.MusicStreamActive_43DC40() },
		Set_dword_5d4594_831080,
		func() uint32 { return uint32(MusicUsingCDInstallPath_59DBE8()) },
	)
}

func Set_dword_5d4594_831080(v uint32) {
	*memmap.PtrUint32(0x5D4594, 831080) = v
}

func initMusic() {
	var (
		musicStackDepth_69BA84    *uint32            = &clientAudioStorage.musicStackDepth_69BA84
		musicScopeDepth_69BA88    *uint32            = &clientAudioStorage.musicScopeDepth_69BA88
		musicEnabled_59DBE4       *uint32            = &clientAudioStorage.musicEnabled_59DBE4
		usingCDInstallPath_59DBE8 *uint32            = &clientAudioStorage.musicUsingCDInstallPath_59DBE8
		initialized_69BA68        *uint32            = &clientAudioStorage.musicInitialized_69BA68
		musicVolumeTimers_69BA08  *timer.TimerGroup  = memmap.PtrT[timer.TimerGroup](0x5d4594, 816244)
		masterVolumeTimers_59ACE8 **timer.TimerGroup = (**timer.TimerGroup)(unsafe.Pointer(&audioPointers.masterVolumeTimers_59ACE8))
		playbackPhase_69BA70      *uint32            = &clientAudioStorage.musicPlaybackPhase_69BA70
	)
	MusicModule = music.NewModule(
		"music",
		musicStackDepth_69BA84,
		musicScopeDepth_69BA88,
		&musicAudioDriver,
		musicEnabled_59DBE4,
		usingCDInstallPath_59DBE8,
		initialized_69BA68,
		musicVolumeTimers_69BA08,
		masterVolumeTimers_59ACE8,
		playbackPhase_69BA70,
		func() ail.Driver {
			drv := DigitalAudioDriver_43F130()
			setMusicAudioDriver(drv)
			return drv
		},
		dialogBlocksCDFallback,
		LegacyCDInstallPath_413890,
		PlatformTicks,
	)
}

func QueueMusicStop_43D990() {
	MusicModule.QueueMusicRequest_43D9E0(music.MusicState{})
}

func dialogBlocksCDFallback() bool {
	return Dialogs.IsFallbackMode() != 0 && Dialogs.Sub_44D930()
}

func QueueMusicTrack_43D9B0(trackIndex, volume uint32) {
	MusicModule.QueueMusicRequest_43D9E0(music.MusicState{TrackIndex: trackIndex, Volume: volume, Position: 0, SavedWord12: 0})
}
