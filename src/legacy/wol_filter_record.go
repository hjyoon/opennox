package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	serverBrowserFilterModeOffset_6F7B30    = 0x6F7B30 - 0x5D4594
	serverBrowserFilterRecordsOffset_6F7B40 = 0x6F7B40 - 0x5D4594
	serverBrowserFilterWordCount            = 11 // PE32 0048A008 copies eleven DWORDs per filter set.
)

type wolServerFilter struct {
	checkLatency              uint32    // PE32 +0x00.
	excludeClosed             uint32    // PE32 +0x04.
	excludePrivate            uint32    // PE32 +0x08.
	resolutionFilterSelection uint32    // PE32 +0x0C. GAME.EXE 00489945 sets bit 7 and 00489A4E reads the selection.
	maxLatency                uint32    // PE32 +0x10.
	matchRules                uint32    // PE32 +0x14.
	reserved                  [4]uint32 // PE32 +0x18. Retained by the full record copy.
	matchVersion              uint32    // PE32 +0x28.
}

func wolServerFilterMode(filterSetIndex int32) *uint32 {
	return memmap.PtrUint32(0x5D4594, uintptr(serverBrowserFilterModeOffset_6F7B30+4*filterSetIndex))
}

func wolServerFilterRecord(filterSetIndex int32) *wolServerFilter {
	return memmap.PtrT[wolServerFilter](0x5D4594, uintptr(serverBrowserFilterRecordsOffset_6F7B40+4*serverBrowserFilterWordCount*filterSetIndex))
}

func StoreServerBrowserFilter_489FF0(filterSetIndex, mode int, filterWords unsafe.Pointer) {
	storeServerBrowserFilter_489FF0(int32(filterSetIndex), uint32(mode), filterWords)
}

func storeServerBrowserFilter_489FF0(filterSetIndex int32, mode uint32, filterWords unsafe.Pointer) int32 {
	*wolServerFilterMode(filterSetIndex) = mode
	*wolServerFilterRecord(filterSetIndex) = *(*wolServerFilter)(filterWords)
	return serverBrowserFilterWordCount * filterSetIndex
}

func ServerBrowserFilter_48A020(filterSetIndex int) (int, []int32) {
	mode := *wolServerFilterMode(int32(filterSetIndex))
	filter := wolServerFilterRecord(int32(filterSetIndex))
	return int(mode), unsafe.Slice((*int32)(unsafe.Pointer(filter)), serverBrowserFilterWordCount)
}
