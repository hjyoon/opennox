package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func abilityIDBySaveName(name string) server.Ability {
	for index := range server.AbilityMax {
		namePtr := (*byte)(*memmap.PtrPtr(0x587000, 69736+4*uintptr(index)))
		if namePtr == nil {
			break
		}
		if alloc.GoString(namePtr) == name {
			return index
		}
	}
	return server.AbilityInvalid
}
