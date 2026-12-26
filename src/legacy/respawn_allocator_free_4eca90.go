package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type respawnAllocatorFreeRuntime4ECA90 struct {
	LoadAllocator func() unsafe.Pointer
	FreeClass     func(unsafe.Pointer)
}

func respawnAllocatorFreeNative4ECA90(runtime respawnAllocatorFreeRuntime4ECA90) {
	server.RespawnAllocatorFree4ECA90(server.RespawnAllocatorFreeHooks4ECA90[unsafe.Pointer]{
		LoadAllocator: runtime.LoadAllocator,
		FreeClass:     runtime.FreeClass,
	})
}

// FreeItemRespawnAllocator_4ECA90 releases the allocator during server shutdown.
func FreeItemRespawnAllocator_4ECA90() {
	activeItemRespawns().Free_4ECA90()
}

func (registry *ItemRespawnRegistry) Free_4ECA90() {
	respawnAllocatorFreeNative4ECA90(respawnAllocatorFreeRuntime4ECA90{
		LoadAllocator: func() unsafe.Pointer { return registry.allocator_7532A8 },
		FreeClass: func(allocator unsafe.Pointer) {
			alloc.AsClass(allocator).Free()
		},
	})
}

// Release frees the records and forgets the allocator when its world closes.
func (registry *ItemRespawnRegistry) Release() {
	registry.Free_4ECA90()
	*registry = ItemRespawnRegistry{registrationEnabled_5B9190: 1}
}
