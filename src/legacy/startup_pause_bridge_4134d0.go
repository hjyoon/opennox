package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/music"
)

var startupPauseNames4134D0 = func() *[2][6]byte {
	names, _ := alloc.New([2][6]byte{})
	for i := range names {
		copy(names[i][:], "Pause")
	}
	return names
}()

func startupPauseDefaultCell4134D0(field int) unsafe.Pointer {
	if field == 4 {
		return memmap.PtrOff(0x5D4594, 251740) // 00611CF0. Pause state before focus loss.
	}
	switch int32(field) {
	case 0:
		return unsafe.Pointer(&legacyAddressableWords.startupCDNotificationPending_611CD0)
	case 1:
		return unsafe.Pointer(&legacyAddressableWords.startupCDOpenNotification_611CD4)
	case 2:
		return unsafe.Pointer(&legacyAddressableWords.startupWasUnpaused_611CD8)
	case 3:
		return unsafe.Pointer(&legacyAddressableWords.startupMusicPaused_611CDC)
	case 5:
		return unsafe.Pointer(&legacyAddressableWords.timedPauseDeadline_611CF4)
	default:
		return nil
	}
}
func startupPauseDefaultBuffer4134D0() unsafe.Pointer { return memmap.PtrOff(0x5D4594, 251636) } // 00611C88. Original CD install path buffer.
func startupPauseString4134D0(kind uint32) unsafe.Pointer {
	if kind == 1 {
		return unsafe.Pointer(&startupPauseNames4134D0[0][0])
	}
	return unsafe.Pointer(&startupPauseNames4134D0[1][0])
}
func startupPauseDefaultService4134D0(site uint32, args []startupPauseArg4134D0) uint32 {
	switch site {
	case 0x4137f3:
		MusicModule.PopMusicPause_43DBE0()
	case 0x4138e0:
		return uint32(checkPauseNative413A50())
	case 0x413900:
		return uint32(Nox_video_inFadeTransition_44E0D0())
	case 0x4138ec, 0x413914:
		SetCoopPaused_413A00(int(int32(args[0].Word)))
	case 0x41392e, 0x413941:
		kind := args[0].Word
		identity := startupPauseCallback4134D0(kind)
		label := (*byte)(startupPauseString4134D0(kind))
		registerFocusCallback_42EBB0(kind, identity, 0, label)
	default:
		panic("unknown startup/pause service")
	}
	return 0 // void services have no original physical EAX contract.
}

var (
	MusicModule                       *music.Module
	Nox_video_inFadeTransition_44E0D0 func() int
)

func init() {
	focusHandlers.Register(startupPauseCallback4134D0(1), restorePauseOnFocusGain_413900)
	focusHandlers.Register(startupPauseCallback4134D0(2), pauseOnFocusLoss_4138E0)
}
