package legacy

/*
#include "client__gui__window.h"
#include "GAME2_1.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
*/
import "C"

var shellOptionsIDs = shellOptionsIdentities{
	proc:        C.sub_4AABE0,
	startOut:    C.sub_4AA9C0,
	doneOut:     C.sub_4AAA10,
	keyboardOut: C.sub_4AB0C0,
}

func OptionsShowCEntry4AA6B0() int32 { return int32(C.nox_game_showOptions_4AA6B0()) }
