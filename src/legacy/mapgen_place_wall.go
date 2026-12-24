package legacy

/*
#include "GAME4_2.h"

*/
import "C"

//export sub_526E60
func sub_526E60(position *C.float) C.int {
	return placeMapgenWall_526E60(position, nil)
}
