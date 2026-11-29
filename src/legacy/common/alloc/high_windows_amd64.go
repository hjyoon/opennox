package alloc

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func mallocHighMapping(size uintptr) (unsafe.Pointer, func()) {
	addr, _ := windows.VirtualAlloc(0, size, windows.MEM_RESERVE|windows.MEM_COMMIT|windows.MEM_TOP_DOWN, windows.PAGE_READWRITE)
	if addr != 0 && addr <= uintptr(^uint32(0)) {
		_ = windows.VirtualFree(addr, 0, windows.MEM_RELEASE)
		addr = 0
	}
	return PointerFromNativeWord(addr), func() {
		if err := windows.VirtualFree(addr, 0, windows.MEM_RELEASE); err != nil {
			panic("cannot release high native mapping")
		}
	}
}
