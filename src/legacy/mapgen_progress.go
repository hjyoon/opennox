package legacy

import "C"

import "unsafe"

//export nox_xxx_mapGenSetFlags_5235F0
func nox_xxx_mapGenSetFlags_5235F0(code C.char) { setMapgenProgress(byte(code)) }

//export nox_xxx_mapGenClientText_4A9D00
func nox_xxx_mapGenClientText_4A9D00(raw *C.uchar) C.short {
	return C.short(drawMapgenProgress(unsafe.Slice((*byte)(unsafe.Pointer(raw)), 3)))
}
