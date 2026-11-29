package legacy

import (
	"fmt"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// The observer sees the native pointer before release.
var game4SupportFreeObserver func(unsafe.Pointer)

// Optional allocation-service seams let native-pointer fixtures explicitly
// request foreign high addresses. Nil retains the ordinary product allocator.
var game4SupportAllocationService func(uintptr, uintptr) unsafe.Pointer
var game4SupportReleaseService func(unsafe.Pointer)
var game4SupportClassService func(string, uintptr, int) unsafe.Pointer

func game4SupportAllocate(count, size uintptr) unsafe.Pointer {
	if game4SupportAllocationService != nil {
		return game4SupportAllocationService(count, size)
	}
	return alloc.CallocC(count, size)
}

func game4SupportReleaseMemory(p unsafe.Pointer) {
	if game4SupportReleaseService != nil {
		game4SupportReleaseService(p)
	} else {
		alloc.FreeWithCRT(p)
	}
}

func game4SupportFree(p unsafe.Pointer) {
	if game4SupportFreeObserver != nil {
		game4SupportFreeObserver(p)
	}
	game4SupportReleaseMemory(p)
}

func game4SupportHighFixtureMemory() func() {
	oldAllocate, oldRelease, oldClass := game4SupportAllocationService, game4SupportReleaseService, game4SupportClassService
	owners := make(map[unsafe.Pointer]func())
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		p, release := alloc.CallocHigh(int(count), size)
		owners[p] = release
		return p
	}
	game4SupportReleaseService = func(p unsafe.Pointer) {
		if release, ok := owners[p]; ok {
			delete(owners, p)
			release()
		} else if oldRelease != nil {
			oldRelease(p)
		} else {
			alloc.FreeWithCRT(p)
		}
	}
	game4SupportClassService = func(name string, size uintptr, count int) unsafe.Pointer {
		return alloc.NewClassHigh(name, size, count).UPtr()
	}
	return func() {
		game4SupportAllocationService, game4SupportReleaseService, game4SupportClassService = oldAllocate, oldRelease, oldClass
		if len(owners) != 0 {
			panic(fmt.Sprintf("GAME4 high fixture retained %d foreign allocations", len(owners)))
		}
	}
}

func worldTileCalloc411160(count, size uintptr) unsafe.Pointer {
	return game4SupportAllocate(count, size)
}
func worldTileFree411160(p unsafe.Pointer) { game4SupportReleaseMemory(p) }
