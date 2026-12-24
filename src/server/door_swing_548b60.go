package server

import "github.com/opennox/opennox/v1/internal/legacycrt"

const (
	doorSubstepsPerTurn = 256
	doorDirections      = 32
	doorSwingLimit      = 12
	doorRestVelocity    = float32(0.01) // GAME.EXE 00583A9C and the negation at 00583D8C.
)

// DoorSwingQueue548B60 holds the doors scheduled during one world's movement pass.
type DoorSwingQueue548B60 []*DoorUpdateData

func (q *DoorSwingQueue548B60) Enqueue_548830(door *DoorUpdateData) {
	if door == nil || door.Queued != 0 {
		return
	}
	*q = append(*q, door)
	door.Queued = 1
}

func (q *DoorSwingQueue548B60) Apply_548B60() {
	// GAME.EXE prepends at 00548844. Reverse traversal gives that same order.
	for i := len(*q) - 1; i >= 0; i-- {
		(*q)[i].ApplyQueuedSwing_548B60()
	}
	clear(*q)
	*q = (*q)[:0]
}

// ShiftFractionalDirection_548860 applies the direct door adjustment before
// queuing it. A turn occupies the low eight bits of the original signed WORD.
func (door *DoorUpdateData) ShiftFractionalDirection_548860(delta int16) {
	door.FractionalDir = (door.FractionalDir + delta) & (doorSubstepsPerTurn - 1)
}

// ApplyQueuedSwing_548B60 resolves one door in the original swing queue.
func (door *DoorUpdateData) ApplyQueuedSwing_548B60() {
	velocity := door.AngularVelocity
	// 00548B81 doubles the speed before adding 0.5. Only the final sum
	// spills to binary32, toward zero, before the signed DWORD conversion.
	biased := legacycrt.Add53TowardZero(2*float64(velocity), 0.5)
	step := legacycrt.TruncateSignedDWORD(legacycrt.Float32TowardZero(biased))
	if step < 0 {
		step = -step
	}
	// The invalid FISTP result stays negative after NEG and its low WORD is zero.
	swing := int16(min(step, 4))

	switch {
	case !(velocity >= -doorRestVelocity):
		// 00548BB2 tests C0 alone, which also selects this branch on NaN.
		stop := door.TargetDirection - doorSwingLimit
		if stop < 0 {
			stop += doorDirections
		}
		if door.CurrentDirection != stop {
			door.FractionalDir -= swing
			if door.FractionalDir < 0 {
				door.FractionalDir += doorSubstepsPerTurn
			}
		}
	case velocity > doorRestVelocity:
		stop := (door.TargetDirection + doorSwingLimit) % doorDirections
		if door.CurrentDirection != stop {
			door.FractionalDir += swing
			if door.FractionalDir >= doorSubstepsPerTurn {
				door.FractionalDir -= doorSubstepsPerTurn
			}
		}
	}
	direction := int32(door.FractionalDir) / (doorSubstepsPerTurn / doorDirections)
	door.CurrentDirection = direction & (doorDirections - 1)
	door.Queued = 0
	door.AngularVelocity = 0
}
