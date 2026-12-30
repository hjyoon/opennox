package legacy

/*
#include <stdlib.h>
#include "audio_source_native.h"
*/
import "C"

import "unsafe"

//export sub_4BD280
func sub_4BD280(count, size C.int) unsafe.Pointer {
	return allocateAudioFixedPool_4BD280(int32(count), int32(size))
}

//export sub_4BD2D0
func sub_4BD2D0(p unsafe.Pointer) { freeAudioFixedPool_4BD2D0(p) }

//export sub_4BD2E0
func sub_4BD2E0(p unsafe.Pointer) unsafe.Pointer { return takeAudioPoolRecord_4BD2E0(p) }

//export sub_4BD300
func sub_4BD300(p, item unsafe.Pointer) unsafe.Pointer { return returnAudioPoolRecord_4BD300(p, item) }

//export sub_4BD340
func sub_4BD340(bank unsafe.Pointer, bytes, count, size C.int) unsafe.Pointer {
	return unsafe.Pointer(createAudioSampleCache_4BD340(bank, int32(bytes), int32(count), int32(size)))
}

//export sub_4BD3C0
func sub_4BD3C0(p unsafe.Pointer) { (*audioCacheNative)(p).destroy_4BD3C0() }

//export sub_4BD420
func sub_4BD420(p unsafe.Pointer, id C.int) unsafe.Pointer {
	return unsafe.Pointer((*audioCacheNative)(p).findLoadedSample_4BD420(int32(id)))
}

//export sub_4BD470
func sub_4BD470(p unsafe.Pointer, id C.int) unsafe.Pointer {
	return unsafe.Pointer((*audioCacheNative)(p).loadSample_4BD470(int32(id)))
}

//export sub_4BD600
func sub_4BD600(p unsafe.Pointer) C.int {
	return C.int(bool2int((*audioCacheNative)(p).evictSample_4BD600()))
}

//export sub_4BD650
func sub_4BD650(p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer((*audioCachedSampleNative)(p).retain_4BD650())
}

//export sub_4BD660
func sub_4BD660(p unsafe.Pointer) C.int { return C.int((*audioCachedSampleNative)(p).release_4BD660()) }

//export sub_4BD680
func sub_4BD680(p unsafe.Pointer) C.int {
	return C.int((*audioCachedSampleNative)(p).referenceCount_4BD680())
}

//export sub_4BD690
func sub_4BD690(p unsafe.Pointer) unsafe.Pointer {
	return (*audioCachedSampleNative)(p).recycle_4BD690()
}

//export sub_4BD710
func sub_4BD710(p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer((*audioCachedSampleNative)(p).sampleBuffer_4BD710())
}

//export sub_4866D0
func sub_4866D0(p unsafe.Pointer, index C.int) unsafe.Pointer {
	return AudioBankRecordNative(p, int32(index))
}

//export sub_486A10
func sub_486A10(p, name unsafe.Pointer) C.uint {
	return C.uint(AudioBankLookupNative(p, GoString((*C.char)(name))))
}

//export sub_486AA0
func sub_486AA0(p unsafe.Pointer, id C.int, out *C.uint32_t) C.int {
	return C.int(readAudioBankPlaybackFormat_486AA0(p, int32(id), (*uint32)(unsafe.Pointer(out))))
}

//export sub_486B60
func sub_486B60(p unsafe.Pointer, id C.int) C.int { return C.int(AudioBankSelectNative(p, int32(id))) }

//export sub_486DB0
func sub_486DB0(p unsafe.Pointer, data *C.char, size C.int) C.int {
	return C.int(AudioBankReadNative(p, (*byte)(unsafe.Pointer(data)), int32(size)))
}

//export sub_486E00
func sub_486E00(p unsafe.Pointer) unsafe.Pointer { return AudioBankCloseReadNative(p) }
