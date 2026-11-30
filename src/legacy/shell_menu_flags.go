package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func Sub_43E8C0(value int) { *memmap.PtrUint32(0x5D4594, 816408) = uint32(value) }
func Sub_4A7A70(value int) { *memmap.PtrUint32(0x5D4594, 1308168) = uint32(value) }

var lastFlagStart unsafe.Pointer

func Set_dword_5d4594_1548532(value unsafe.Pointer) { lastFlagStart = value }
