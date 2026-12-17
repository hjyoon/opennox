package legacy

import "github.com/opennox/opennox/v1/common/memmap"

const (
	serverBrowserFilterModeOffset_6F7B30    = 0x6F7B30 - 0x5D4594
	serverBrowserFilterRecordsOffset_6F7B40 = 0x6F7B40 - 0x5D4594
	serverBrowserFilterWordCount            = 11 // PE32 0048A008 copies eleven DWORDs per filter set.
)

// WOLServerFilter is the eleven-DWORD record copied by GAME.EXE 0048A008.
type WOLServerFilter struct {
	CheckLatency              uint32    // PE32 +0x00.
	ExcludeClosed             uint32    // PE32 +0x04.
	ExcludePrivate            uint32    // PE32 +0x08.
	ResolutionFilterSelection uint32    // PE32 +0x0C. GAME.EXE 00489945 sets bit 7 and 00489A4E reads the selection.
	MaxLatency                uint32    // PE32 +0x10.
	MatchRules                uint32    // PE32 +0x14.
	Reserved                  [4]uint32 // PE32 +0x18. Retained by the full record copy.
	MatchVersion              uint32    // PE32 +0x28.
}

func wolServerFilterMode(filterSetIndex int32) *uint32 {
	return memmap.PtrUint32(0x5D4594, uintptr(serverBrowserFilterModeOffset_6F7B30+4*filterSetIndex))
}

func wolServerFilterRecord(filterSetIndex int32) *WOLServerFilter {
	return memmap.PtrT[WOLServerFilter](0x5D4594, uintptr(serverBrowserFilterRecordsOffset_6F7B40+4*serverBrowserFilterWordCount*filterSetIndex))
}

func StoreServerBrowserFilter_489FF0(filterSetIndex, mode int32, filter WOLServerFilter) int32 {
	*wolServerFilterMode(filterSetIndex) = uint32(mode)
	*wolServerFilterRecord(filterSetIndex) = filter
	return serverBrowserFilterWordCount * filterSetIndex
}

func ServerBrowserFilter_48A020(filterSetIndex int32) (int32, WOLServerFilter) {
	mode := *wolServerFilterMode(filterSetIndex)
	return int32(mode), *wolServerFilterRecord(filterSetIndex)
}
