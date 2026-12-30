package legacy

/*
#include "GAME1_1.h"
#include "GAME2_3.h"

*/
import "C"

import "unsafe"

//export sub_49FDB0
func sub_49FDB0(region C.int) { loadLobbyMapGeometry_49FDB0(int32(region)) }

//export sub_49FF20
func sub_49FF20() *C.uint32_t { return (*C.uint32_t)(unsafe.Pointer(clearWOLMapGeometry())) }
