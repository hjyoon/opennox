package legacy

/*
#include "client__draw__glyphdraw.h"
*/
import "C"

import "unsafe"

//export nox_thing_glyph_draw
func nox_thing_glyph_draw(view *C.int, drawable *C.nox_drawable) C.int {
	return C.int(drawGlyphThing(asViewportP(unsafe.Pointer(view)), asDrawable(drawable)))
}
