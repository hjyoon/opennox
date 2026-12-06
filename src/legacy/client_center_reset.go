package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func ResetCenterMessages_445450() { resetCenterMessages445450(memmap.PtrOff, copyCenterMessage) }

func copyCenterMessage(dst, src *uint16) *uint16 {
	copyLegacyWide(dst, src)
	return dst
}

func resetCenterMessages445450(memory func(uintptr, uintptr) unsafe.Pointer, copyText func(*uint16, *uint16) *uint16) *uint16 {
	var lastClearedText *uint16
	for index := uint32(0); index < centerMessageSlotCount; index++ {
		slot := centerMessageSlotAt_69D790(memory, index)
		emptyText := (*uint16)(memory(centerMessageBase, centerMessageEmptyTextOffset_69DF20))
		lastClearedText = copyText(&slot.text[0], emptyText)
		slot.expirationFrame = 0
		slot.reserved = 0
	}
	clientItemStorageNative.newestCenterMessageSlot_69DF1C = 0
	clear(centerMessageSources[:])
	return lastClearedText
}
