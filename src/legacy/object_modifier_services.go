package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func setObjectModifierAttrs4E4990(obj *server.Object, attrs *server.ModifierInitData) uintptr {
	forced := obj.Class().Has(object.ClassWand) && uint32(obj.SubClass())&0x047f0000 != 0
	if !forced {
		var hasModifiers bool
		for _, modifier := range attrs.Modifiers {
			if modifier != nil {
				hasModifiers = true
			}
		}
		if !hasModifiers {
			return uintptr(unsafe.Pointer(&attrs.Field16))
		}
	}
	cache := memmap.PtrUint32(0x5D4594, 1564960)
	if *cache == 0 {
		*cache = uint32(GetServer().S().Types.IndByID("TeamBase"))
	}
	teamBase := *cache
	if !obj.SetModifierAttrs(attrs, teamBase) {
		return uintptr(teamBase)
	}
	return uintptr(objectSyncFieldsEnd4E4500(obj))
}
