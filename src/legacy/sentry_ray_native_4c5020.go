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
func nox_client_addSentryRay_4C5020(startWorldX, startWorldY, endWorldX, endWorldY C.uint16_t) C.int {
	return C.int(enqueueSentryRay_4C5020(sentryRayEndpointsPE32{
		startWorldX: uint16(startWorldX), startWorldY: uint16(startWorldY),
		endWorldX: uint16(endWorldX), endWorldY: uint16(endWorldY),
	}))
}

//export nox_client_sentryRayCount_4C5020
func nox_client_sentryRayCount_4C5020() C.int {
	return C.int(legacyAddressableWords.sentryRayCount_7170DC)
}

//export nox_client_sentryRayAt_4C5020
func nox_client_sentryRayAt_4C5020(rayIndex C.int, endpoints *C.uint16_t) C.int {
	if endpoints == nil || rayIndex < 0 || rayIndex >= nox_client_sentryRayCount_4C5020() {
		return 0
	}
	*(*sentryRayEndpointsPE32)(unsafe.Pointer(endpoints)) = *sentryRaySlot_4C5020(int(rayIndex))
	return 1
}

//export sub_4C5020
func sub_4C5020(packet *C.nox_sentry_const_u8_t) C.int {
	raw := unsafe.Slice((*byte)(unsafe.Pointer(packet)), 1+sentryRayEndpointStride)
	return C.int(enqueueSentryRay_4C5020(sentryRayEndpointsPE32{
		startWorldX: binary.LittleEndian.Uint16(raw[1:3]),
		startWorldY: binary.LittleEndian.Uint16(raw[3:5]),
		endWorldX:   binary.LittleEndian.Uint16(raw[5:7]),
		endWorldY:   binary.LittleEndian.Uint16(raw[7:9]),
	}))
}

//export nox_client_sentryRayScreenPosition_4C5060
func nox_client_sentryRayScreenPosition_4C5060(viewport *C.nox_sentry_const_viewport_t, endpoints *C.nox_sentry_const_u16_t, screenStart, screenEnd *C.int2) {
	rayStart, rayEnd := sentryRayScreenPosition4C5060(asViewportP(unsafe.Pointer(viewport)), *(*sentryRayEndpointsPE32)(unsafe.Pointer(endpoints)))
	*screenStart = C.int2{field_0: C.int(rayStart.X), field_4: C.int(rayStart.Y)}
	*screenEnd = C.int2{field_0: C.int(rayEnd.X), field_4: C.int(rayEnd.Y)}
}

//export sub_4C5060
func sub_4C5060(vp *C.nox_draw_viewport_t) C.int {
	return C.int(drawSentryRays4C5060(asViewport(vp)))
}

//export sub_4C51D0
func sub_4C51D0(segmentStart, segmentEnd *C.int2) C.int {
	return C.int(drawSentryRaySegment4C51D0(
		image.Pt(int(segmentStart.field_0), int(segmentStart.field_4)),
		image.Pt(int(segmentEnd.field_0), int(segmentEnd.field_4)),
	))
}
