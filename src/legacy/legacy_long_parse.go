package legacy

import "unsafe"

func legacyLongDigit[T formatCodeUnit](ch T) uint64 {
	if ch >= '0' && ch <= '9' {
		return uint64(ch - '0')
	}
	ch |= 'a' - 'A'
	if ch >= 'a' && ch <= 'z' {
		return uint64(ch-'a') + 10
	}
	return 36
}

type legacyLongPrefixes struct {
	binary, rejectBareHex bool
}

func scanLegacyLongWidth[T formatCodeUnit](text *T, base int, prefixes legacyLongPrefixes, bits uintptr) (int64, uintptr, bool) {
	unitAt := func(index uintptr) T {
		return *(*T)(unsafe.Add(unsafe.Pointer(text), index*unsafe.Sizeof(*text)))
	}
	var offset uintptr
	ch := unitAt(offset)
	for ch == ' ' || ch >= '\t' && ch <= '\r' {
		offset++
		ch = unitAt(offset)
	}
	negative := ch == '-'
	if ch == '+' || negative {
		offset++
		ch = unitAt(offset)
	}
	if ch == '0' {
		prefix := unitAt(offset+1) | ('a' - 'A')
		if (base == 0 || base == 16) && prefix == 'x' {
			if legacyLongDigit(unitAt(offset+2)) < 16 {
				base, offset = 16, offset+2
			} else if prefixes.rejectBareHex {
				return 0, 0, false
			}
		}
		if prefixes.binary && (base == 0 || base == 2) && prefix == 'b' && legacyLongDigit(unitAt(offset+2)) < 2 {
			base, offset = 2, offset+2
		}
		if base == 0 {
			base = 8
		}
	}
	if base == 0 {
		base = 10
	}
	firstDigit := offset
	positiveLimit := (uint64(1) << (bits - 1)) - 1
	limit := positiveLimit
	if negative {
		limit++
	}
	radix := uint64(base)
	cutoff, lastDigit := limit/radix, limit%radix
	var value uint64
	var overflow bool
	for {
		digit := legacyLongDigit(unitAt(offset))
		if digit >= radix {
			break
		}
		if value > cutoff || value == cutoff && digit > lastDigit {
			value = limit
			overflow = true
		} else {
			value = radix*value + digit
		}
		offset++
	}
	if offset == firstDigit {
		return 0, 0, false
	}
	if negative {
		return -int64(value), offset, overflow
	}
	return int64(value), offset, overflow
}
