package legacy

/*
#include "defs.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
*/
import "C"

func Sub_495060(netCode, x, y int) int {
	return int(sub_495060(C.int(netCode), C.short(x), C.short(y)))
}

func Sub_4950C0(netCode int) int {
	return int(sub_4950C0(C.int(netCode)))
}
