package legacy

import (
	"runtime"
	"unsafe"
)

// loadUnalignedNativePointer reads a pointer from a packed foreign slot.
func loadUnalignedNativePointer(address unsafe.Pointer) unsafe.Pointer {
	var value unsafe.Pointer
	width := unsafe.Sizeof(value)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&value)), width), unsafe.Slice((*byte)(address), width))
	return value
}

// storeForeignPointer copies exactly one pointer representation to memory
// owned by the native allocator. The previous bytes can be arbitrary.
func storeForeignPointer(address, value unsafe.Pointer) {
	width := unsafe.Sizeof(value)
	copy(unsafe.Slice((*byte)(address), width), unsafe.Slice((*byte)(unsafe.Pointer(&value)), width))
	runtime.KeepAlive(value)
}
