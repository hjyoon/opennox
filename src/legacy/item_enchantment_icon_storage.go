package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var itemEnchantmentIconLoad413420 = func(name *byte) unsafe.Pointer {
	return unsafe.Pointer(Nox_xxx_gLoadImg(alloc.GoString(name)).C())
}

func itemEnchantmentIconNativeHooks413420() itemEnchantmentIconHooks413420 {
	return itemEnchantmentIconHooks413420{
		loadLoaded:  func() uint32 { return memmap.Uint32(0x5D4594, 251624) },
		storeLoaded: func(v uint32) { *memmap.PtrUint32(0x5D4594, 251624) = v },
		loadName: func(i int) *byte {
			return (*byte)(*memmap.PtrPtr(0x587000, 27336+20*uintptr(i)))
		},
		loadImage: itemEnchantmentIconLoad413420,
		storeImage: func(i int, image unsafe.Pointer) {
			*memmap.PtrPtr(0x587000, 27340+20*uintptr(i)) = image
		},
		loadFlag: func(i int) byte { return memmap.Uint8(0x587000, 27332+20*uintptr(i)) },
		loadCachedImage: func(i int) unsafe.Pointer {
			return *memmap.PtrPtr(0x587000, 27340+20*uintptr(i))
		},
	}
}

var itemEnchantmentIconCall413420 = func(flag byte) unsafe.Pointer {
	return itemEnchantmentIcon413420(flag, itemEnchantmentIconNativeHooks413420())
}
