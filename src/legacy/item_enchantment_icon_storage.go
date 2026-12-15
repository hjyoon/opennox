package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	itemEnchantmentTableOffset_58DAC0      = 0x58DAC0 - 0x587000
	itemEnchantmentRecordCount             = 6
	itemEnchantmentRecordSize              = 0x14
	itemEnchantmentFlagField               = 0x04 // 0041345E compares the complete byte.
	itemEnchantmentIconNameField           = 0x08 // 0041342F reads the asset name pointer.
	itemEnchantmentIconHandleField         = 0x0C // 00413438 writes the cached image handle.
	itemEnchantmentTooltipKeyField         = 0x10 // 004134AC reads the localized string key.
	itemEnchantmentIconsReadyOffset_611C7C = 0x611C7C - 0x5D4594
)

func itemEnchantmentRecordOffset(row int) uintptr {
	return itemEnchantmentTableOffset_58DAC0 + uintptr(row)*itemEnchantmentRecordSize
}

func itemEnchantmentRecordFlag(row int) byte {
	return memmap.Uint8(0x587000, itemEnchantmentRecordOffset(row)+itemEnchantmentFlagField)
}

func itemEnchantmentIconHandleSlot(row int) *unsafe.Pointer {
	return memmap.PtrPtr(0x587000, itemEnchantmentRecordOffset(row)+itemEnchantmentIconHandleField)
}

var itemEnchantmentIconLoad413420 = func(name *byte) unsafe.Pointer {
	return unsafe.Pointer(Nox_xxx_gLoadImg(alloc.GoString(name)).C())
}

func itemEnchantmentIconNativeHooks413420() itemEnchantmentIconHooks413420 {
	return itemEnchantmentIconHooks413420{
		loadLoaded: func() uint32 { return memmap.Uint32(0x5D4594, itemEnchantmentIconsReadyOffset_611C7C) },
		storeLoaded: func(ready uint32) {
			*memmap.PtrUint32(0x5D4594, itemEnchantmentIconsReadyOffset_611C7C) = ready
		},
		loadName: func(row int) *byte {
			return (*byte)(*memmap.PtrPtr(0x587000, itemEnchantmentRecordOffset(row)+itemEnchantmentIconNameField))
		},
		loadImage: itemEnchantmentIconLoad413420,
		storeImage: func(row int, image unsafe.Pointer) {
			*itemEnchantmentIconHandleSlot(row) = image
		},
		loadFlag: itemEnchantmentRecordFlag,
		loadCachedImage: func(row int) unsafe.Pointer {
			return *itemEnchantmentIconHandleSlot(row)
		},
	}
}

var itemEnchantmentIconCall413420 = func(flag byte) unsafe.Pointer {
	return itemEnchantmentIcon413420(flag, itemEnchantmentIconNativeHooks413420())
}
