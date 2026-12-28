package server

import (
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/player"
)

const playerControlQueueCapacity = 128

type serverControlQueues struct {
	byPlayer [common.MaxPlayers]playerControlQueue
}

func (s *serverControlQueues) Player(playerIndex int) *playerControlQueue {
	return &s.byPlayer[playerIndex]
}

type PlayerCtrl struct {
	Code   player.CtrlCode // PE32 +0x08 in the control record decoded at GAME.EXE 0051AAA0.
	Data   uint32          // PE32 +0x0C. Payload copied into a zeroed DWORD.
	Active bool            // PE32 +0x10. Set to 1 on decode.
}

func (e *PlayerCtrl) Uint8() byte {
	return byte(e.Data)
}

func (e *PlayerCtrl) Uint16() uint16 {
	return uint16(e.Data)
}

func (e *PlayerCtrl) Uint32() uint32 {
	return e.Data
}

type playerControlQueue struct {
	events      [playerControlQueueCapacity]PlayerCtrl // GAME.EXE 0081B958, stride 0xC00 per player.
	readIndex   int                                    // GAME.EXE 0081B858, a DWORD per player.
	queuedCount int                                    // GAME.EXE 0081B8D8, a DWORD per player.
	traceIDs    *[playerControlQueueCapacity]uint64    // Optional Go-only metadata.
}

// Append implements the queue insertion in GAME.EXE 0051A9B4–0051A9F7.
func (queue *playerControlQueue) Append(controls []PlayerCtrl) {
	startIndex := queue.queuedCount
	if startIndex+len(controls) < len(queue.events) {
		queue.queuedCount += copy(queue.events[startIndex:], controls)
		if queue.traceIDs != nil {
			clear(queue.traceIDs[startIndex:queue.queuedCount])
		}
	}
	// GAME.EXE 0051A9FD filters the queued directions even when the new packet does not fit.
	queue.retainNewestDirectionalControls_51AA20()
}

func (queue *playerControlQueue) markTrace(index int, id uint64) {
	if queue.traceIDs == nil {
		queue.traceIDs = new([playerControlQueueCapacity]uint64)
	}
	queue.traceIDs[index] = id
}

// TakeTraceID transfers the current active record's diagnostic ID once.
func (queue *playerControlQueue) TakeTraceID() uint64 {
	if queue.traceIDs == nil {
		return 0
	}
	id := queue.traceIDs[queue.readIndex]
	queue.traceIDs[queue.readIndex] = 0
	return id
}

// retainNewestDirectionalControls_51AA20 keeps the latest active forward, left and right inputs.
func (queue *playerControlQueue) retainNewestDirectionalControls_51AA20() {
	var seenMoveLeft, seenMoveRight, seenMoveForward bool
	for i := queue.queuedCount - 1; i >= 0; i-- {
		control := &queue.events[i]
		if !control.Active {
			continue
		}
		if control.Code == player.CCMoveForward {
			if seenMoveForward {
				control.Active = false
			} else {
				seenMoveForward = true
			}
		} else if control.Code == player.CCMoveLeft {
			if seenMoveLeft {
				control.Active = false
			} else {
				seenMoveLeft = true
			}
		} else if control.Code == player.CCMoveRight {
			if seenMoveRight {
				control.Active = false
			} else {
				seenMoveRight = true
			}
		}
	}
}

// First restarts active record iteration at GAME.EXE 0051AB50.
func (queue *playerControlQueue) First() *PlayerCtrl {
	queue.readIndex = 0
	if queue.queuedCount <= 0 {
		return nil
	}
	for !queue.events[queue.readIndex].Active {
		queue.readIndex++
		if queue.readIndex >= queue.queuedCount {
			return nil
		}
	}
	return &queue.events[queue.readIndex]
}

// Next advances active record iteration at GAME.EXE 0051ABC0.
func (queue *playerControlQueue) Next() *PlayerCtrl {
	queue.readIndex++
	if queue.readIndex >= queue.queuedCount {
		return nil
	}
	for !queue.events[queue.readIndex].Active {
		queue.readIndex++
		if queue.readIndex >= queue.queuedCount {
			return nil
		}
	}
	return &queue.events[queue.readIndex]
}

// Reset discards pending events by clearing their count. GAME.EXE 0051AC30,
// PE32 file offset 0x11AC30, retains the read index and event storage.
func (queue *playerControlQueue) Reset() {
	queue.queuedCount = 0
}

// IsEmpty checks the record count at GAME.EXE 0051AC40.
func (queue *playerControlQueue) IsEmpty() bool {
	return queue.queuedCount == 0
}
