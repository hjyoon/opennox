package legacy

/*
#include "GAME3.h"
*/
import "C"

//export sub_4B5CD0
func sub_4B5CD0() int32 {
	return initEffectGradient4B5CD0()
}

//export sub_4B64C0
func sub_4B64C0() int32 {
	return initEffectPalette4B64C0()
}

//export sub_4B63B0
func sub_4B63B0(a, b *C.int2) int32 {
	return drawHarpoonLine(game3LinePoint{int32(a.field_0), int32(a.field_4)},
		game3LinePoint{int32(b.field_0), int32(b.field_4)})
}
