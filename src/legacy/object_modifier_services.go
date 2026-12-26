package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func setObjectModifierAttrs4E4990(obj *server.Object, attrs *server.ModifierInitData) uintptr {
	return setObjectModifierAttrsInWorld4E4990(nil, obj, attrs)
}

func setObjectModifierAttrsInWorld4E4990(world *server.Server, obj *server.Object, attrs *server.ModifierInitData) uintptr {
	forced := obj.Class().Has(object.ClassWand) && uint32(obj.SubClass())&0x047f0000 != 0
	if !forced {
		var hasModifiers bool
		for _, modifier := range attrs.Modifiers {
			if modifier != nil {
				hasModifiers = true
			}
		}
		if !hasModifiers {
			// 004E49BF leaves EAX just past the fourth PE32 pointer.
			return uintptr(unsafe.Pointer(&attrs.TrailingWord))
		}
	}
	teamBase := modifierTeamBaseTypeInWorld_7526B4(world)
	if !obj.SetModifierAttrs(attrs, teamBase) {
		return uintptr(teamBase)
	}
	return uintptr(objectSyncFieldsEnd4E4500(obj))
}

func modifierTeamBaseTypeInWorld_7526B4(world *server.Server) uint32 {
	if !usesSharedMapState(world) {
		return world.Types.ModifierTeamBaseType_7526B4()
	}
	cache := memmap.PtrUint32(0x5D4594, 0x7526B4-0x5D4594)
	if *cache == 0 {
		*cache = uint32(GetServer().S().Types.IndByID("TeamBase"))
	}
	return *cache
}
