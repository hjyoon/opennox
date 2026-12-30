package legacy

/*
#include "GAME1_1.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var (
	_ [server.SaveGameInfoPE32Size - int(C.sizeof_nox_savegame_xxx)]struct{}
	_ [int(C.sizeof_nox_savegame_xxx) - server.SaveGameInfoPE32Size]struct{}
)

func readNativeSaveGameInfo(data unsafe.Pointer) (info server.SaveGameInfo) {
	fields := (*[server.SaveGameInfoPE32Size]byte)(unsafe.Pointer(&info))
	*fields = *(*[server.SaveGameInfoPE32Size]byte)(data)
	return info
}

//export sub_41A000
func sub_41A000(path *C.char, output *C.nox_savegame_xxx) C.int {
	info := readNativeSaveGameInfo(unsafe.Pointer(output))
	err := readPlayerSavePreview_41A000(GoString(path), &info)
	packed := (*[server.SaveGameInfoPE32Size]byte)(unsafe.Pointer(output))
	*packed = *(*[server.SaveGameInfoPE32Size]byte)(unsafe.Pointer(&info))
	return C.int(bool2int(err == nil))
}

//export nox_xxx_plrLoad_41A480
func nox_xxx_plrLoad_41A480(path *C.char) C.int {
	return C.int(bool2int(loadClientSaveHeader(GoString(path)) == nil))
}

//export sub_41CEE0
func sub_41CEE0(data unsafe.Pointer, all C.int) C.int {
	info := readNativeSaveGameInfo(data)
	return C.int(bool2int(WriteClientPlayerSave_41CEE0(&info, all != 0) == nil))
}
