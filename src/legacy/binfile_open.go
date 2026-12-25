package legacy

import (
	"os"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
)

func openBinfile(path string, mode binfile.Mode) *binfile.Binfile {
	file, err := binfile.BinfileOpen(path, mode)
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		binfile.Log.Println(err)
		return nil
	}
	return file
}

func binfileOpen408CC0(path string, mode int) unsafe.Pointer {
	file := openBinfile(path, binfile.Mode(mode))
	if file == nil {
		return nil
	}
	return newNativeFileHandle(file.File)
}

func binfileClose408D90(handle unsafe.Pointer) int32 {
	file := nativeFileByHandle(handle)
	file.Close()
	return int32(1)
}

func binfileCryptSet408D40(handle unsafe.Pointer, key int) int32 {
	file := nativeFileByHandle(handle)
	bin := file.Bin
	err := bin.SetKey(key)
	if err != nil {
		binfile.Log.Println(err)
		return int32(0)
	}
	return int32(1)
}
