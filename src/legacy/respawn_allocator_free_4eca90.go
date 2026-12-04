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
	respawnAllocatorFreeNative4ECA90(respawnAllocatorFreeRuntime4ECA90{
		LoadAllocator: respawnAllocatorLoad4ECA60,
		FreeClass: func(allocator unsafe.Pointer) {
			alloc.AsClass(allocator).Free()
		},
	})
}
