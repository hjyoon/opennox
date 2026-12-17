package legacy

/*
#include <stdint.h>

*/
import "C"

//export sub_44D930
func sub_44D930() int32 {
	return int32(bool2int(Dialogs.DialogAudioActive_44D930()))
}

//export nox_xxx_playDialogFile_44D900
func nox_xxx_playDialogFile_44D900(filePath *byte, volume int32) int32 {
	return int32(Dialogs.QueueDialogFileRef_44D900(filePath, int(volume)))
}
