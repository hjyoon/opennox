package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func Sub_445450() { resetCenterMessages445450(memmap.PtrOff, copyCenterMessage) }

func copyCenterMessage(dst, src *uint16) *uint16 {
	copyLegacyWide(dst, src)
	return dst
}

func resetCenterMessages445450(memory func(uintptr, uintptr) unsafe.Pointer, copyText func(*uint16, *uint16) *uint16) *uint16 {
	const base = 0x5D4594
	var result *uint16
	for i := uintptr(0); i < 3; i++ {
		dst := (*uint16)(memory(base, 823804+644*i))
		src := (*uint16)(memory(base, 825740))
		result = copyText(dst, src)
		*(*uint32)(memory(base, 824440+644*i)) = 0
		*(*byte)(memory(base, 824444+644*i)) = 0
	}
	clientItemStorageNative.centerMessageIndex = 0
	return result
}
