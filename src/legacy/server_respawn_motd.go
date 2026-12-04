package legacy

import (
	"runtime"
	"strconv"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_modifSetItemAttrs_4E4990(obj *server.Object, attrs *server.ModifierInitData) {
	setObjectModifierAttrs4E4990(obj, attrs)
}

func Sub_4183C0() { sub4183C0Native() }

func SetWOLReconnectExpired_41E4B0(value int) {
	*memmap.PtrInt32(0x5D4594, wolReconnectExpiredOffset_655520) = int32(value)
}

func Nox_motd_4463E0(index int) { readServerMOTD(int32(index)) }

func Sub_446490(index int) { freeServerMOTD(int32(index)) }

var motdBuffer unsafe.Pointer

func motdLengthSlotOffset(index int32) uintptr {
	// The indexed address wraps at 32 bits in GAME.EXE.
	return uintptr(uint32(826040) + 4*uint32(index))
}

func readServerMOTD(index int32) int32 {
	motdBuffer = nil
	size := memmap.PtrUint32(0x5D4594, motdLengthSlotOffset(index))
	*size = 0
	raw, err := ifs.Open("motd.txt")
	if err != nil {
		return 0
	}
	file := binfile.NewFile(raw)
	defer file.Close()
	length, err := file.Size()
	if err != nil {
		return 0
	}
	if runtime.GOOS == "windows" || strconv.IntSize == 32 {
		length = int64(int32(length))
	}
	if length < 0 || uint64(length) >= uint64(^uint32(0)) {
		return 0
	}
	*size = uint32(length)
	p := alloc.CallocC(uintptr(*size)+1, 1)
	if p == nil {
		return 0
	}
	motdBuffer = p
	if *size != 0 {
		_, _ = file.Read(unsafe.Slice((*byte)(p), int(int32(*size))))
	}
	*(*byte)(unsafe.Add(p, uintptr(*size))) = 0
	*size++
	return 0
}

func freeServerMOTD(index int32) int32 {
	var result int32
	if p := motdBuffer; p != nil {
		alloc.FreeWithCRT(p)
		result = index
	}
	motdBuffer = nil
	// Offset 826036 aliases the owner in the PE32 layout.
	if offset := motdLengthSlotOffset(index); offset != 826036 {
		*memmap.PtrUint32(0x5D4594, offset) = 0
	}
	return result
}

func Get_dword_5d4594_826036() *byte {
	return (*byte)(motdBuffer)
}
