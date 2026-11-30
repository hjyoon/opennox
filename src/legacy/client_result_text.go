package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func setClientResultText(text *uint16, style int32) *uint16 {
	buffer := memmap.PtrT[[264]uint16](0x5D4594, 811376)[:]
	n := 0
	if text != nil {
		for n < len(buffer)-1 {
			unit := *(*uint16)(unsafe.Add(unsafe.Pointer(text), 2*n))
			if unit == 0 {
				break
			}
			buffer[n] = unit
			n++
		}
	}
	buffer[n] = 0
	*memmap.PtrInt32(0x5D4594, 811060) = style
	return &buffer[0]
}
