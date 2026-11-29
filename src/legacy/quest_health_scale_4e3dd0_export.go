package legacy

/*
#include "GAME3_3.h"
*/
import "C"

//export sub_4E3DD0
func sub_4E3DD0() C.short {
	return C.short(questHealthScaleCall4E3DD0())
}

func questHealthScaleCEntry4E3DD0() int16 { return int16(C.sub_4E3DD0()) }
