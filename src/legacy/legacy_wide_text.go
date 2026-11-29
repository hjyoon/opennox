package legacy

import "unsafe"

func copyLegacyWide(dst, src *uint16) {
	for i := uintptr(0); ; i++ {
		word := *(*uint16)(unsafe.Add(unsafe.Pointer(src), 2*i))
		*(*uint16)(unsafe.Add(unsafe.Pointer(dst), 2*i)) = word
		if word == 0 {
			return
		}
	}
}

func appendLegacyWide(dst, src *uint16) {
	if src != nil {
		end := (*uint16)(unsafe.Add(unsafe.Pointer(dst), 2*legacyWideStringLength(dst)))
		copyLegacyWide(end, src)
	}
}

func formatWideStringArgs(out []uint16, format, first, second *uint16) {
	if len(out) == 0 {
		return
	}
	values := [...]formatValue{{text: unsafe.Pointer(first)}, {text: unsafe.Pointer(second)}}
	formatWithArgs(&out[0], uintptr(len(out)-1), format, formatArguments{values: values[:]})
	out[len(out)-1] = 0
}
