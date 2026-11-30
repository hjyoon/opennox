package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var itemEnchantmentTooltipLoad413480 = func(key *byte, source string, line int32) unsafe.Pointer {
	return unsafe.Pointer(loadLocalizedString(alloc.GoString(key), source))
}

func itemEnchantmentTooltipNativeHooks413480() itemEnchantmentTooltipHooks413480 {
	return itemEnchantmentTooltipHooks413480{
		loadFlag: func(i int) byte { return memmap.Uint8(0x587000, 27332+20*uintptr(i)) },
		loadKey: func(i int) *byte {
			return (*byte)(*memmap.PtrPtr(0x587000, 27344+20*uintptr(i)))
		},
		loadText: itemEnchantmentTooltipLoad413480,
	}
}

var itemEnchantmentTooltipCall413480 = func(flag byte) unsafe.Pointer {
	return itemEnchantmentTooltip413480(flag, itemEnchantmentTooltipNativeHooks413480())
}
