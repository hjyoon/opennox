package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var itemEnchantmentTooltipLoad413480 = func(key *byte, source string, line int32) unsafe.Pointer {
	return unsafe.Pointer(loadOriginalLocalizedString_40F1D0(alloc.GoString(key), source))
}

func itemEnchantmentTooltipNativeHooks413480() itemEnchantmentTooltipHooks413480 {
	return itemEnchantmentTooltipHooks413480{
		loadFlag: itemEnchantmentRecordFlag,
		loadKey: func(row int) *byte {
			return (*byte)(*memmap.PtrPtr(0x587000, itemEnchantmentRecordOffset(row)+itemEnchantmentTooltipKeyField))
		},
		loadText: itemEnchantmentTooltipLoad413480,
	}
}

var itemEnchantmentTooltipCall413480 = func(flag byte) unsafe.Pointer {
	return itemEnchantmentTooltip413480(flag, itemEnchantmentTooltipNativeHooks413480())
}
