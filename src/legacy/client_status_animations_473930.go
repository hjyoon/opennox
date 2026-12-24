package legacy

/*
#include "GAME2_1.h"
*/
import "C"

//export sub_473930
func sub_473930() *C.char { return (*C.char)(loadClientStatusAnimations_473930().C()) }
