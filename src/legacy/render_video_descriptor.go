package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

var renderVideoDescriptorToken byte
var renderVideoDescriptorIdentity = unsafe.Pointer(&renderVideoDescriptorToken)

func Get_sub_47FCE0() unsafe.Pointer { return renderVideoDescriptorIdentity }

func registerVideoDescriptor(descriptor *uint32) int32 {
	fields := unsafe.Slice(descriptor, 27)
	key := [4]uint32{fields[3], fields[2], fields[21], fields[26]}
	count := int32(legacyAddressableWords.dword_5d4594_3804684)
	for i := range count {
		if *memmap.PtrT[[4]uint32](0x973F18, uintptr(6088+16*i)) == key {
			return 1
		}
	}
	*memmap.PtrT[[4]uint32](0x973F18, uintptr(6088+16*count)) = key
	legacyAddressableWords.dword_5d4594_3804684++
	return 1
}
