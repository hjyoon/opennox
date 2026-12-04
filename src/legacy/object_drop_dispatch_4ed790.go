package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func objectDropDispatchRuntime4ED790() server.ObjectDropRuntime4ED790 {
	return server.ObjectDropRuntime4ED790{
		DefaultDrop: defaultDropCall4ED290,
		RefreshUnit: RemoveUnitCollision_511810,
	}
}

func objectDropDispatchCall4ED790(
	owner, item *server.Object,
	point *types.Pointf,
) int32 {
	return GetServer().S().ObjectDrop4ED790(
		owner,
		item,
		point,
		objectDropDispatchRuntime4ED790(),
	)
}

// ObjectDropDispatchCall4ED790 exposes the native-width default drop dispatch
// to Go packet handlers without narrowing Object pointers in C.
func ObjectDropDispatchCall4ED790(
	owner, item *server.Object,
	point *types.Pointf,
) int32 {
	return objectDropDispatchCall4ED790(owner, item, point)
}

func Nox_xxx_dropAllItems_4EDA40(a1 *server.Object) {
	_ = dropAllItemsCall4EDA40(a1)
}

func dropAllItemsCall4EDA40(owner *server.Object) int32 {
	return GetServer().S().DropAllItems4EDA40(owner, server.DropAllItemsRuntime4EDA40{
		Dispatch: objectDropDispatchCall4ED790,
	})
}
