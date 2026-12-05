package legacy

import (
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// The two encoded words precede the native-width links at the C boundary.
type playerProtectionRecord struct {
	token uint32                  // PE32 +0x00. Encoded record identifier.
	value uint32                  // PE32 +0x04. Encoded protected value.
	next  *playerProtectionRecord // PE32 +0x08. Traversed by 0056F3BD.
	prev  *playerProtectionRecord // PE32 +0x0C. Read during unlink at 0056F521.
}

var playerProtectionState struct {
	head      *playerProtectionRecord // PE32 0083AB0C.
	tail      *playerProtectionRecord // PE32 0083AB14.
	checksum  uint32                  // PE32 0083AAFC.
	key       uint32                  // PE32 0083AB10.
	nextToken uint32                  // PE32 0083AB18.
}

const playerProtectionCountOffset_5D2FA4 = 311204

func playerProtectionCount() *uint16 {
	return memmap.PtrUint16(0x587000, playerProtectionCountOffset_5D2FA4)
}

func initPlayerProtection() int32 {
	seedPlayerProtectionRandomState(int32(time.Now().Unix()))
	playerProtectionState.tail = nil
	playerProtectionState.key = gameFrame()
	playerProtectionState.head = nil
	*playerProtectionCount() = 0
	playerProtectionState.nextToken = minimumPlayerProtectionToken
	playerProtectionState.key ^= nextPlayerProtectionMask()
	playerProtectionState.checksum = ^playerProtectionState.key
	*memmap.PtrUint32(0x5D4594, 2516340) = uint32(createPlayerProtectionInt(0))
	createUnusedPlayerProtectionRecords()
	last := createPlayerProtectionInt(1)
	*memmap.PtrUint32(0x5D4594, 2516332) = uint32(last)
	return last
}

func nextPlayerProtectionMask() uint32 {
	return uint32(playerProtectionRandomRange(1, -1))
}

func createUnusedPlayerProtectionRecords() int32 {
	var result int32
	for range 7 {
		result = createPlayerProtectionRecord(playerProtectionState.nextToken, 0)
		playerProtectionState.nextToken++
	}
	return result
}

func createPlayerProtectionRecord(token, value uint32) int32 {
	var record playerProtectionRecord
	ptr, _ := alloc.Calloc(1, unsafe.Sizeof(record))
	if ptr == nil {
		return 0
	}
	node := (*playerProtectionRecord)(ptr)
	mask := playerProtectionState.key
	node.token = token ^ mask
	node.value = value ^ mask
	playerProtectionState.checksum ^= node.token ^ node.value
	return insertPlayerProtectionRecord(node)
}

func insertPlayerProtectionRecord(node *playerProtectionRecord) int32 {
	count := playerProtectionCount()
	if *count == 0 {
		*count++
		playerProtectionState.tail = node
		playerProtectionState.head = node
		return 1
	}

	before := playerProtectionState.head
	index := uint16(commonRandomInt(0, int32(*count)-1))
	for i := uint16(0); before != nil && i != index; i++ {
		before = before.next
	}
	node.prev = before.prev
	node.next = before
	before.prev = node
	if node.prev != nil {
		node.prev.next = node
	} else {
		playerProtectionState.head = node
	}
	*count++
	return 1
}

func ClearPlayerProtectionRecords_56F3B0() {
	for node := playerProtectionState.head; node != nil; {
		next := node.next
		alloc.Free(node)
		node = next
	}
	playerProtectionState.checksum = 0
	*playerProtectionCount() = 0
	playerProtectionState.key = 0
	playerProtectionState.tail = nil
	playerProtectionState.head = nil
}

func createPlayerProtectionInt(value int32) int32 {
	token := playerProtectionState.nextToken
	if createPlayerProtectionRecord(token, uint32(value)) == 0 {
		return 0
	}
	playerProtectionState.nextToken++
	return int32(token)
}

// NextPlayerProtectionToken_83AB18 reads the token loaded at GAME.EXE 0056F404.
func NextPlayerProtectionToken_83AB18() int {
	return int(playerProtectionState.nextToken)
}

// AdvancePlayerProtectionToken_83AB18 mirrors the store at GAME.EXE 0056F421.
func AdvancePlayerProtectionToken_83AB18() {
	playerProtectionState.nextToken++
}

func removePlayerProtectionRecord(token uint32) int32 {
	node := findPlayerProtectionRecord(token)
	if node == nil {
		return 0
	}
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		playerProtectionState.head = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	} else {
		playerProtectionState.tail = node.prev
	}
	playerProtectionState.checksum ^= node.token ^ node.value
	*playerProtectionCount()--
	alloc.Free(node)
	return 1
}

func findPlayerProtectionRecord(token uint32) *playerProtectionRecord {
	encoded := token ^ playerProtectionState.key
	for node := playerProtectionState.head; node != nil; node = node.next {
		if node.token == encoded {
			return node
		}
	}
	return nil
}

func remaskPlayerProtectionRecords() int32 {
	frame := gameFrame()
	oldMask := playerProtectionState.key
	newMask := frame ^ nextPlayerProtectionMask()
	delta := oldMask ^ newMask
	playerProtectionState.checksum = ^newMask
	count := playerProtectionCount()
	for i := int32(0); i < int32(*count)>>2; i++ {
		low := commonRandomInt(0, int32(*count)>>1)
		size := int32(*count)
		high := commonRandomInt((size>>1)+1, size-1)
		if low != high {
			second := playerProtectionRecordByIndex(high)
			first := playerProtectionRecordByIndex(low)
			swapPlayerProtectionWords((*[2]uint32)(unsafe.Pointer(first)), (*[2]uint32)(unsafe.Pointer(second)))
		}
	}

	playerProtectionState.key = 0
	for node := playerProtectionState.head; node != nil; node = node.next {
		node.token ^= delta
		node.value ^= delta
		playerProtectionState.checksum ^= node.token ^ node.value
	}
	*memmap.PtrUint32(0x5D4594, 2516364)++
	playerProtectionState.key = newMask
	return int32(newMask)
}

func playerProtectionRecordByIndex(index int32) *playerProtectionRecord {
	for node := playerProtectionState.head; node != nil; node = node.next {
		if index == 0 {
			return node
		}
		index--
	}
	return nil
}

func swapPlayerProtectionWords(first, second *[2]uint32) {
	if first == nil || second == nil {
		return
	}
	*first, *second = *second, *first
	*memmap.PtrUint32(0x5D4594, 2516360)++
}
