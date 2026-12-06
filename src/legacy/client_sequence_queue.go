package legacy

import (
	"bytes"
	"container/list"
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	clientSequenceReplayWindow          = 10_000              // GAME.EXE 0048D4F7.
	clientSequenceGapTimeoutMillis      = 30_000              // GAME.EXE 0048D694 waits through this value.
	expectedClientSequenceOffset_6F8AC4 = 0x6F8AC4 - 0x5D4594 // GAME.EXE 0048D6A0 and 0048D70C update the expected word.
)

type clientSequencePacket struct {
	sequence         uint16 // PE32 +0x08. Zero-extended from packet bytes 1 and 2.
	receivedAtMillis uint64 // PE32 +0x10. GAME.EXE 0048D60D and 0048D612 store both clock words.
	data             []byte // PE32 payload begins at +0x20, with its length at +0x18.
}

type clientSequenceQueue struct {
	packets     list.List     // PE32 list sentinel at 006F8AB0.
	readyHead   *list.Element // PE32 006F8ABC. The first packet whose sequence matches.
	waitingHead *list.Element // PE32 006F8AC0. The packet at the gap after a dispatch pass.
	generation  uint64
}

var clientSequences clientSequenceQueue

func expectedClientSequence_6F8AC4() *uint16 {
	return memmap.PtrUint16(0x5D4594, expectedClientSequenceOffset_6F8AC4)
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
func (q *clientSequenceQueue) find(sequence uint16) (before *list.Element, index int) {
	for before = q.packets.Front(); before != nil; before = before.Next() {
		if before.Value.(clientSequencePacket).sequence >= sequence {
			break
		}
		index++
	}
	return before, index
}

func (q *clientSequenceQueue) add(expected, sequence uint16, data []byte) int {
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

func (q *clientSequenceQueue) drain(expected *uint16, deliver func([]byte)) int32 {
	var result uint64
	if q.readyHead == nil && q.waitingHead != nil {
		packet := q.waitingHead.Value.(clientSequencePacket)
		result = PlatformTicks() - packet.receivedAtMillis
		if result > clientSequenceGapTimeoutMillis {
			*expected = packet.sequence
			q.readyHead = q.waitingHead
			q.waitingHead = q.waitingHead.Next()
		}
	}

	entry := q.readyHead
	generation := q.generation
	for entry != nil {
		packet := entry.Value.(clientSequencePacket)
		result = uint64(packet.sequence)
		if packet.sequence != *expected {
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
		*expected++
		q.packets.Remove(entry)
		entry = next
	}
	// The legacy drain remembers only the stopping point of this pass.
	q.readyHead, q.waitingHead = nil, entry
	return int32(result)
}

func resetClientSequencePackets() {
	clientSequences.packets.Init()
	clientSequences.readyHead, clientSequences.waitingHead = nil, nil
	clientSequences.generation++
	*expectedClientSequence_6F8AC4() = 0
}

func queueClientSequencePacket(data []byte) int {
	return clientSequences.add(*expectedClientSequence_6F8AC4(), binary.LittleEndian.Uint16(data[1:3]), data[4:])
}

// QueueClientSequencePacket_48D5A0 handles a complete MSG_SEQ_IMPORTANT envelope.
// GAME.EXE PE32 file offset 0x8D5A0.
func QueueClientSequencePacket_48D5A0(data []byte, connected bool) int {
	if len(data) < 4 {
		return -1
	}
	size := 4 + int(data[3])
	if len(data) < size {
		return -1
	}
	if connected {
		queueClientSequencePacket(data[:size])
	}
	return size
}

func dispatchClientSequencePackets_48D660() int32 {
	return clientSequences.drain(expectedClientSequence_6F8AC4(), func(data []byte) {
		Nox_xxx_netOnPacketRecvCli_48EA70(server.HostPlayerIndex, unsafe.SliceData(data), len(data))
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
	resetClientSequencePackets()
}

// ReleaseClientSequenceQueue_48D760 clears the receive queue at disconnect.
// GAME.EXE PE32 file offset 0x8D760.
func ReleaseClientSequenceQueue_48D760() {
	resetClientSequencePackets()
}
