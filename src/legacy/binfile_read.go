package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
)

func binfileLastErr409370(handle unsafe.Pointer) int32 {
	file := nativeFileByHandle(handle)
	if file.Err != nil {
		return int32(-1)
	}
	return int32(0)
}

func binfileRead408E40(out unsafe.Pointer, sz, cnt int, handle unsafe.Pointer) int32 {
	if sz*cnt == 0 {
		return int32(0)
	}
	file := nativeFileByHandle(handle)
	buf := unsafe.Slice((*byte)(out), sz*cnt)
	return int32(readBinfileBytes(file, buf) / sz)
}

func readBinfileBytes(file *binfile.File, buf []byte) int {
	n, err := file.Bin.Read(buf)
	if err != nil {
		file.Err = err
	}
	return n
}

func skipBinfileLine_409520(handle unsafe.Pointer) int32 {
	file := nativeFileByHandle(handle)
	if err := file.Bin.SkipLine(); err != nil {
		binfile.Log.Println(err)
		return int32(-1)
	}
	return int32(0)
}
