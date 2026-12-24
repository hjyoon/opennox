package legacy

import "github.com/opennox/opennox/v1/server"

// queuedDoorUpdates_834A34 represents the original head for unbound ABI calls.
var queuedDoorUpdates_834A34 server.DoorSwingQueue548B60

func queueDoorUpdate_548830(data *server.DoorUpdateData) {
	before := len(queuedDoorUpdates_834A34)
	queuedDoorUpdates_834A34.Enqueue_548830(data)
	if len(queuedDoorUpdates_834A34) != before {
		legacyWords.doorUpdatePending_834A34 = 1
	}
}

func UpdateQueuedDoors_548B60() {
	queuedDoorUpdates_834A34.Apply_548B60()
	legacyWords.doorUpdatePending_834A34 = 0
}

func doorSwingRuntime(world *server.Server) (*server.Server, func(*server.DoorUpdateData)) {
	if world != nil {
		return world, world.DoorSwings.Enqueue_548830
	}
	return GetServer().S(), queueDoorUpdate_548830
}
