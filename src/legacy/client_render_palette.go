package legacy

/*
#include "client_render_palette.h"
*/
import "C"

import "unsafe"

// The renderer publishes addresses of these color cells for the process lifetime.
var renderPalette = (*C.nox_render_palette)(unsafe.Pointer(clientRenderColors))

var _ [C.sizeof_nox_render_palette]byte = [unsafe.Sizeof(clientRenderPalette{})]byte{}

//export nox_render_palette_storage
func nox_render_palette_storage() *C.nox_render_palette {
	return renderPalette
}
