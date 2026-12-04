package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// MouseSparksDisabledOffset_69BAAC is relative to the original 0x5D4594 region.
const MouseSparksDisabledOffset_69BAAC = 816408

func SetMouseSparksDisabled_43E8C0(value int) {
	*memmap.PtrUint32(0x5D4594, MouseSparksDisabledOffset_69BAAC) = uint32(value)
}
func Sub_4A7A70(value int) { *memmap.PtrUint32(0x5D4594, 1308168) = uint32(value) }

var lastFlagStart unsafe.Pointer

func Set_dword_5d4594_1548532(value unsafe.Pointer) { lastFlagStart = value }
