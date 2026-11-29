package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Fixtures can supply paired allocation and release services around a call.
var game2ServerAllocationService func(uintptr, uintptr) unsafe.Pointer
var game2ServerReleaseService func(unsafe.Pointer)

func g2ServerAllocate(count, size uintptr) unsafe.Pointer {
	if game2ServerAllocationService != nil {
		return game2ServerAllocationService(count, size)
	}
	return alloc.CallocC(count, size)
}

func g2ServerRelease(p unsafe.Pointer) {
	if game2ServerReleaseService != nil {
		game2ServerReleaseService(p)
	} else {
		alloc.FreeWithCRT(p)
	}
}
