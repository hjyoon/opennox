package legacy

/*
#include "client__draw__fx.h"
#include "client__draw__lightning.h"
*/
import "C"

import "unsafe"

//export nox_xxx_drawLightningStep_4BB070
func nox_xxx_drawLightningStep_4BB070(start, end C.uint32_t) C.int {
	return C.int(drawLightningStep_4BB070(uint32(start), uint32(end)))
}

//export nox_xxx_lightningProc2_4BAE60
func nox_xxx_lightningProc2_4BAE60(from, to *C.int2, mode C.int, bounds *C.short, layers, sideLayers, core C.int) C.int {
	return C.int(drawLightningLayers_4BAE60((*rayPoint)(unsafe.Pointer(from)), (*rayPoint)(unsafe.Pointer(to)), int32(mode), (*int16)(unsafe.Pointer(bounds)), int32(layers), int32(sideLayers), int32(core)))
}

//export nox_thing_lightning_draw
func nox_thing_lightning_draw(view *C.int, dr *nox_drawable) C.int {
	return C.int(drawNormalLightning(asViewportP(unsafe.Pointer(view)), asDrawable(dr)))
}

//export nox_thing_chain_lightning_bolt_draw
func nox_thing_chain_lightning_bolt_draw(view *C.int, dr *nox_drawable) C.int {
	return C.int(drawNormalLightning(asViewportP(unsafe.Pointer(view)), asDrawable(dr)))
}

//export nox_thing_energy_bolt_draw
func nox_thing_energy_bolt_draw(view *C.int, dr *nox_drawable) C.int {
	return C.int(drawEnergyLightning(asViewportP(unsafe.Pointer(view)), asDrawable(dr)))
}

//export nox_thing_green_bolt_draw
func nox_thing_green_bolt_draw(view *C.int, dr *nox_drawable) C.int {
	return C.int(drawGreenLightning(asViewportP(unsafe.Pointer(view)), asDrawable(dr)))
}
