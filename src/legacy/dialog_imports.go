package legacy

/*
#include <stdint.h>

*/
import "C"
import "github.com/opennox/opennox/v1/legacy/common/alloc"

//export sub_44D930
func sub_44D930() int32 {
	return int32(bool2int(Dialogs.DialogAudioActive_44D930()))
}

//export nox_xxx_playDialogFile_44D900
func nox_xxx_playDialogFile_44D900(filePath *byte, volume int32) int32 {
	return int32(Dialogs.QueueDialogFile_44D900(alloc.GoString(filePath), int(volume)))
}
