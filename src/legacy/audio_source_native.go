package legacy

/*
#include "audio_source_native.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
)

//export sub_43EDB0
func sub_43EDB0(handle C.HSAMPLE) {
	notifyAudioSampleEnd_43EDB0(ail.Sample(unsafe.Pointer(handle)))
}

//export sub_43EE00
func sub_43EE00(p unsafe.Pointer) C.int {
	return C.int(fillAudioSampleBuffers_43EE00(p))
}

//export sub_4BD720
func sub_4BD720(p unsafe.Pointer) unsafe.Pointer {
	return allocateAudioVoice_4BD720(p)
}

//export sub_4BD7A0
func sub_4BD7A0(p unsafe.Pointer) {
	freeAudioVoice_4BD7A0(p)
}

//export sub_4BD7C0
func sub_4BD7C0(p unsafe.Pointer) unsafe.Pointer {
	return resetAudioVoice_4BD7C0(p)
}

//export sub_4BD840
func sub_4BD840(p unsafe.Pointer) {
	mixAudioVoiceTimers_4BD840(p)
}

//export sub_4BD8C0
func sub_4BD8C0(p unsafe.Pointer) C.int {
	return C.int(refillAudioVoice_4BD8C0(p))
}

//export sub_4BD940
func sub_4BD940(p unsafe.Pointer) C.int {
	return C.int(restartAudioVoice_4BD940(p))
}

//export sub_4BD9B0
func sub_4BD9B0(p unsafe.Pointer) C.int {
	return C.int(finishAudioVoice_4BD9B0(p))
}

//export sub_4BDA60
func sub_4BDA60(p unsafe.Pointer) {
	destroyAudioVoice_4BDA60(p)
}

//export sub_4BDA80
func sub_4BDA80(p unsafe.Pointer) C.int {
	return C.int(stopAudioVoice_4BDA80(p))
}

//export sub_4BDB20
func sub_4BDB20(p unsafe.Pointer) unsafe.Pointer {
	return reserveAudioVoice_4BDB20(p)
}

//export sub_4BDB30
func sub_4BDB30(p unsafe.Pointer) unsafe.Pointer {
	return releaseAudioVoiceReservation_4BDB30(p)
}

//export sub_4BDB40
func sub_4BDB40(p unsafe.Pointer) C.int {
	return C.int(playAudioVoice_4BDB40(p))
}

//export sub_4BDB90
func sub_4BDB90(p, data unsafe.Pointer) {
	attachAudioVoiceBuffer_4BDB90(p, data)
}

//export sub_4BDC00
func sub_4BDC00(p unsafe.Pointer) unsafe.Pointer {
	return resetAudioVoiceFlagsAndRepeat_4BDC00(p)
}
