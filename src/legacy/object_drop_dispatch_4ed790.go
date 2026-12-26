package legacy

import (
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func objectDropHost(owner, item *server.Object) Server {
	world := owner.Server()
	if world == nil {
		world = item.Server()
	}
	if host := serverHostInWorld(world); host != nil {
		return host
	}
	return GetServer()
}

func objectDropDispatchRuntime4ED790(host Server) server.ObjectDropRuntime4ED790 {
	world := host.S()
	defaultDrop := defaultDropCall4ED290
	if !usesSharedMapState(world) {
		defaultDrop = func(owner, item *server.Object, point *types.Pointf) int32 {
			return defaultDropInServer4ED290(host, owner, item, point)
		}
	}
	return server.ObjectDropRuntime4ED790{
		GameFlag: func(flag uint32) int32 {
			return int32(bool2int(GameFlagsInWorld_40A5B0(world).Has(noxflags.GameFlag(flag))))
		},
		DefaultDrop: defaultDrop,
		RefreshUnit: RemoveUnitCollision_511810,
	}
}

func objectDropDispatchCall4ED790(
	owner, item *server.Object,
	point *types.Pointf,
) int32 {
	return objectDropDispatchInServer4ED790(objectDropHost(owner, item), owner, item, point)
}

func objectDropDispatchInServer4ED790(host Server, owner, item *server.Object, point *types.Pointf) int32 {
	return host.S().ObjectDrop4ED790(owner, item, point, objectDropDispatchRuntime4ED790(host))
}

// ObjectDropDispatchCall4ED790 exposes the native-width default drop dispatch
// to Go packet handlers without narrowing Object pointers in C.
func ObjectDropDispatchCall4ED790(
	owner, item *server.Object,
	point *types.Pointf,
) int32 {
	return objectDropDispatchCall4ED790(owner, item, point)
}

func DropAllItems_4EDA40(owner *server.Object) {
	_ = dropAllItemsCall4EDA40(owner)
}

func dropAllItemsCall4EDA40(owner *server.Object) int32 {
	world := owner.Server()
	if world == nil {
		world = GetServer().S()
	}
	return world.DropAllItems4EDA40(owner, server.DropAllItemsRuntime4EDA40{
		Dispatch: objectDropDispatchCall4ED790,
	})
}
