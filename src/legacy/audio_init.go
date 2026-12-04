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
		(*timer.TimerGroup)(audioPointers.ordinaryMusicTimer),
		(*timer.TimerGroup)(audioPointers.dialogTimer),
		LegacyCDInstallPath_413890,

		func() ail.Driver {
			drv := Sub_43F130()
			setDialogAudioDriver(drv)
			return drv
		},
		func() { MusicModule.Sub_43DBD0() },
		func() { MusicModule.Sub_43DBE0() },
		func() bool { return MusicModule.Sub_43DC40() },
		Set_dword_5d4594_831080,
		func() uint32 { return uint32(Get_dword_587000_93160()) },
	)
}

func Set_dword_5d4594_831080(v uint32) {
	*memmap.PtrUint32(0x5D4594, 831080) = v
}

func initMusic() {
	var (
		dword_5d4594_816368      *uint32            = &clientAudioStorage.music_word_816368
		dword_5d4594_816372      *uint32            = &clientAudioStorage.music_word_816372
		dword_587000_93156       *uint32            = &clientAudioStorage.music_enabled
		dword_587000_93160       *uint32            = &clientAudioStorage.music_idle
		dword_5d4594_816340      *uint32            = &clientAudioStorage.music_initialized
		counter_5d4594_816244    *timer.TimerGroup  = memmap.PtrT[timer.TimerGroup](0x5d4594, 816244)
		ptr_counter_587000_81128 **timer.TimerGroup = (**timer.TimerGroup)(unsafe.Pointer(&audioPointers.ordinaryMusicTimer))
		dword_5d4594_816348      *uint32            = &clientAudioStorage.music_state
	)
	MusicModule = music.NewModule(
		"music",
		dword_5d4594_816368,
		dword_5d4594_816372,
		&musicAudioDriver,
		dword_587000_93156,
		dword_587000_93160,
		dword_5d4594_816340,
		counter_5d4594_816244,
		ptr_counter_587000_81128,
		dword_5d4594_816348,
		func() ail.Driver {
			drv := Sub_43F130()
			setMusicAudioDriver(drv)
			return drv
		},
		checkDialogs,
		LegacyCDInstallPath_413890,
		PlatformTicks,
	)
}

func Sub_43D990() {
	MusicModule.SetNextMusic(music.MusicState{})
}

func checkDialogs() bool {
	return Dialogs.IsFallbackMode() != 0 && Dialogs.Sub_44D930()
}

func Sub_43D9B0(a1, a2 uint32) {
	MusicModule.SetNextMusic(music.MusicState{MusicIdx: a1, Volume: a2, Position: 0, D: 0})
}
