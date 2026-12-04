package legacy

/*
#include "GAME1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME3_2.h"

void sub_409FB0_settings(short a1, unsigned short a2);
*/
import "C"

//export sub_4D0D70
func sub_4D0D70() C.int { return C.int(MapCycleEnabled_4D0D70()) }
