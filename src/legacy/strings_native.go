package legacy

import (
	"bytes"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func StrLenBytes(s []byte) int {
	i := bytes.IndexByte(s, 0)
	if i < 0 {
		return len(s)
	}
	return i
}

func StrCopyP(dst unsafe.Pointer, max int, src string) int {
	return StrCopyBytes(unsafe.Slice((*byte)(dst), max), src)
}

func StrCopyBytes(dst []byte, src string) int {
	n := copy(dst[:len(dst)-1], src)
	dst[n] = 0
	return n
}

func StrNCopyBytes(dst []byte, src string) int {
	n := copy(dst, src)
	if n < len(dst) {
		dst[n] = 0
	}
	return n
}

func WStrLenBytes(s []byte) int {
	if s == nil {
		return 0
	}
	n := 0
	for len(s) >= 2 && s[0] != 0 && s[1] != 0 {
		s = s[2:]
		n++
	}
	return n
}

func WStrCopyBytes(p []byte, src string) int {
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(&p[0])), len(p)/2)
	val := utf16.Encode([]rune(src))
	n := copy(dst, val)
	if n < len(dst) {
		dst[n] = 0
	}
	return n
}

func WStrCopySlice(dst []uint16, src string) int {
	val := utf16.Encode([]rune(src))
	n := copy(dst, val)
	if n < len(dst) {
		dst[n] = 0
	}
	return n
}

func GoStringP(s unsafe.Pointer) string {
	return alloc.GoString((*byte)(s))
}

func equalCStrings(first, second unsafe.Pointer) bool {
	for offset := uintptr(0); ; offset++ {
		a := *(*byte)(unsafe.Add(first, offset))
		b := *(*byte)(unsafe.Add(second, offset))
		if a != b {
			return false
		}
		if a == 0 {
			return true
		}
	}
}

func GoStringNP(s unsafe.Pointer, n int) string {
	b := unsafe.Slice((*byte)(s), n)
	i := bytes.IndexByte(b, 0)
	if i < 0 {
		return string(b)
	}
	return string(b[:i])
}

func GoStringS(s []byte) string {
	return string(s[:StrLenBytes(s)])
}

func GoWStringP(s unsafe.Pointer) string {
	p := (*uint16)(s)
	return GoWStringSlice(unsafe.Slice(p, alloc.StrLen(p)))
}

func GoWStringSlice(arr []uint16) string {
	return string(utf16.Decode(arr))
}

func GoWStringBytes(arr []byte) string {
	n := WStrLenBytes(arr)
	if n == 0 {
		return ""
	}
	warr := unsafe.Slice((*uint16)(unsafe.Pointer(&arr[0])), n)
	return GoWStringSlice(warr)
}

func CWLen(s string) int {
	return len(utf16.Encode([]rune(s)))
}

func legacyWideStringLength(text *uint16) uintptr {
	for i := uintptr(0); ; i++ {
		if *(*uint16)(unsafe.Add(unsafe.Pointer(text), i*2)) == 0 {
			return i
		}
	}
}

func isLegacyTokenSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	default:
		return false
	}
}
