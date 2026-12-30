package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import "unsafe"

//export sub_4D6880
func sub_4D6880(recipient C.int, ready C.int) C.int {
	return C.int(sendQuestStagePacket(int32(recipient), 13, ready != 0))
}

//export sub_4D6940
func sub_4D6940() *C.char {
	return (*C.char)(unsafe.Pointer(mapMetadataQuestGraphicsName_4D6940(CurrentMapMetadata_974880())))
}

//export sub_4D6950
func sub_4D6950() *C.char {
	return (*C.char)(unsafe.Pointer(mapMetadataQuestIntroName_4D6950(CurrentMapMetadata_974880())))
}

//export nox_game_sendQuestStage_4D6960
func nox_game_sendQuestStage_4D6960(recipient C.int) C.int {
	return C.int(sendQuestStagePacket(int32(recipient), 14, false))
}
