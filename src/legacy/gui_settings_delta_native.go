package legacy

/*
#include "GAME3_2.h"
*/
import "C"

//export sub_4DF020
func sub_4DF020() C.int {
	return C.int(importantQueue.publishChangedServerGUISettings_4DF020(activeGameSettingsWorld()))
}
