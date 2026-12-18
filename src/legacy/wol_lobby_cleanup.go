package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	wolStateQueuePointerOffset_595314        = 58132  // GAME.EXE 0x41DA18 loads the event buffer pointer indexed by state.
	wolStateQueueStridePE32                  = 16     // GAME.EXE 0x41DA15 multiplies the state index by the PE32 entry stride.
	wolGameRecordNameOffsetPE32              = 36     // GAME.EXE 0x41F7AB addresses the game name at +0x24.
	wolGameListingUpdatePendingOffset_62F188 = 371700 // GAME.EXE 0x416660 signals the requested game listing update.
)

// The original 32-bit lists use the same field order with four-byte pointers.
type wolChannelGroup struct {
	_                    [6]uint32
	EntryCount           uint32               // PE32 +0x18
	FirstEntry           *wolChannelListEntry // PE32 +0x1C
	LastEntryAddressPE32 uint32               // PE32 +0x20, cleared by 0x41EC77
	Next                 *wolChannelGroup     // PE32 +0x24
}

type wolChannelListEntry struct {
	Record unsafe.Pointer // PE32 +0x00, set at 0x41ED86
	_      [36]byte
	Next   *wolChannelListEntry // PE32 +0x28
}

type wolGameListNode struct {
	Record unsafe.Pointer // PE32 +0x00
	_      [16]byte
	Next   *wolGameListNode // PE32 +0x14
}

var (
	wolChannelGroups_655938 *wolChannelGroup
	wolGameRecords_656254   *wolGameListNode
	wolFreeForeignRecord    func(unsafe.Pointer)
)

func wolChannelHead() **wolChannelGroup  { return &wolChannelGroups_655938 }
func wolGameListHead() **wolGameListNode { return &wolGameRecords_656254 }

func wolFreeOwnedRecord(record unsafe.Pointer) {
	if record != nil && !alloc.TryFreePtr(record) && wolFreeForeignRecord != nil {
		wolFreeForeignRecord(record)
	}
}

func clearWOLChannelEntries_41EC30() int32 {
	head := *wolChannelHead()
	legacyWords.wolListedChannelCount_655948 = 0
	legacyWords.wolListedChannelPopulation_65594C = 0
	for channel := head; channel != nil; channel = channel.Next {
		for entry := channel.FirstEntry; entry != nil; {
			next := entry.Next
			wolFreeOwnedRecord(entry.Record)
			wolFreeOwnedRecord(unsafe.Pointer(entry))
			entry = next
		}
		channel.FirstEntry = nil
		channel.LastEntryAddressPE32 = 0
		channel.EntryCount = 0
	}
	result := int32(WOLState_41E2F0())
	if result == 7 {
		result = enqueueWOLStateEvent_41DA70(int32(WOLState_41E2F0()), 10)
	}
	legacyWords.wolSelectedChannelGroup_655950 = 0
	return result
}

func clearWOLGameRecords_41F4B0() int32 {
	for game := *wolGameListHead(); game != nil; {
		next := game.Next
		wolFreeOwnedRecord(game.Record)
		wolFreeOwnedRecord(unsafe.Pointer(game))
		game = next
	}
	wolGameRecords_656254 = nil
	legacyWords.wolGameListTail_656258 = 0
	legacyWords.wolGameListCursor_65625C = 0
	result := int32(WOLState_41E2F0())
	if result == 7 {
		result = enqueueWOLStateEvent_41DA70(int32(WOLState_41E2F0()), 11)
	}
	return result
}

func ClearWOLChannelEntries_41EC30() { clearWOLChannelEntries_41EC30() }
func ClearWOLGameRecords_41F4B0()    { clearWOLGameRecords_41F4B0() }

// FinishWOLLobbyShutdown_44632D runs the cleanup shared by GAME.EXE
// 0044632D and the disconnect dialog Exit handler at 004AB3BC.
func FinishWOLLobbyShutdown_44632D() bool {
	if InternetGameFlag_85B7B0() == 0 || WOLState_41E2F0() != 9 {
		return false
	}
	ClearWOLGameRecords_41F4B0()
	ClearWOLChannelEntries_41EC30()
	FreeMOTD_446490(0)
	MarkWOLConnectionLost_44B000()
	return true
}

// QueueWestwoodRoundStart schedules STARTG on the signed-in Go game channel.
var QueueWestwoodRoundStart func() bool

func RequestWOLGameListingUpdate_41D650() {
	wolGameRecordByName_41F800(wolLoginNameBuffer_656E78())
	if QueueWestwoodRoundStart != nil {
		QueueWestwoodRoundStart()
	}
	gameSettingsPutDWORD4161E0(wolGameListingUpdatePendingOffset_62F188, 1)
}

// RequestWOLMapStart_41D650 applies the shared conditions at 00459249 and 004D26A1.
func RequestWOLMapStart_41D650(newGame byte) {
	if newGame != 0 {
		return
	}
	if ConnectionMode_43AF70() == 1 {
		RequestWOLGameListingUpdate_41D650()
	} else if QueueWestwoodRoundStart != nil && QueueWestwoodRoundStart() {
		gameSettingsPutDWORD4161E0(wolGameListingUpdatePendingOffset_62F188, 1)
	}
}

// ApplyWOLGameID_416670 is called on the game thread after a successful STARTG
// response. GAME.EXE 0040C670 passes the server's DWORD even when it is zero.
func ApplyWOLGameID_416670(id uint32) {
	gameSettingsPutDWORD4161E0(wolGameListingUpdatePendingOffset_62F188, 0)
	(*server.Settings)(serverSettingsAddress_416640()).WOLGameID = id
}

func ResetWOLStateQueue_41DA10(state int) { resetWOLStateQueue_41DA10(int32(state)) }

// GAME.EXE 0041F790 stops reading either name at the first different byte
// or the shared NUL. It returns the first matching list node.
func findWOLGameListNode_41F790(name *byte) *wolGameListNode {
	if name == nil {
		return nil
	}
	for game := wolGameRecords_656254; game != nil; game = game.Next {
		recordName := unsafe.Add(game.Record, wolGameRecordNameOffsetPE32)
		for i := 0; ; i++ {
			unit := *(*byte)(unsafe.Add(recordName, i))
			if unit != *(*byte)(unsafe.Add(unsafe.Pointer(name), i)) {
				break
			}
			if unit == 0 {
				return game
			}
		}
	}
	return nil
}

func wolGameRecordByName_41F800(name *byte) unsafe.Pointer {
	if game := findWOLGameListNode_41F790(name); game != nil {
		return game.Record
	}
	return nil
}

const wolQueueSize = 23

func resetWOLStateQueue_41DA10(state int32) int32 {
	offset := uintptr(wolStateQueuePointerOffset_595314 + wolStateQueueStridePE32*int(state))
	queue := (*[wolQueueSize]uint16)(*memmap.PtrPtr(0x587000, offset))
	if queue != nil {
		clear(queue[:])
		*memmap.PtrUint32(0x587000, offset+4) = 0
	}
	return 0
}

func enqueueWOLStateEvent_41DA70(state int32, event int16) int32 {
	offset := uintptr(wolStateQueuePointerOffset_595314 + wolStateQueueStridePE32*int(state))
	queue := (*[wolQueueSize]uint16)(*memmap.PtrPtr(0x587000, offset))
	if queue != nil {
		count := memmap.PtrUint32(0x587000, offset+4)
		if *count < wolQueueSize {
			queue[*count] = uint16(event)
			(*count)++
			return wolStateQueueStridePE32 * state
		}
	}
	result := ChangeWOLState_41E300(11)
	if result != 0 {
		legacyWords.wolLastEventResult_85DEC0 = 0
	}
	return int32(result)
}

func EnqueueWOLStateEvent_41DA70(state, event int) int {
	return int(enqueueWOLStateEvent_41DA70(int32(state), int16(event)))
}
