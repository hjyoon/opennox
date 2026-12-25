package legacy

import "github.com/opennox/opennox/v1/server"

var pendingMapOwnership_81B17C = new(server.PendingMapOwnershipQueue)

func mapOwnershipQueueForWorld(world *server.Server) *server.PendingMapOwnershipQueue {
	if world == nil && GetServer != nil {
		if current := GetServer(); current != nil {
			world = current.S()
		}
	}
	if world != nil {
		return &world.Map.PendingOwnership
	}
	return pendingMapOwnership_81B17C
}

func restoreMapObjectOwnership_516FC0(world *server.Server) {
	world.Map.PendingOwnership.Resolve_516FC0(world.ObjectByScriptID4ECF10, world.ObjSetOwner)
}
