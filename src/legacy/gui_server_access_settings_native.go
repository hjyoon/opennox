package legacy

/*
#include "game2_server_bridge.h"
*/
import "C"

//export sub_454640
func sub_454640() C.int { return C.int(sizeServerAccessClassList_454640()) }

//export sub_454740
func sub_454740() *C.int { initializeServerAccessSettings_454740(); return nil }
