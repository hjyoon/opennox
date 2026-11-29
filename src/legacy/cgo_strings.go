package legacy

/*
#include <stddef.h>
#include <stdlib.h>
#include "nox_wchar.h"
*/
import "C"
import (
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type wchar2_t = C.wchar2_t

func StrFree[T comparable](s *T) {
	ptr := unsafe.Pointer(s)
	if !alloc.TryFreePtr(ptr) {
		C.free(ptr)
	}
}

func CStringArray(arr []string) []*C.char {
	out := make([]*C.char, 0, len(arr)+1)
	for _, arg := range arr {
		out = append(out, CString(arg))
	}
	out = append(out, nil)
	return out[:len(arr):len(arr)]
}

func StrCopy(dst *C.char, max int, src string) int {
	d := unsafe.Slice((*byte)(unsafe.Pointer(dst)), max)
	return StrCopyBytes(d, src)
}

func StrNCopy(dst *C.char, max int, src string) int {
	d := unsafe.Slice((*byte)(unsafe.Pointer(dst)), max)
	return StrNCopyBytes(d, src)
}

func WStrCopy(p *wchar2_t, max int, src string) int {
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(p)), max)
	return WStrCopySlice(dst, src)
}

func GoString(s *C.char) string {
	return C.GoString(s)
}

func GoStringN(s *C.char, n int) string {
	return GoStringNP(unsafe.Pointer(s), n)
}

func GoWString(s *wchar2_t) string {
	return GoWStringP(unsafe.Pointer(s))
}

func GoWStringN(s *wchar2_t, max int) string {
	n := alloc.StrLenN(s, max)
	if n == 0 {
		return ""
	}
	arr := unsafe.Slice((*uint16)(unsafe.Pointer(s)), n)
	return GoWStringSlice(arr)
}

func CWString(s string) (*wchar2_t, func()) {
	buf := utf16.Encode([]rune(s))
	ptr, free := alloc.Calloc(len(buf)+1, 2)
	copy(unsafe.Slice((*uint16)(ptr), len(buf)), buf)
	return (*wchar2_t)(ptr), free
}

func CWStringCopyTo(dst *wchar2_t, dstSz int, src string) {
	str := unsafe.Slice((*uint16)(unsafe.Pointer(dst)), dstSz)
	if len(src) == 0 {
		str[0] = 0
		return
	}
	n := copy(str[:len(str)-1], utf16.Encode([]rune(src)))
	str[n] = 0
}

func GoWStrSlice(arr **C.wchar2_t) []string {
	n := alloc.ZeroTermLen(arr)
	return GoWStrSliceN(arr, n)
}

func GoWStrSliceN(arr **C.wchar2_t, n int) []string {
	if n == 0 {
		return nil
	}
	out := make([]string, 0, n)
	for _, c := range unsafe.Slice(arr, n) {
		out = append(out, GoWString(c))
	}
	return out
}

func CWStrSlice(arr []string) ([]*wchar2_t, func()) {
	out, freeList := alloc.Make([]*wchar2_t{}, len(arr)+1)
	out = out[:len(out)-1]
	for i, s := range arr {
		out[i], _ = CWString(s)
	}
	return out, func() {
		for _, p := range out {
			StrFree(p)
		}
		freeList()
	}
}
