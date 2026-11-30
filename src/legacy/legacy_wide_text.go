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

// copyLegacyCString applies the legacy formatter's code-unit conversion to
// one string, with a terminator within the destination.
func copyLegacyCString[D, S formatCodeUnit](dst []D, src *S) {
	if len(dst) == 0 {
		return
	}
	limit := len(dst) - 1
	if src == nil {
		const nullText = "(null)"
		n := min(limit, len(nullText))
		for i := range n {
			dst[i] = D(nullText[i])
		}
		dst[n] = 0
		return
	}
	stride := unsafe.Sizeof(*src)
	var n int
	for n < limit {
		unit := *(*S)(unsafe.Add(unsafe.Pointer(src), uintptr(n)*stride))
		if unit == 0 {
			break
		}
		dst[n] = D(unit)
		n++
	}
	dst[n] = 0
}

func equalLegacyWide(a, b *uint16) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	for offset := uintptr(0); ; offset += 2 {
		left := *(*uint16)(unsafe.Add(unsafe.Pointer(a), offset))
		right := *(*uint16)(unsafe.Add(unsafe.Pointer(b), offset))
		if left != right {
			return false
		}
		if left == 0 {
			return true
		}
	}
}

var wideStringTokenNext *uint16

func nextLegacyWideToken(text, delimiters *uint16) *uint16 {
	if text == nil {
		text = wideStringTokenNext
	}
	if text == nil {
		return nil
	}
	advance := func(p *uint16) *uint16 { return (*uint16)(unsafe.Add(unsafe.Pointer(p), 2)) }
	isDelimiter := func(unit uint16) bool {
		for p := delimiters; *p != 0; p = advance(p) {
			if *p == unit {
				return true
			}
		}
		return false
	}
	for *text != 0 && isDelimiter(*text) {
		text = advance(text)
	}
	if *text == 0 {
		wideStringTokenNext = nil
		return nil
	}
	for p := text; ; p = advance(p) {
		if *p == 0 {
			wideStringTokenNext = p
			return text
		}
		if isDelimiter(*p) {
			*p = 0
			wideStringTokenNext = advance(p)
			return text
		}
	}
}
