package legacy

import "C"

//export sub_57C490_2
func sub_57C490_2(a1 *C.char) {
	SetRandomMapNameFromDebugValue_57C490(GoString(a1))
}
