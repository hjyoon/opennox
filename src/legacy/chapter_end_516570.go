package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_1.h"
*/
import "C"

//export nox_xxx_netSendChapterEnd_4D9560
func nox_xxx_netSendChapterEnd_4D9560(recipient C.int, stage C.char, endState C.int) C.int {
	return C.int(sendChapterEnd(int32(recipient), byte(stage), int32(endState)))
}

//export sub_516570
func sub_516570() C.int {
	return C.int(finishChapter_516570())
}
