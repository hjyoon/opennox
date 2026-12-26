package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type respawnAllocatorRuntime4ECA60 struct {
	NewClass       func(name string, recordSize uintptr, capacity int) unsafe.Pointer
	StoreAllocator func(unsafe.Pointer)
}

func respawnAllocatorLoad4ECA60() unsafe.Pointer {
	return activeItemRespawns().allocator_7532A8
}

func respawnAllocatorStore4ECA60(value unsafe.Pointer) {
	activeItemRespawns().allocator_7532A8 = value
}

func respawnAllocatorNative4ECA60(runtime respawnAllocatorRuntime4ECA60) int {
	ok := server.RespawnAllocator4ECA60(
		unsafe.Sizeof(respawnRecord4EC5E0{}),
		server.RespawnAllocatorHooks4ECA60[unsafe.Pointer]{
			NewClass: runtime.NewClass,
			NonZero: func(allocator unsafe.Pointer) bool {
				return allocator != nil
			},
			StoreAllocator: runtime.StoreAllocator,
		},
	)
	return bool2int(ok)
}

// Nox_xxx_allocItemRespawnArray_4ECA60 creates the native-width respawn
// allocation class and stores its opaque handle in the legacy pointer global.
func Nox_xxx_allocItemRespawnArray_4ECA60() int {
	return activeItemRespawns().Init_4ECA60()
}

func (registry *ItemRespawnRegistry) Init_4ECA60() int {
	return respawnAllocatorNative4ECA60(respawnAllocatorRuntime4ECA60{
		NewClass: func(name string, recordSize uintptr, capacity int) unsafe.Pointer {
			return alloc.NewClass(name, recordSize, capacity).UPtr()
		},
		StoreAllocator: func(allocator unsafe.Pointer) {
			registry.allocator_7532A8 = allocator
		},
	})
}
