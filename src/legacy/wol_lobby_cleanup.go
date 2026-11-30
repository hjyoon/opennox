package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// The original 32-bit lists use the same field order with four-byte pointers.
type wolChannel struct {
	_        [6]uint32
	State    uint32
	Messages *wolChannelMessage
	Count    uint32
	Next     *wolChannel
}

type wolChannelMessage struct {
	Text unsafe.Pointer
	_    [36]byte
	Next *wolChannelMessage
}

type wolGameListNode struct {
	Data unsafe.Pointer
	_    [16]byte
	Next *wolGameListNode
}

var (
	wolChannels          *wolChannel
	wolGames             *wolGameListNode
	wolFreeForeignRecord func(unsafe.Pointer)
)

func wolChannelHead() **wolChannel       { return &wolChannels }
func wolGameListHead() **wolGameListNode { return &wolGames }

func wolFreeOwnedRecord(record unsafe.Pointer) {
	if record != nil && !alloc.TryFreePtr(record) && wolFreeForeignRecord != nil {
		wolFreeForeignRecord(record)
	}
}

func clearWOLChannelMessages() int32 {
	head := *wolChannelHead()
	legacyWords.dword_5d4594_529332 = 0
	legacyWords.dword_5d4594_529336 = 0
	for channel := head; channel != nil; channel = channel.Next {
		for message := channel.Messages; message != nil; {
			next := message.Next
			wolFreeOwnedRecord(message.Text)
			wolFreeOwnedRecord(unsafe.Pointer(message))
			message = next
		}
		channel.Messages = nil
		channel.Count = 0
		channel.State = 0
	}
	result := int32(Sub_41E2F0())
	if result == 7 {
		result = queueWOLMessage(int32(Sub_41E2F0()), 10)
	}
	legacyWords.dword_5d4594_529340 = 0
	return result
}

func clearWOLGames() int32 {
	for game := *wolGameListHead(); game != nil; {
		next := game.Next
		wolFreeOwnedRecord(game.Data)
		wolFreeOwnedRecord(unsafe.Pointer(game))
		game = next
	}
	wolGames = nil
	legacyWords.dword_5d4594_531652 = 0
	legacyWords.dword_5d4594_531656 = 0
	result := int32(Sub_41E2F0())
	if result == 7 {
		result = queueWOLMessage(int32(Sub_41E2F0()), 11)
	}
	return result
}

func Sub_41EC30() { clearWOLChannelMessages() }
func Sub_41F4B0() { clearWOLGames() }

func Sub_41D650() {
	findWOLGame(Sub_41FA40())
	*memmap.PtrUint32(0x5D4594, 371700) = 1
}

func Sub_41DA10(index int) { resetWOLQueue(int32(index)) }

func findWOLGame(name string) *wolGameListNode {
	for game := wolGames; game != nil; game = game.Next {
		if alloc.GoString((*byte)(unsafe.Add(game.Data, 36))) == name {
			return game
		}
	}
	return nil
}

const wolQueueSize = 23

func resetWOLQueue(index int32) int32 {
	offset := uintptr(58132 + 16*int(index))
	queue := (*[wolQueueSize]uint16)(*memmap.PtrPtr(0x587000, offset))
	if queue != nil {
		clear(queue[:])
		*memmap.PtrUint32(0x587000, offset+4) = 0
	}
	return 0
}

func queueWOLMessage(index int32, event int16) int32 {
	offset := uintptr(58132 + 16*int(index))
	queue := (*[wolQueueSize]uint16)(*memmap.PtrPtr(0x587000, offset))
	if queue != nil {
		count := memmap.PtrUint32(0x587000, offset+4)
		if *count < wolQueueSize {
			queue[*count] = uint16(event)
			(*count)++
			return 16 * index
		}
	}
	result := Sub_41E300(11)
	if result != 0 {
		legacyWords.dword_5d4594_2660652 = 0
	}
	return int32(result)
}

func Sub_41DA70(index, event int) int { return int(queueWOLMessage(int32(index), int16(event))) }
