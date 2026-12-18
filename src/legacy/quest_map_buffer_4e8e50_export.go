package legacy

/*
#include "quest_map_buffer_4e8e50.h"
*/
import "C"

import "unsafe"

//export sub_4E8E50
func sub_4E8E50() *C.char {
	return (*C.char)(unsafe.Pointer(questTransitionMapBuffer_4E8E50()))
}
