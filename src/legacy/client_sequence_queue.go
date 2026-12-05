package legacy

import (
	"bytes"
	"container/list"
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type clientSequencePacket struct {
	sequence   uint16 // PE32 +0x08. Copied from packet bytes 1 and 2.
	receivedAt uint64 // PE32 +0x10. GAME.EXE 0048D608 reads the platform tick.
	data       []byte // PE32 payload begins at +0x20, with its length at +0x18.
}

type clientSequenceQueue struct {
	packets     list.List     // PE32 list sentinel at 006F8AB0.
	readyHead   *list.Element // PE32 006F8ABC. The first packet whose sequence matches.
	waitingHead *list.Element // PE32 006F8AC0. The packet at the gap after a dispatch pass.
	generation  uint64
}

var clientSequences clientSequenceQueue

func expectedClientSequence_6F8AC4() *uint16 {
	const expectedClientSequenceOffset_6F8AC4 = 1197360
	return memmap.PtrUint16(0x5D4594, expectedClientSequenceOffset_6F8AC4)
}

func clientSequenceAlreadyPassed_48D4F0(expected, sequence uint16) bool {
	const window = 10000
	if expected < window && sequence >= 0xffff-(window-expected) {
		return true
	}
	return sequence < expected && sequence >= expected-min(expected, window)
}

func clientSequenceTicks() uint64 {
	return uint64(uint32(PlatformTicks()))
}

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
	packet := clientSequencePacket{sequence: sequence, receivedAt: clientSequenceTicks(), data: bytes.Clone(data)}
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
		result = clientSequenceTicks() - packet.receivedAt
		if result > 30000 {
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

func DispatchClientSequencePackets_48D660() {
	dispatchClientSequencePackets_48D660()
}

func InitClientSequenceQueue_48D740() {
	resetClientSequencePackets()
}

func ReleaseClientSequenceQueue_48D760() {
	resetClientSequencePackets()
}
