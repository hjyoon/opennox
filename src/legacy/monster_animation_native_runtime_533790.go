package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// The factory only creates lazy callbacks. A cached Mimic idle path must
// return without resolving the server or either remaining type predicate.
var monsterAnimationRuntimeNative533790 = func() server.MonsterAnimationNativeRuntime533790 {
	return server.MonsterAnimationNativeRuntime533790{
		Mimic:  monsterTypeIsMimic,
		Plant:  func(unit *server.Object) uint32 { return server.UnitIsPlant534A10(unit, zombieEntryTypes534A10()) },
		Zombie: func(unit *server.Object) uint32 { return server.UnitIsZombie534A40(unit, zombieEntryTypes534A10()) },
	}
}

func monsterTypeIsMimic(unit *server.Object) uint32 {
	cache := memmap.PtrUint32(0x5D4594, 2488524)
	if *cache == 0 {
		*cache = uint32(GetServer().S().Types.IndByID("Mimic"))
	}
	return uint32(bool2int(uint32(unit.TypeInd) == *cache))
}
