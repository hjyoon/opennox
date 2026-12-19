package legacy

import (
	"math"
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
	MOTDByteCountsOffset_69E04C = 0x69E04C - 0x5D4594
	// GAME.EXE 004464E1 returns the buffer owned by this original pointer slot.
	motdBufferOffset_69E048 = 0x69E048 - 0x5D4594
)

var motdBuffer_69E048 unsafe.Pointer

func motdLengthSlotOffset(slot int32) uintptr {
	// The indexed address wraps at 32 bits in GAME.EXE.
	return uintptr(uint32(MOTDByteCountsOffset_69E04C) + 4*uint32(slot))
}

func readServerMOTD(slot int32) int32 {
	freeServerMOTD(slot)
	raw, err := ifs.Open("motd.txt")
	if err != nil {
		return 0
	}
	file := binfile.NewFile(raw)
	defer file.Close()
	length, err := file.Size()
	// The file and its trailing NUL must fit in the original transfer's
	// positive signed byte count.
	if err != nil || length < 0 || length >= math.MaxInt32 {
		return 0
	}
	p := alloc.CallocC(uintptr(length)+1, 1)
	if p == nil {
		return 0
	}
	if length != 0 {
		_, _ = file.Read(unsafe.Slice((*byte)(p), length))
	}
	*(*byte)(unsafe.Add(p, uintptr(length))) = 0
	motdBuffer_69E048 = p
	*memmap.PtrUint32(0x5D4594, motdLengthSlotOffset(slot)) = uint32(length) + 1
	return 0
}

func freeServerMOTD(slot int32) int32 {
	var result int32
	if p := motdBuffer_69E048; p != nil {
		alloc.FreeWithCRT(p)
		result = slot
	}
	motdBuffer_69E048 = nil
	// The preceding word aliases the owner in the PE32 layout.
	if offset := motdLengthSlotOffset(slot); offset != motdBufferOffset_69E048 {
		*memmap.PtrUint32(0x5D4594, offset) = 0
	}
	return result
}

// ServerMOTDPayload_4464D0 pairs the original buffer with the requested length.
// 004DD150 checks the buffer before handing it off to the transfer service.
// The returned view is valid until the MOTD is reloaded or released.
func ServerMOTDPayload_4464D0(slot int32) []byte {
	if motdBuffer_69E048 == nil {
		return nil
	}
	size := memmap.Uint32(0x5D4594, motdLengthSlotOffset(slot))
	return unsafe.Slice((*byte)(motdBuffer_69E048), size)
}
