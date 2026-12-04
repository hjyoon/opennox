package legacy

/*
#include <stdint.h>
#include "GAME1.h"
*/
import "C"

//export sub_409E40
func sub_409E40(argument C.int) C.int {
	return C.int(replaceServerRuleFlags_409E40(int32(argument)))
}

//export sub_409E70
func sub_409E70(argument C.int) C.int {
	return C.int(enableServerRuleFlags_409E70(int32(argument)))
}

//export sub_409EC0
func sub_409EC0(argument C.int) C.int {
	return C.int(disableServerRuleFlags_409EC0(int32(argument)))
}

//export sub_409EF0
func sub_409EF0(argument C.int) C.int {
	return C.int(toggleServerRuleFlags_409EF0(int32(argument)))
}

//export sub_409F40
func sub_409F40(argument C.int) C.int {
	return C.int(ServerSettingFlagEnabled_409F40(int32(argument)))
}
