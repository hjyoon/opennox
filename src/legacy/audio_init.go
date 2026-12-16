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

const (
	dialogAudioDataOffset_69F320   = 0x69F320 - 0x5D4594
	musicVolumeTimersOffset_69BA08 = 0x69BA08 - 0x5D4594
)

type dialogAudioData struct {
	playingVolume uint32           // PE32 0069F320, volume of the active stream.
	_             [12]byte         // PE32 0069F324–0069F32F.
	fadeTimers    timer.TimerGroup // PE32 0069F330, initialized by 0044D83D.
	_             [8]byte          // PE32 0069F390–0069F397.
	volumeTimers  timer.TimerGroup // PE32 0069F398, read by the mixer at 0044D5C9.
	_             uint32           // PE32 0069F3F8, owned by clientAudioStorage.
	startupWord   uint32           // PE32 0069F3FC, cleared at 0044D87D.
}

var (
	_ [0x10]byte = [unsafe.Offsetof(dialogAudioData{}.fadeTimers)]byte{}
	_ [0x78]byte = [unsafe.Offsetof(dialogAudioData{}.volumeTimers)]byte{}
	_ [0xDC]byte = [unsafe.Offsetof(dialogAudioData{}.startupWord)]byte{}
)

func dialogAudioData_69F320() *dialogAudioData {
	return memmap.PtrT[dialogAudioData](0x5D4594, dialogAudioDataOffset_69F320)
}

var (
	Dialogs                         *dialog.Dialog
	dialogUsingCDInstallPath_5A4FE8 uint32 = 1
)

func initDialog() {
	data := dialogAudioData_69F320()
	d := dialog.NewDialog(
		"dialog",
		&briefingStorage.dialogEnabled_5A4FE0,
		&clientAudioStorage.dialogPlaybackPhase_69F324,
		&clientAudioStorage.dialogMusicPauseHeld_69F400,
		&dialogUsingCDInstallPath_5A4FE8,
		&clientAudioStorage.dialogInitialized_69F3F8,
		&dialogAudioDriver_69F408,
		&data.playingVolume,
		func() *strman.StringManager {
			return GetServer().S().Strings()
		},
		&data.fadeTimers,
		&data.volumeTimers,
		(*timer.TimerGroup)(audioPointers.masterVolumeTimers_59ACE8),
		(*timer.TimerGroup)(audioPointers.dialogVolumeTimers_5A4FE4),
		LegacyCDInstallPath_413890,

		func() ail.Driver {
			drv := DigitalAudioDriver_43F130()
			setDialogAudioDriver_69F408(drv)
			return drv
		},
		func() { MusicModule.PushMusicPause_43DBD0() },
		func() { MusicModule.PopMusicPause_43DBE0() },
		func() bool { return MusicModule.MusicStreamActive_43DC40() },
		SetDialogInitWord_69F3FC,
		func() uint32 { return uint32(MusicUsingCDInstallPath_59DBE8()) },
	)
	d.BindVolumeTimerSlots(
		(**timer.TimerGroup)(unsafe.Pointer(&audioPointers.masterVolumeTimers_59ACE8)),
		(**timer.TimerGroup)(unsafe.Pointer(&audioPointers.dialogVolumeTimers_5A4FE4)),
	)
	Dialogs = d
}

func SetDialogInitWord_69F3FC(v uint32) {
	dialogAudioData_69F320().startupWord = v
}

func initMusic() {
	MusicModule = music.NewModule(
		"music",
		&clientAudioStorage.musicStackDepth_69BA84,
		&clientAudioStorage.musicScopeDepth_69BA88,
		&musicAudioDriver,
		&clientAudioStorage.musicEnabled_59DBE4,
		&clientAudioStorage.musicUsingCDInstallPath_59DBE8,
		&clientAudioStorage.musicInitialized_69BA68,
		memmap.PtrT[timer.TimerGroup](0x5D4594, musicVolumeTimersOffset_69BA08),
		(**timer.TimerGroup)(unsafe.Pointer(&audioPointers.masterVolumeTimers_59ACE8)),
		&clientAudioStorage.musicPlaybackPhase_69BA70,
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
	return Dialogs.IsFallbackMode() != 0 && Dialogs.DialogAudioActive_44D930()
}

func QueueMusicTrack_43D9B0(trackIndex, volume uint32) {
	MusicModule.QueueMusicRequest_43D9E0(music.MusicState{TrackIndex: trackIndex, Volume: volume, Position: 0, SavedWord12: 0})
}
