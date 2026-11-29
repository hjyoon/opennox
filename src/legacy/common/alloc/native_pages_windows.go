package alloc

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func mapNativePages(size uintptr) (unsafe.Pointer, func()) {
	addr, err := windows.VirtualAlloc(0, size, windows.MEM_RESERVE|windows.MEM_COMMIT, windows.PAGE_READWRITE)
	if err != nil {
		return nil, nil
	}
	return PointerFromNativeWord(addr), func() {
		if err := windows.VirtualFree(addr, 0, windows.MEM_RELEASE); err != nil {
			panic(err)
		}
	}
}
