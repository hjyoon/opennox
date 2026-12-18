package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	wolLoginNameOffset_656E78            = 0x656E78 - 0x5D4594
	wolSessionRecordPointerOffset_656EB0 = 0x656EB0 - 0x5D4594
	wolSavedLoginNameOffset_656260       = 0x656260 - 0x5D4594
	wolSavedLoginKeyOffset_65626A        = 0x65626A - 0x5D4594
	wolSavedLoginRecordSizePE32          = 24 // GAME.EXE 0041FBEE and 0041FC03 scale the selected index by 24.
	wolNoSavedLoginRecord                = ^uint32(0)

	wolSessionTitleOffsetPE32        = 0x18 // GAME.EXE 0041FE82
	wolSessionLoginNameOffsetPE32    = 0xe4 // GAME.EXE 0041FE29
	wolSessionLoginKeyOffsetPE32     = 0xee // GAME.EXE 0041FE3D
	wolReconnectScratchOffset_85DC40 = 0x85DC40 - 0x85B3FC
	wolReconnectScratchSize          = 0x6c // GAME.EXE 0041FDE3 clears 27 DWORDs.
)

func wolLoginNameBuffer_656E78() *byte {
	return (*byte)(memmap.PtrOff(0x5D4594, wolLoginNameOffset_656E78))
}

func WOLLoginName_41FA40() string { return alloc.GoString(wolLoginNameBuffer_656E78()) }

func storeWOLLoginName_41FA50(source *byte) {
	if source == nil {
		return
	}
	text := alloc.GoString(source)
	destination := memmap.Slice(0x5D4594, wolLoginNameOffset_656E78)
	copy(destination, text)
	destination[len(text)] = 0
}

func wolSavedLoginField(index, fieldOffset uint32) *byte {
	// The original x86 address arithmetic wraps at 32 bits.
	offset := fieldOffset + wolSavedLoginRecordSizePE32*index
	return (*byte)(memmap.PtrOff(0x5D4594, uintptr(offset)))
}

func readWOLLoginRecordFields_41FBE0(nameOut, keyOut unsafe.Pointer) int32 {
	index := worldWordStorage.wolSelectedLoginRecordIndex_595A8C
	if index == wolNoSavedLoginRecord {
		return 0
	}
	// These C-owned output slots may be uninitialized. A Go pointer write
	// barrier would interpret their old bytes as Go heap references.
	*(*uintptr)(nameOut) = uintptr(unsafe.Pointer(wolSavedLoginField(index, wolSavedLoginNameOffset_656260)))
	// GAME.EXE 0041FBFA reloads the selected index after the first store.
	index = worldWordStorage.wolSelectedLoginRecordIndex_595A8C
	*(*uintptr)(keyOut) = uintptr(unsafe.Pointer(wolSavedLoginField(index, wolSavedLoginKeyOffset_65626A)))
	return 1
}

func wolSessionRecord_4207E0() unsafe.Pointer {
	return *memmap.PtrPtr(0x5D4594, wolSessionRecordPointerOffset_656EB0)
}

func restoreWOLSessionRecord_41FDE0() int32 {
	clear(memmap.Slice(0x85B3FC, wolReconnectScratchOffset_85DC40)[:wolReconnectScratchSize])
	index := worldWordStorage.wolSelectedLoginRecordIndex_595A8C
	if index == wolNoSavedLoginRecord {
		return 0
	}
	record := wolSessionRecord_4207E0()
	if record == nil {
		return 1
	}
	loginName := wolSavedLoginField(index, wolSavedLoginNameOffset_656260)
	loginKey := wolSavedLoginField(index, wolSavedLoginKeyOffset_65626A)
	alloc.Strcpy(unsafe.Add(record, wolSessionLoginNameOffsetPE32), unsafe.Pointer(loginName))
	alloc.Strcpy(unsafe.Add(record, wolSessionLoginKeyOffsetPE32), unsafe.Pointer(loginKey))
	storeWOLLoginName_41FA50(loginName)

	if wolSessionTitleIsOfficial_41FE82(unsafe.Add(record, wolSessionTitleOffsetPE32)) {
		noxflags.SetGame(noxflags.GameWOLOfficialSession)
	} else {
		noxflags.UnsetGame(noxflags.GameWOLOfficialSession)
	}
	return 1
}

// GAME.EXE 0041FE8B scans as far as the first colon or NUL. The comparison
// starts one byte after that delimiter and stops at the first mismatch.
func wolSessionTitleIsOfficial_41FE82(title unsafe.Pointer) bool {
	for ch := *(*byte)(title); ch != ':' && ch != 0; ch = *(*byte)(title) {
		title = unsafe.Add(title, 1)
	}
	const official = "Official"
	for i := 0; i < len(official); i++ {
		if *(*byte)(unsafe.Add(title, i+1)) != official[i] {
			return false
		}
	}
	return true
}
