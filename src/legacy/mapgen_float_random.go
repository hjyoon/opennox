package legacy

/*
#include "GAME4_2.h"
*/
import "C"

//export sub_526BC0
func sub_526BC0(low, high C.float) C.double {
	return C.double(mapgenRandomFloat_526BC0(float32(low), float32(high)))
}
