package legacy

import "github.com/opennox/opennox/v1/server"

// GAME.EXE 00548844 puts each new door at the head of the queue.
// Appending pointers and draining in reverse preserves that order.
var queuedDoorUpdates_834A34 []*server.DoorUpdateData

func queueDoorUpdate_548830(data *server.DoorUpdateData) {
	if data == nil || data.Queued != 0 {
		return
	}
	queuedDoorUpdates_834A34 = append(queuedDoorUpdates_834A34, data)
	data.Queued = 1
	legacyWords.doorUpdatePending_834A34 = 1
}

func UpdateQueuedDoors_548B60() {
	for i := len(queuedDoorUpdates_834A34) - 1; i >= 0; i-- {
		queuedDoorUpdates_834A34[i].ApplyQueuedSwing_548B60()
	}
	clear(queuedDoorUpdates_834A34)
	queuedDoorUpdates_834A34 = queuedDoorUpdates_834A34[:0]
	legacyWords.doorUpdatePending_834A34 = 0
}
