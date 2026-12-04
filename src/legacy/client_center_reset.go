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
	const base = 0x5D4594
	const (
		centerMessageTextOffset_69D790            = 0x69D790 - base
		centerMessageExpirationFrameOffset_69DA0C = 0x69DA0C - base
		centerMessageTrailingByteOffset_69DA10    = 0x69DA10 - base
		centerMessageEmptyTextOffset_69DF20       = 0x69DF20 - base
		centerMessageStride                       = 0x284
	)
	var result *uint16
	for slot := uintptr(0); slot < 3; slot++ {
		offset := centerMessageStride * slot
		dst := (*uint16)(memory(base, centerMessageTextOffset_69D790+offset))
		src := (*uint16)(memory(base, centerMessageEmptyTextOffset_69DF20))
		result = copyText(dst, src)
		*(*uint32)(memory(base, centerMessageExpirationFrameOffset_69DA0C+offset)) = 0
		*(*byte)(memory(base, centerMessageTrailingByteOffset_69DA10+offset)) = 0
	}
	clientItemStorageNative.centerMessageIndex = 0
	return result
}
