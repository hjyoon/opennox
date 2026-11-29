package legacy

/*
#include <float.h>
#include "GAME4_2.h"

enum { nox_mapgen_random_float_evaluation = FLT_EVAL_METHOD };
*/
import "C"

const mapgenFloatEvalMethod = C.nox_mapgen_random_float_evaluation

//export sub_526BC0
func sub_526BC0(low, high C.float) C.double {
	return C.double(mapgenRandomFloat(float32(low), float32(high)))
}
