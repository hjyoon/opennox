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
	return sub_4BD720Native(p)
}

//export sub_4BD7A0
func sub_4BD7A0(p unsafe.Pointer) {
	sub_4BD7A0Native(p)
}

//export sub_4BD7C0
func sub_4BD7C0(p unsafe.Pointer) unsafe.Pointer {
	return sub_4BD7C0Native(p)
}

//export sub_4BD840
func sub_4BD840(p unsafe.Pointer) {
	sub_4BD840Native(p)
}

//export sub_4BD8C0
func sub_4BD8C0(p unsafe.Pointer) C.int {
	return C.int(sub_4BD8C0Native(p))
}

//export sub_4BD940
func sub_4BD940(p unsafe.Pointer) C.int {
	return C.int(sub_4BD940Native(p))
}

//export sub_4BD9B0
func sub_4BD9B0(p unsafe.Pointer) C.int {
	return C.int(sub_4BD9B0Native(p))
}

//export sub_4BDA60
func sub_4BDA60(p unsafe.Pointer) {
	sub_4BDA60Native(p)
}

//export sub_4BDA80
func sub_4BDA80(p unsafe.Pointer) C.int {
	return C.int(sub_4BDA80Native(p))
}

//export sub_4BDB20
func sub_4BDB20(p unsafe.Pointer) unsafe.Pointer {
	return sub_4BDB20Native(p)
}

//export sub_4BDB30
func sub_4BDB30(p unsafe.Pointer) unsafe.Pointer {
	return sub_4BDB30Native(p)
}

//export sub_4BDB40
func sub_4BDB40(p unsafe.Pointer) C.int {
	return C.int(sub_4BDB40Native(p))
}

//export sub_4BDB90
func sub_4BDB90(p, data unsafe.Pointer) {
	sub_4BDB90Native(p, data)
}

//export sub_4BDC00
func sub_4BDC00(p unsafe.Pointer) unsafe.Pointer {
	return sub_4BDC00Native(p)
}
