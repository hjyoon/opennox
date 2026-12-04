package legacy

/*
#include "GAME3_2.h"
#include "GAME5_2.h"
*/
import "C"

//export sub_4D0550
func sub_4D0550(mapFilename *C.char) C.int {
	if applyMapRuleFiles_4D0550(GoString(mapFilename), applyMapRuleConsoleFile_4D0670) {
		return 1
	}
	return 0
}

//export sub_57A950
func sub_57A950(mapFilename *C.char) C.int {
	return C.int(bool2int(applySelectedMapRules_57A950(GoString(mapFilename))))
}
