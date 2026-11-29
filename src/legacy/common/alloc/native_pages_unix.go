//go:build darwin || linux

package alloc

import (
	"unsafe"

	"golang.org/x/sys/unix"
)

func mapNativePages(size uintptr) (unsafe.Pointer, func()) {
	ptr, err := unix.MmapPtr(-1, 0, nil, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_PRIVATE|unix.MAP_ANON)
	if err != nil {
		return nil, nil
	}
	return ptr, func() {
		if err := unix.MunmapPtr(ptr, size); err != nil {
			panic(err)
		}
	}
}
