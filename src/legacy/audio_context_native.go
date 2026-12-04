package legacy

/*
#include "audio_source_native.h"
#include "cgo_const.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

func init() {
	audioCallbackIdentities = [4]unsafe.Pointer{C.sub_4BD8C0, C.sub_4BD940, C.sub_4BD9B0, C.sub_4873C0}
}

func callForeignAudio(callback, object unsafe.Pointer) int32 {
	return int32(ccall.CallIntPtr(callback, object))
}

func callForeignAudioVoid(callback, object unsafe.Pointer) {
	ccall.CallVoidPtr(callback, object)
}

//export sub_431270
func sub_431270() {
	releasePlaybackAudioContext_431270()
}

//export sub_431290
func sub_431290() {
	stopPlaybackAudioVoices_431290()
}

//export sub_486E30
func sub_486E30(p, voice unsafe.Pointer) C.int {
	return C.int(linkAudioVoice_486E30(p, voice))
}

//export sub_486E90
func sub_486E90(p unsafe.Pointer) C.int {
	return C.int(unlinkAudioVoice_486E90(p))
}

//export sub_486FA0
func sub_486FA0(p unsafe.Pointer) unsafe.Pointer {
	return registerAudioDevice_486FA0(p)
}

//export sub_486FE0
func sub_486FE0(p unsafe.Pointer) unsafe.Pointer {
	return createAudioDevice_486FE0(p)
}

//export sub_487030
func sub_487030(p unsafe.Pointer) {
	freeAudioDevice_487030(p)
}

//export sub_487050
func sub_487050(p unsafe.Pointer) {
	linkAudioDevice_487050(p)
}

//export sub_487070
func sub_487070(p unsafe.Pointer) {
	destroyAudioDevice_487070(p)
}

//export sub_487090
func sub_487090(p unsafe.Pointer) {
	unlinkAudioDevice_487090(p)
}

//export sub_4870A0
func sub_4870A0() {
	destroyAllAudioDevices_4870A0()
}

//export sub_4870E0
func sub_4870E0(out unsafe.Pointer) unsafe.Pointer {
	return firstAudioDevice_4870E0(out)
}

//export sub_487100
func sub_487100(out unsafe.Pointer) unsafe.Pointer {
	return nextAudioDevice_487100(out)
}

//export sub_487150
func sub_487150(index C.int, format *C.nox_cgo_const_void) unsafe.Pointer {
	return acquireAudioContext_487150(int32(index), (unsafe.Pointer)(unsafe.Pointer(format)))
}

//export sub_4871C0
func sub_4871C0(device unsafe.Pointer, index C.int, format *C.nox_cgo_const_void) unsafe.Pointer {
	return createAudioDeviceContext_4871C0(device, int32(index), (unsafe.Pointer)(unsafe.Pointer(format)))
}

//export sub_4872C0
func sub_4872C0(p unsafe.Pointer) {
	freeAudioDeviceContext_4872C0(p)
}

//export sub_487310
func sub_487310(p unsafe.Pointer) C.int {
	return C.int(linkAudioContext_487310(p))
}

//export sub_487360
func sub_487360(index C.int, device unsafe.Pointer, slot *C.int) unsafe.Pointer {
	return resolveAudioContextSlot_487360(int32(index), device, (*int32)(unsafe.Pointer(slot)))
}

//export sub_4873C0
func sub_4873C0(p unsafe.Pointer) C.int {
	return C.int(refreshAudioContext_4873C0(p))
}

//export sub_487590
func sub_487590(p unsafe.Pointer, format *C.nox_cgo_const_void) unsafe.Pointer {
	return setAudioContextFormat_487590(p, (unsafe.Pointer)(unsafe.Pointer(format)))
}

//export sub_4875B0
func sub_4875B0(out unsafe.Pointer) unsafe.Pointer {
	return firstAudioContext_4875B0(out)
}

//export sub_4875D0
func sub_4875D0(out unsafe.Pointer) unsafe.Pointer {
	return nextAudioContext_4875D0(out)
}

//export sub_4875F0
func sub_4875F0() C.int {
	return C.int(destroyAllAudioContexts_4875F0())
}

//export sub_487680
func sub_487680(p unsafe.Pointer) {
	destroyAudioContext_487680(p)
}

//export sub_4876A0
func sub_4876A0(p unsafe.Pointer) unsafe.Pointer {
	return unlinkAudioContext_4876A0(p)
}

//export sub_487750
func sub_487750(p unsafe.Pointer) unsafe.Pointer {
	return createAudioContextVoice_487750(p)
}

//export sub_487790
func sub_487790(p unsafe.Pointer, count C.int) C.int {
	return C.int(allocateAudioContextVoices_487790(p, int32(count)))
}

//export sub_4877D0
func sub_4877D0(p, out unsafe.Pointer) unsafe.Pointer {
	return firstAudioVoice_4877D0(p, out)
}

//export sub_4877F0
func sub_4877F0(out unsafe.Pointer) unsafe.Pointer {
	return nextAudioVoice_4877F0(out)
}

//export sub_487810
func sub_487810(p unsafe.Pointer, kind C.int) unsafe.Pointer {
	return selectAudioVoice_487810(p, int32(kind))
}

//export sub_487910
func sub_487910(p unsafe.Pointer, kind C.int) C.int {
	return C.int(destroyAudioVoicesByKind_487910(p, int32(kind)))
}

//export sub_487970
func sub_487970(p unsafe.Pointer, kind C.int) unsafe.Pointer {
	return stopAudioVoicesByKind_487970(p, int32(kind))
}

//export sub_487C30
func sub_487C30(p unsafe.Pointer) {
	initAudioBuffer_487C30(p)
}

//export sub_487C50
func sub_487C50(p, chunk unsafe.Pointer) C.int {
	return C.int(appendAudioChunk_487C50(p, chunk))
}

//export sub_487C80
func sub_487C80(p unsafe.Pointer) unsafe.Pointer {
	return firstAudioBufferChunk_487C80(p)
}

//export sub_487D00
func sub_487D00(p *C.uint32_t) C.int {
	return C.int(computeAudioFormatRate_487D00((*uint32)(unsafe.Pointer(p))))
}

//export sub_487D30
func sub_487D30(p, data unsafe.Pointer, size C.int) unsafe.Pointer {
	return initAudioChunk_487D30(p, data, int32(size))
}

//export sub_487D60
func sub_487D60(p unsafe.Pointer) unsafe.Pointer {
	return clearAudioChunkBuffer_487D60(p)
}
