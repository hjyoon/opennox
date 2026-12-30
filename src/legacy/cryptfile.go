package legacy

/*
#include <stdio.h>
*/
import "C"
import (
	"io"
	"os"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

//export nox_crypt_IsReadOnly
func nox_crypt_IsReadOnly() int32 {
	return scriptReadOnly4F5540()
}

//export nox_xxx_cryptSetTypeMB_426A50
func nox_xxx_cryptSetTypeMB_426A50(xorMode int32) {
	cryptfile.Global().SetXOR(xorMode != 0)
}

//export nox_xxx_cryptOpen_426910
func nox_xxx_cryptOpen_426910(path *C.char, accessMode, key int32) int32 {
	if err := cryptfile.OpenGlobal_426910(GoString(path), cryptfile.Mode(accessMode), int(key)); err != nil {
		if !os.IsNotExist(err) {
			binfile.Log.Println(err)
		}
		return 0
	}
	return 1
}

//export nox_xxx_cryptFlush_4268E0
func nox_xxx_cryptFlush_4268E0() int32 {
	return int32(cryptfile.Global().Flush())
}

//export nox_xxx_cryptClose_4269F0
func nox_xxx_cryptClose_4269F0() {
	_ = cryptfile.CloseGlobal_4269F0()
}

//export nox_xxx_mapgenGetSomeFile_426A60
func nox_xxx_mapgenGetSomeFile_426A60() *C.FILE {
	return (*C.FILE)(scriptFile4F5540())
}

//export nox_xxx_cryptSeekCur_40E0A0
func nox_xxx_cryptSeekCur_40E0A0(relativeOffset int32) int32 {
	cryptfile.Global().Seek(int64(relativeOffset), io.SeekCurrent)
	return int32(0)
}

//export nox_xxx_fileReadWrite_426AC0_file3_fread_impl
func nox_xxx_fileReadWrite_426AC0_file3_fread_impl(item *C.uchar, itemSize C.size_t, sourceFile *C.char, sourceLine int32) C.size_t {
	sourceFilename := GoString(sourceFile)
	buf := unsafe.Slice((*byte)(unsafe.Pointer(item)), int(itemSize))
	// Empty writes still update CRC, so keep ReadWrite before the item-count
	// check. Like fread/fwrite, a zero-size request completes no items.
	n, err := cryptfile.Global().ReadWrite(buf)
	if err != nil || n == 0 || n != len(buf) {
		return 0
	}
	_ = sourceFilename
	return 1
}

//export nox_xxx_fileCryptReadCrcMB_426C20
func nox_xxx_fileCryptReadCrcMB_426C20(destination *C.uchar, size C.size_t) {
	item := unsafe.Slice((*byte)(unsafe.Pointer(destination)), int(size))
	_ = cryptfile.Global().ReadAlignedItem_426C20(item)
}

//export nox_xxx_crypt_426C90
func nox_xxx_crypt_426C90() {
	cryptfile.Global().SectionStart()
}

//export sub_4268F0
func sub_4268F0(checksumOffset int32) {
	cryptfile.Global().WriteChecksumAt(int64(checksumOffset))
}

//export nox_xxx_crypt_426D40
func nox_xxx_crypt_426D40() {
	cryptfile.Global().SectionEnd()
}

// GAME.EXE 0041A3E2 passes the player unit and PE32 player info to this
// PAD_DATA transfer. 0041C200 uses the current crypt stream for the padding.
//
//export sub_41C200
func sub_41C200(playerUnit unsafe.Pointer, playerInfoPE32 int32) int32 {
	return alignPlayerSaveSection_41C200(cryptfile.Global())
}
