package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

var (
	CountOwnedObjectsOfType_4E7C80       func(owner *server.Object, typeIndex int32) int32
	Nox_xxx_inventoryCountObjects_4E7D30 func(owner *server.Object, typeInd int32) int32
	Nox_xxx_unitMove_4E7010              func(unit *server.Object, destination types.Pointf)
)

func unitMovePoint4E7010(obj *server.Object, pos *types.Pointf) {
	// GAME.EXE returns before dereferencing pos for null and immobile objects.
	if obj == nil || obj.ObjClass.Has(object.ClassImmobile) {
		return
	}
	Nox_xxx_unitMove_4E7010(obj, *pos)
}
