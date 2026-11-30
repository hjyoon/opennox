package legacy

/*
#include "GAME1_2.h"
#include "client__draw__partscrn.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var screenParticleDrawCallback = (*[0]byte)(C.nox_client_screenParticleDraw_489700)
var screenParticleDrawIdentity = unsafe.Pointer(screenParticleDrawCallback)

func callForeignScreenParticle(fn unsafe.Pointer, vp *noxrender.Viewport, p *Nox_screenParticle) {
	ccall.CallIntPtr2(fn, vp.C(), unsafe.Pointer(p))
}

//export nox_client_newScreenParticle_431540
func nox_client_newScreenParticle_431540(color, x, y, vx, vy, accel C.int, radius, interval, mode, flags C.char) *C.nox_screenParticle {
	p := newScreenParticle(int32(color), int32(x), int32(y), int32(vx), int32(vy), int32(accel),
		byte(radius), byte(interval), byte(mode), byte(flags))
	return (*C.nox_screenParticle)(unsafe.Pointer(p))
}

//export nox_client_addScreenParticle_431680
func nox_client_addScreenParticle_431680(p *C.nox_screenParticle) {
	addScreenParticle((*Nox_screenParticle)(unsafe.Pointer(p)))
}

//export sub_4316C0
func sub_4316C0(p *C.nox_screenParticle) {
	unlinkScreenParticle((*Nox_screenParticle)(unsafe.Pointer(p)))
}

//export sub_431700
func sub_431700(p *C.nox_screenParticle) {
	freeScreenParticle((*Nox_screenParticle)(unsafe.Pointer(p)))
}

//export nox_client_screenParticlesDraw_431720
func nox_client_screenParticlesDraw_431720(view *nox_draw_viewport_t) {
	drawScreenParticles(asViewport(view))
}

//export nox_client_screenParticleDraw_489700
func nox_client_screenParticleDraw_489700(view unsafe.Pointer, p *C.nox_screenParticle) C.int {
	return C.int(drawScreenParticle(asViewportP(view), (*Nox_screenParticle)(unsafe.Pointer(p))))
}
