package legacy

import "github.com/opennox/opennox/v1/server"

type game5DoorQueueNode struct {
	data *server.DoorUpdateData
	next *game5DoorQueueNode
}

var game5DoorQueueHead *game5DoorQueueNode

func game5EnqueueDoor(data *server.DoorUpdateData) {
	if data == nil || data.Queued != 0 {
		return
	}
	game5DoorQueueHead = &game5DoorQueueNode{data: data, next: game5DoorQueueHead}
	data.Queued = 1
	legacyWords.doorUpdatePending_834A34 = 1
}

func UpdateQueuedDoors_548B60() {
	node := game5DoorQueueHead
	game5DoorQueueHead = nil
	for ; node != nil; node = node.next {
		data := node.data
		speed := float32(float32(data.AngularVelocity+data.AngularVelocity) + 0.5)
		step := server.X87TruncateSignedDWORD419A70(speed)
		if step < 0 {
			step = -step
		}
		if step > 4 {
			step = 4
		}
		negativeLimit := data.TargetDirection - 12
		if negativeLimit < 0 {
			negativeLimit += 32
		}
		if data.AngularVelocity > float32(0.0099999998) && data.CurrentDirection != (data.TargetDirection+12)%32 {
			direction := int32(data.FractionalDir) + step
			if direction >= 256 {
				direction -= 256
			}
			data.FractionalDir = int16(direction)
		} else if data.AngularVelocity < -float32(0.0099999998) && data.CurrentDirection != negativeLimit {
			direction := int32(data.FractionalDir) - step
			if direction < 0 {
				direction += 256
			}
			data.FractionalDir = int16(direction)
		}
		direction := 32 * int32(data.FractionalDir) / 256
		data.CurrentDirection = (direction%32 + 32) % 32
		data.Queued, data.AngularVelocity = 0, 0
	}
	legacyWords.doorUpdatePending_834A34 = 0
}
