package legacy

/*
#include "GAME2_1.h"
*/
import "C"

//export sub_473960
func sub_473960() C.int {
	clearClientStatusAnimations()
	return 0
}
