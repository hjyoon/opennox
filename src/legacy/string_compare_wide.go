package legacy

import "unsafe"

func compareLegacyStringWide(left, right *uint16) int32 {
	for offset := uintptr(0); ; offset += 2 {
		a := *(*uint16)(unsafe.Add(unsafe.Pointer(left), offset))
		b := *(*uint16)(unsafe.Add(unsafe.Pointer(right), offset))
		if a != b {
			diff := int32(foldLegacyStringWide(a)) - int32(foldLegacyStringWide(b))
			if diff != 0 {
				return diff
			}
		}
		if a == 0 {
			return 0
		}
	}
}
