package legacy

/*
#include "defs.h"
#include "noxstring.h"
*/
import "C"

//export nox_xxx_clientDrawAll_436100_draw_A
func nox_xxx_clientDrawAll_436100_draw_A() { Nox_xxx_clientDrawAll_436100_draw_A() }

//export nox_xxx_clientDrawAll_436100_draw_B
func nox_xxx_clientDrawAll_436100_draw_B() { Nox_xxx_clientDrawAll_436100_draw_B() }

//export sub_436F50
func sub_436F50() C.int { return C.int(drawClientMapDebugOverlay()) }

//export nox_xxx_getRandomName_4358A0
func nox_xxx_getRandomName_4358A0() *C.char { return internCStr(Nox_xxx_getRandomName_4358A0()) }
