package legacy

/*
#include "GAME3.h"
*/
import "C"

import "unsafe"

var game3ConfigIDs = [...]unsafe.Pointer{
	C.sub_4A7A80,
	C.sub_4A7AC0,
	C.sub_4A7B00,
	C.sub_4A7B40,
	C.sub_4A7BA0,
	C.sub_4A7BC0,
	C.sub_4A7C00,
	C.sub_4A7C40,
	C.sub_4A7C60,
	C.sub_4A7CE0,
	C.sub_4A7D00,
	C.sub_4A7D50,
}
