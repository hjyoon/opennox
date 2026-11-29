package legacy

/*
#include "GAME1.h"
#include "GAME3_3.h"
*/
import "C"

//export sub_4E8E60
func sub_4E8E60() int32 {
	return GetServer().S().QuestExitCountdown4E8E60(questExitCountdownRuntime4E8E60())
}
