package legacy

/*
#include "GAME1_1.h"
int sub_427C80(int4*, int4*);
*/
import "C"

import "unsafe"

//export sub_427C80
func sub_427C80(first, second *C.int4) C.int {
	a, b := (*[4]int32)(unsafe.Pointer(first)), (*[4]int32)(unsafe.Pointer(second))
	return C.int(bool2int(mapSegmentsIntersect(a, b)))
}

//export sub_427DF0
func sub_427DF0(point *C.int2, segment *C.int, radius C.float) C.int {
	xy := (*[2]int32)(unsafe.Pointer(point))
	line := (*[4]int32)(unsafe.Pointer(segment))
	return C.int(bool2int(projectMapPointOntoSegment_427DF0(xy, line, float32(radius))))
}
