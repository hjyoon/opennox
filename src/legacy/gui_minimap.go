package legacy

/*
#include "GAME2_1.h"
*/
import "C"

//export sub_473670
func sub_473670() int32 { return int32(MinimapVisible_473670()) }

//export nox_client_toggleMap_473610
func nox_client_toggleMap_473610() C.char { return C.char(ToggleMinimap_473610()) }
