package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var focusServiceMarkers [3]byte
var audioFocusResume = unsafe.Pointer(&focusServiceMarkers[0])
var audioFocusPause = unsafe.Pointer(&focusServiceMarkers[1])
var inputFocusReset = unsafe.Pointer(&focusServiceMarkers[2])

func init() {
	installAudioFocus(audioFocusResume, audioFocusPause)
	installInputFocus(inputFocusReset)
}

func installAudioFocus(resume, pause unsafe.Pointer) {
	audioFocusResume, audioFocusPause = resume, pause
	focusHandlers.Register(resume, func(int32) { setAudioFocusPaused(false) })
	focusHandlers.Register(pause, func(int32) { setAudioFocusPaused(true) })
}

func installInputFocus(reset unsafe.Pointer) {
	inputFocusReset = reset
	focusHandlers.Register(reset, func(value int32) { ResetClientInput_430140(int(value)) })
}

func setAudioFocusPaused(paused bool) {
	if DigitalAudioDriver_43F130 != nil {
		DigitalAudioDriver_43F130().SetPlaybackPaused(paused)
	}
}

func RegisterFocusCallback_42EBB0(kind int, callback unsafe.Pointer, argument int, label string) {
	registerFocusCallback_42EBB0(uint32(kind), callback, int32(argument), alloc.InternCString(label))
}

func AudioFocusResumeCallback_43E910() unsafe.Pointer { return audioFocusResume }

func AudioFocusPauseCallback_43E8E0() unsafe.Pointer { return audioFocusPause }

func InputFocusResetCallback_430140() unsafe.Pointer { return inputFocusReset }
