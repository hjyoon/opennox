package legacy

/*
#include "GAME1_2.h"
*/
import "C"

import "unsafe"

//export sub_43AA70
func sub_43AA70() *C.char { return (*C.char)(unsafe.Pointer(prepareWOLServerPosting_43AA70())) }
