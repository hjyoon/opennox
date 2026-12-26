package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// ItemRespawnRegistry owns a world's records and the corresponding PE32 state.
type ItemRespawnRegistry struct {
	head_7532AC                *respawnRecord4EC5E0
	allocator_7532A8           unsafe.Pointer
	registrationEnabled_5B9190 uint32
	crownType_7532B0           uint32
}

func NewItemRespawnRegistry() *ItemRespawnRegistry {
	return &ItemRespawnRegistry{registrationEnabled_5B9190: 1}
}

var unboundItemRespawns = NewItemRespawnRegistry()

func itemRespawnsForServer(s Server) *ItemRespawnRegistry {
	if owner, ok := s.(interface{ ItemRespawns() *ItemRespawnRegistry }); ok {
		return owner.ItemRespawns()
	}
	return unboundItemRespawns
}

func activeItemRespawns() *ItemRespawnRegistry {
	if GetServer == nil {
		return unboundItemRespawns
	}
	return itemRespawnsForServer(GetServer())
}

func loadItemRespawnHead_7532AC() *respawnRecord4EC5E0 {
	return activeItemRespawns().head_7532AC
}

func storeItemRespawnHead_7532AC(headRecord *respawnRecord4EC5E0) {
	activeItemRespawns().head_7532AC = headRecord
}

func Nox_xxx_unitSetDecayTime_511660(obj *server.Object, delayFrames int) {
	GetServer().S().DecaySetTime511660(obj, uint32(delayFrames))
}
