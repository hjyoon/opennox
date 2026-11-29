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
	sub_431270Native()
}

//export sub_431290
func sub_431290() {
	sub_431290Native()
}

//export sub_486E30
func sub_486E30(p, voice unsafe.Pointer) C.int {
	return C.int(sub_486E30Native(p, voice))
}

//export sub_486E90
func sub_486E90(p unsafe.Pointer) C.int {
	return C.int(sub_486E90Native(p))
}

//export sub_486FA0
func sub_486FA0(p unsafe.Pointer) unsafe.Pointer {
	return sub_486FA0Native(p)
}

//export sub_486FE0
func sub_486FE0(p unsafe.Pointer) unsafe.Pointer {
	return sub_486FE0Native(p)
}

//export sub_487030
func sub_487030(p unsafe.Pointer) {
	sub_487030Native(p)
}

//export sub_487050
func sub_487050(p unsafe.Pointer) {
	sub_487050Native(p)
}

//export sub_487070
func sub_487070(p unsafe.Pointer) {
	sub_487070Native(p)
}

//export sub_487090
func sub_487090(p unsafe.Pointer) {
	sub_487090Native(p)
}

//export sub_4870A0
func sub_4870A0() {
	sub_4870A0Native()
}

//export sub_4870E0
func sub_4870E0(out unsafe.Pointer) unsafe.Pointer {
	return sub_4870E0Native(out)
}

//export sub_487100
func sub_487100(out unsafe.Pointer) unsafe.Pointer {
	return sub_487100Native(out)
}

//export sub_487150
func sub_487150(index C.int, format *C.nox_cgo_const_void) unsafe.Pointer {
	return sub_487150Native(int32(index), (unsafe.Pointer)(unsafe.Pointer(format)))
}

//export sub_4871C0
func sub_4871C0(device unsafe.Pointer, index C.int, format *C.nox_cgo_const_void) unsafe.Pointer {
	return sub_4871C0Native(device, int32(index), (unsafe.Pointer)(unsafe.Pointer(format)))
}

//export sub_4872C0
func sub_4872C0(p unsafe.Pointer) {
	sub_4872C0Native(p)
}

//export sub_487310
func sub_487310(p unsafe.Pointer) C.int {
	return C.int(sub_487310Native(p))
}

//export sub_487360
func sub_487360(index C.int, device unsafe.Pointer, slot *C.int) unsafe.Pointer {
	return sub_487360Native(int32(index), device, (*int32)(unsafe.Pointer(slot)))
}

//export sub_4873C0
func sub_4873C0(p unsafe.Pointer) C.int {
	return C.int(sub_4873C0Native(p))
}

//export sub_487590
func sub_487590(p unsafe.Pointer, format *C.nox_cgo_const_void) unsafe.Pointer {
	return sub_487590Native(p, (unsafe.Pointer)(unsafe.Pointer(format)))
}

//export sub_4875B0
func sub_4875B0(out unsafe.Pointer) unsafe.Pointer {
	return sub_4875B0Native(out)
}

//export sub_4875D0
func sub_4875D0(out unsafe.Pointer) unsafe.Pointer {
	return sub_4875D0Native(out)
}

//export sub_4875F0
func sub_4875F0() C.int {
	return C.int(sub_4875F0Native())
}

//export sub_487680
func sub_487680(p unsafe.Pointer) {
	sub_487680Native(p)
}

//export sub_4876A0
func sub_4876A0(p unsafe.Pointer) unsafe.Pointer {
	return sub_4876A0Native(p)
}

//export sub_487750
func sub_487750(p unsafe.Pointer) unsafe.Pointer {
	return sub_487750Native(p)
}

//export sub_487790
func sub_487790(p unsafe.Pointer, count C.int) C.int {
	return C.int(sub_487790Native(p, int32(count)))
}

//export sub_4877D0
func sub_4877D0(p, out unsafe.Pointer) unsafe.Pointer {
	return sub_4877D0Native(p, out)
}

//export sub_4877F0
func sub_4877F0(out unsafe.Pointer) unsafe.Pointer {
	return sub_4877F0Native(out)
}

//export sub_487810
func sub_487810(p unsafe.Pointer, kind C.int) unsafe.Pointer {
	return sub_487810Native(p, int32(kind))
}

//export sub_487910
func sub_487910(p unsafe.Pointer, kind C.int) C.int {
	return C.int(sub_487910Native(p, int32(kind)))
}

//export sub_487970
func sub_487970(p unsafe.Pointer, kind C.int) unsafe.Pointer {
	return sub_487970Native(p, int32(kind))
}

//export sub_487C30
func sub_487C30(p unsafe.Pointer) {
	sub_487C30Native(p)
}

//export sub_487C50
func sub_487C50(p, chunk unsafe.Pointer) C.int {
	return C.int(sub_487C50Native(p, chunk))
}

//export sub_487C80
func sub_487C80(p unsafe.Pointer) unsafe.Pointer {
	return sub_487C80Native(p)
}

//export sub_487D00
func sub_487D00(p *C.uint32_t) C.int {
	return C.int(sub_487D00Native((*uint32)(unsafe.Pointer(p))))
}

//export sub_487D30
func sub_487D30(p, data unsafe.Pointer, size C.int) unsafe.Pointer {
	return sub_487D30Native(p, data, int32(size))
}

//export sub_487D60
func sub_487D60(p unsafe.Pointer) unsafe.Pointer {
	return sub_487D60Native(p)
}
