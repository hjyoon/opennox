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
	const centerMessageEmptyTextOffset_69DF20 = 0x69DF20 - centerMessageBase
	var result *uint16
	for slot := uintptr(0); slot < centerMessageCount; slot++ {
		offset := centerMessageStride * slot
		dst := (*uint16)(memory(centerMessageBase, centerMessageTextOffset_69D790+offset))
		src := (*uint16)(memory(centerMessageBase, centerMessageEmptyTextOffset_69DF20))
		result = copyText(dst, src)
		*(*uint32)(memory(centerMessageBase, centerMessageExpirationFrameOffset_69DA0C+offset)) = 0
		*(*byte)(memory(centerMessageBase, centerMessageTrailingByteOffset_69DA10+offset)) = 0
	}
	clientItemStorageNative.centerMessageIndex = 0
	clear(centerMessageSources[:])
	return result
}
