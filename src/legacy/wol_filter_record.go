package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

type wolServerFilter struct {
	checkLatency   uint32
	excludeClosed  uint32
	excludePrivate uint32
	questLevel     uint32
	maxLatency     uint32
	matchRules     uint32
	reserved       [4]uint32
	matchVersion   uint32
}

func wolServerFilterMode(index int32) *uint32 {
	return memmap.PtrUint32(0x5D4594, uintptr(1193372+4*index))
}

func wolServerFilterRecord(index int32) *wolServerFilter {
	return memmap.PtrT[wolServerFilter](0x5D4594, uintptr(1193388+44*index))
}

func Sub_489FF0(index, mode int, setup unsafe.Pointer) {
	writeWOLServerFilter(int32(index), uint32(mode), setup)
}

func writeWOLServerFilter(index int32, mode uint32, setup unsafe.Pointer) int32 {
	*wolServerFilterMode(index) = mode
	*wolServerFilterRecord(index) = *(*wolServerFilter)(setup)
	return 11 * index
}
