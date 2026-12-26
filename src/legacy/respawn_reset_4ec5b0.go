package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// ResetItemRespawnRegistry_4EC5B0 clears the list, recycles all records and
// enables registration for the next map.
func ResetItemRespawnRegistry_4EC5B0() {
	activeItemRespawns().Reset_4EC5B0()
}

func (registry *ItemRespawnRegistry) Reset_4EC5B0() {
	server.RespawnReset4EC5B0(server.RespawnResetHooks4EC5B0[unsafe.Pointer]{
		LoadAllocator: func() unsafe.Pointer { return registry.allocator_7532A8 },
		ClearHead: func() {
			registry.head_7532AC = nil
		},
		FreeAll: func(allocator unsafe.Pointer) {
			alloc.AsClass(allocator).FreeAllObjects()
		},
		Enable: func() {
			registry.registrationEnabled_5B9190 = 1
		},
	})
}
