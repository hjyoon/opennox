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

func AssignPlayersToNearestChatTeam_4183C0() { assignPlayersToNearestChatTeam_4183C0() }

func SetWOLReconnectExpired_41E4B0(value int) {
	*memmap.PtrInt32(0x5D4594, wolReconnectExpiredOffset_655520) = int32(value)
}

func LoadMOTD_4463E0(slot int) { readServerMOTD(int32(slot)) }

func FreeMOTD_446490(slot int) { freeServerMOTD(int32(slot)) }

const (
	// GAME.EXE 004464D8 reads the byte count from this table.
	MOTDByteCountsOffset_69E04C = 826040
	// GAME.EXE 004464E1 returns the buffer owned by this original pointer slot.
	motdBufferOffset_69E048 = 826036
)

var motdBuffer_69E048 unsafe.Pointer

func motdLengthSlotOffset(slot int32) uintptr {
	// The indexed address wraps at 32 bits in GAME.EXE.
	return uintptr(uint32(MOTDByteCountsOffset_69E04C) + 4*uint32(slot))
}

func readServerMOTD(slot int32) int32 {
	motdBuffer_69E048 = nil
	byteCount := memmap.PtrUint32(0x5D4594, motdLengthSlotOffset(slot))
	*byteCount = 0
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
	*byteCount = uint32(length)
	p := alloc.CallocC(uintptr(*byteCount)+1, 1)
	if p == nil {
		return 0
	}
	motdBuffer_69E048 = p
	if *byteCount != 0 {
		_, _ = file.Read(unsafe.Slice((*byte)(p), int(int32(*byteCount))))
	}
	*(*byte)(unsafe.Add(p, uintptr(*byteCount))) = 0
	*byteCount++
	return 0
}

func freeServerMOTD(slot int32) int32 {
	var result int32
	if p := motdBuffer_69E048; p != nil {
		alloc.FreeWithCRT(p)
		result = slot
	}
	motdBuffer_69E048 = nil
	// Offset 826036 aliases the owner in the PE32 layout.
	if offset := motdLengthSlotOffset(slot); offset != motdBufferOffset_69E048 {
		*memmap.PtrUint32(0x5D4594, offset) = 0
	}
	return result
}

func MOTDBufferPointer_69E048() *byte {
	return (*byte)(motdBuffer_69E048)
}
