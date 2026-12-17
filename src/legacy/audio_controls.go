package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var dialogAudioDriverMirror_69F408, _ = alloc.New(uint32(0))

var (
	// The original executable stored Miles driver handles in 32-bit globals.
	// OpenNox handles are native-width opaque values, so overlaying ail.Driver on
	// those globals corrupts adjacent C state on 64-bit targets. Keep the real
	// values in Go and expose a fixed-width availability word to legacy callers.
	musicAudioDriver           ail.Driver
	musicAudioDriverLegacyWord uint32
	dialogAudioDriver_69F408   ail.Driver
)

func audioDriverLegacyMirror(drv ail.Driver) uint32 {
	if drv == 0 {
		return 0
	}
	if unsafe.Sizeof(drv) <= unsafe.Sizeof(uint32(0)) {
		return uint32(drv)
	}
	// The remaining C consumers only test this value for zero and ignore the
	// returned handle. A stable nonzero marker avoids truncating a 64-bit handle.
	return 1
}

func setMusicAudioDriver(drv ail.Driver) {
	musicAudioDriver = drv
	musicAudioDriverLegacyWord = audioDriverLegacyMirror(drv)
}

func setDialogAudioDriver_69F408(drv ail.Driver) {
	dialogAudioDriver_69F408 = drv
	*dialogAudioDriverMirror_69F408 = audioDriverLegacyMirror(drv)
}

func musicAudioDriverLegacyMirror() uint32 {
	return musicAudioDriverLegacyWord
}

func dialogAudioDriverLegacyMirror_69F408() uint32 {
	return uint32(*dialogAudioDriverMirror_69F408)
}

func MusicDriver_69BA8C() ail.Driver {
	return musicAudioDriver
}

func SetMusicDriver_69BA8C(drv ail.Driver) {
	setMusicAudioDriver(drv)
}

func LegacyCDInstallPath_413890() string {
	return alloc.GoString((*byte)(legacyCDInstallPath_413890()))
}

// DialogFileRef_40F2A9 maps an absent CSF voice field to the null reference
// returned by GAME.EXE 0040F1D0.
func DialogFileRef_40F2A9(filename string) *byte {
	if filename == "" {
		return nil
	}
	return alloc.InternCString(filename)
}

func DisableMusic_43DC00() { clientAudioStorage.musicEnabled_59DBE4 = 0 }

func MusicEnabled_43DC30() int { return int(clientAudioStorage.musicEnabled_59DBE4) }

func DisableEffectsAudio_453050() { setAudioEffectsEnabled(0) }

func setAudioEffectsEnabled(value uint32) {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	game2AudioSetFXFlag(value)
}

func EffectsAudioEnabled_453070() int {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	return int(game2AudioFXFlag())
}

func InitAudioEventService_451850(context, bank unsafe.Pointer) {
	initAudioEventServiceLocked_451850(context, bank)
}

func initAudioEventServiceLocked_451850(context, bank unsafe.Pointer) int32 {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	return initAudioEventService_451850(context, bank)
}

func StopAudioEvent_4523D0(event unsafe.Pointer) {
	stopAudioEventLocked_4523D0(event)
}

func stopAudioEventLocked_4523D0(event unsafe.Pointer) int32 {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	return stopAudioEvent_4523D0((*game2AudioEvent)(event))
}
