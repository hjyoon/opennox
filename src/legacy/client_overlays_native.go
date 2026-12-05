package legacy

/*
#include "defs.h"
#include "noxstring.h"
*/
import "C"

//export nox_xxx_clientDrawAll_436100_draw_A
func nox_xxx_clientDrawAll_436100_draw_A() { DrawClientProgressOverlay_43625C() }

//export nox_xxx_clientDrawAll_436100_draw_B
func nox_xxx_clientDrawAll_436100_draw_B() { DrawRoundEndOverlay_4363E8() }

//export sub_436F50
func sub_436F50() C.int { return C.int(drawClientMapInfoOverlay_436F50()) }

//export nox_xxx_getRandomName_4358A0
func nox_xxx_getRandomName_4358A0() *C.char { return internCStr(Nox_xxx_getRandomName_4358A0()) }
