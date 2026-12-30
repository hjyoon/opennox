package legacy

import (
	"bytes"
	"container/list"
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

const (
	clientSequenceReplayWindow     = 10_000 // GAME.EXE 0048D4F7.
	clientSequenceGapTimeoutMillis = 30_000 // GAME.EXE 0048D694 waits through this value.
)

type clientSequencePacket struct {
	sequence         uint16 // PE32 +0x08. Zero-extended from packet bytes 1 and 2.
	receivedAtMillis uint64 // PE32 +0x10. GAME.EXE 0048D60D and 0048D612 store both clock words.
	data             []byte // PE32 payload begins at +0x20, with its length at +0x18.
}

// ClientSequenceQueue holds the ordered important messages of one client.
type ClientSequenceQueue struct {
	packets     list.List     // PE32 list sentinel at 006F8AB0.
	readyHead   *list.Element // PE32 006F8ABC. The first packet whose sequence matches.
	waitingHead *list.Element // PE32 006F8AC0. The packet at the gap after a dispatch pass.
	expected    uint16        // PE32 006F8AC4, updated at 0048D6A0 and 0048D70C.
	generation  uint64
}

var clientSequences ClientSequenceQueue

func activeClientSequenceQueue() *ClientSequenceQueue {
	if GetClient != nil {
		if owner, ok := GetClient().(interface {
			ImportantSequenceQueue_6F8AB0() *ClientSequenceQueue
		}); ok {
			return owner.ImportantSequenceQueue_6F8AB0()
		}
	}
	return &clientSequences
}

// clientSequenceAlreadyPassed_48D4F0 identifies retries of recently dispatched
// packets. GAME.EXE PE32 file offset 0x8D4F0.
func clientSequenceAlreadyPassed_48D4F0(expected, sequence uint16) bool {
	if expected < clientSequenceReplayWindow && sequence >= 0xffff-(clientSequenceReplayWindow-expected) {
		return true
	}
	return sequence < expected && sequence >= expected-min(expected, clientSequenceReplayWindow)
}

// find returns the insertion point and sorted index used by GAME.EXE 00425790
// at PE32 file offset 0x25790.
func (q *ClientSequenceQueue) find(sequence uint16) (before *list.Element, index int) {
	for before = q.packets.Front(); before != nil; before = before.Next() {
		if before.Value.(clientSequencePacket).sequence >= sequence {
			break
		}
		index++
	}
	return before, index
}

func (q *ClientSequenceQueue) alreadyQueued_48D560(sequence uint16) bool {
	match, _ := q.find(sequence)
	return match != nil && match.Value.(clientSequencePacket).sequence == sequence
}

func clientSequenceQueueEnd_48D7B0() *int32 {
	// GAME.EXE walks to the end of the queue without mutating it and returns nil.
	return nil
}

func (q *ClientSequenceQueue) add(sequence uint16, data []byte) int {
	expected := q.expected
	if clientSequenceAlreadyPassed_48D4F0(expected, sequence) {
		return 1
	}
	before, index := q.find(sequence)
	if before != nil && before.Value.(clientSequencePacket).sequence == sequence {
		return 1
	}
	packet := clientSequencePacket{sequence: sequence, receivedAtMillis: PlatformTicks(), data: bytes.Clone(data)}
	var inserted *list.Element
	if before != nil {
		inserted = q.packets.InsertBefore(packet, before)
	} else {
		inserted = q.packets.PushBack(packet)
	}
	if expected == sequence {
		q.readyHead = inserted
	}
	return index
}

func (q *ClientSequenceQueue) drain(deliver func([]byte)) int32 {
	var result uint64
	if q.readyHead == nil && q.waitingHead != nil {
		packet := q.waitingHead.Value.(clientSequencePacket)
		result = PlatformTicks() - packet.receivedAtMillis
		if result > clientSequenceGapTimeoutMillis {
			q.expected = packet.sequence
			q.readyHead = q.waitingHead
			q.waitingHead = q.waitingHead.Next()
		}
	}

	entry := q.readyHead
	generation := q.generation
	for entry != nil {
		packet := entry.Value.(clientSequencePacket)
		result = uint64(packet.sequence)
		if packet.sequence != q.expected {
			break
		}
		next := entry.Next()
		if next == nil {
			next = q.packets.Front()
			if next == entry {
				next = nil
			}
		}
		deliver(packet.data)
		if q.generation != generation {
			return int32(result)
		}
		q.expected++
		q.packets.Remove(entry)
		entry = next
	}
	// The legacy drain remembers only the stopping point of this pass.
	q.readyHead, q.waitingHead = nil, entry
	return int32(result)
}

func (q *ClientSequenceQueue) Reset_48D740() {
	q.packets.Init()
	q.readyHead, q.waitingHead = nil, nil
	q.generation++
	q.expected = 0
}

func (q *ClientSequenceQueue) addEnvelope(data []byte) int {
	return q.add(binary.LittleEndian.Uint16(data[1:3]), data[4:])
}

// QueueClientSequencePacket_48D5A0 handles a complete MSG_SEQ_IMPORTANT envelope.
// GAME.EXE PE32 file offset 0x8D5A0.
func QueueClientSequencePacket_48D5A0(data []byte, connected bool) int {
	return activeClientSequenceQueue().Queue_48D5A0(data, connected)
}

func (q *ClientSequenceQueue) Queue_48D5A0(data []byte, connected bool) int {
	if len(data) < 4 {
		return -1
	}
	size := 4 + int(data[3])
	if len(data) < size {
		return -1
	}
	if connected {
		q.addEnvelope(data[:size])
	}
	return size
}

func dispatchClientSequencePackets_48D660() int32 {
	return activeClientSequenceQueue().Dispatch_48D660(func(player ntype.PlayerInd, data []byte) int {
		return ReceiveClientDatagram_48EA70(player, data)
	})
}

func (q *ClientSequenceQueue) Dispatch_48D660(receive func(ntype.PlayerInd, []byte) int) int32 {
	return q.drain(func(data []byte) {
		receive(server.HostPlayerIndex, data[:len(data):len(data)])
	})
}

// DispatchClientSequencePackets_48D660 delivers the contiguous packets in the
// receive queue. GAME.EXE PE32 file offset 0x8D660.
func DispatchClientSequencePackets_48D660() {
	dispatchClientSequencePackets_48D660()
}

// InitClientSequenceQueue_48D740 initializes the receive queue and expected
// sequence. GAME.EXE PE32 file offset 0x8D740.
func InitClientSequenceQueue_48D740() {
	activeClientSequenceQueue().Reset_48D740()
}

// ReleaseClientSequenceQueue_48D760 clears the receive queue at disconnect.
// GAME.EXE PE32 file offset 0x8D760.
func ReleaseClientSequenceQueue_48D760() {
	activeClientSequenceQueue().Reset_48D740()
}
