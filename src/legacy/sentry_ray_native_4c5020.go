package legacy

/*
#include "GAME1_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "client__video__draw_common.h"
*/
import "C"

import (
	"encoding/binary"
	"image"
	"unsafe"
)

//export nox_xxx_colorInit_4C4FD0
func nox_xxx_colorInit_4C4FD0() C.int {
	return C.int(InitSentryPalette_4C4FD0())
}

//export nox_client_addSentryRay_4C5020
func nox_client_addSentryRay_4C5020(x1, y1, x2, y2 C.uint16_t) C.int {
	return C.int(addSentryRayNative4C5020([4]uint16{uint16(x1), uint16(y1), uint16(x2), uint16(y2)}))
}

//export nox_client_sentryRayCount_4C5020
func nox_client_sentryRayCount_4C5020() C.int {
	return C.int(legacyAddressableWords.sentryRayCount_7170DC)
}

//export nox_client_sentryRayAt_4C5020
func nox_client_sentryRayAt_4C5020(index C.int, ray *C.uint16_t) C.int {
	if ray == nil || index < 0 || index >= nox_client_sentryRayCount_4C5020() {
		return 0
	}
	*(*[4]uint16)(unsafe.Pointer(ray)) = *sentryRaySlot4C5020(int(index))
	return 1
}

//export sub_4C5020
func sub_4C5020(data *C.nox_sentry_const_u8_t) C.int {
	raw := unsafe.Slice((*byte)(unsafe.Pointer(data)), 9)
	var ray [4]uint16
	for i := range ray {
		ray[i] = binary.LittleEndian.Uint16(raw[1+i*2:])
	}
	return C.int(addSentryRayNative4C5020(ray))
}

//export nox_client_sentryRayScreenPosition_4C5060
func nox_client_sentryRayScreenPosition_4C5060(vp *C.nox_sentry_const_viewport_t, ray *C.nox_sentry_const_u16_t, from, to *C.int2) {
	first, last := sentryRayScreenPosition4C5060(asViewportP(unsafe.Pointer(vp)), *(*[4]uint16)(unsafe.Pointer(ray)))
	*from = C.int2{field_0: C.int(first.X), field_4: C.int(first.Y)}
	*to = C.int2{field_0: C.int(last.X), field_4: C.int(last.Y)}
}

//export sub_4C5060
func sub_4C5060(vp *C.nox_draw_viewport_t) C.int {
	return C.int(drawSentryRays4C5060(asViewport(vp)))
}

//export sub_4C51D0
func sub_4C51D0(from, to *C.int2) C.int {
	return C.int(drawSentryRaySegment4C51D0(image.Pt(int(from.field_0), int(from.field_4)), image.Pt(int(to.field_0), int(to.field_4))))
}
