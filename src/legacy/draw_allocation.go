package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func allocateDrawMemory(count int, size uintptr, high bool) unsafe.Pointer {
	if high && count > 0 && size != 0 && uintptr(count) <= ^uintptr(0)/size {
		p, _ := alloc.CallocHigh(count, size)
		return p
	}
	return alloc.CallocC(uintptr(count), size)
}

func freeDrawMemory(ptr unsafe.Pointer) {
	alloc.FreeWithCRT(ptr)
}
