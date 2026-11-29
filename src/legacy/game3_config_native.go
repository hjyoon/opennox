package legacy

/*
#include "cgo_const.h"
#include <stdlib.h>
#include <string.h>
#include <wctype.h>
#include "compat.h"
#include "GAME3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_4A7A80
func sub_4A7A80(s *C.nox_cgo_const_char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[0]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7AC0
func sub_4A7AC0(s *C.nox_cgo_const_char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[1]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7B00
func sub_4A7B00(s *C.nox_cgo_const_char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[2]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7B40
func sub_4A7B40(s *C.char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[3]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7BA0
func sub_4A7BA0(s *C.char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[4]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7BC0
func sub_4A7BC0(s *C.nox_cgo_const_char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[5]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7C00
func sub_4A7C00(s *C.nox_cgo_const_char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[6]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7C40
func sub_4A7C40(s *C.char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[7]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7C60
func sub_4A7C60(s *C.char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[8]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7CE0
func sub_4A7CE0(s *C.char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[9]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7D00
func sub_4A7D00(s *C.nox_cgo_const_char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[10]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7D50
func sub_4A7D50(s *C.char) C.int {
	return C.int(game3ConfigCallbacks[game3ConfigIDs[11]]((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7A60
func sub_4A7A60(v C.int) C.int { Sub_4A7A60(int(v)); return v }

//export sub_4A7A70
func sub_4A7A70(v C.int) C.int { *memmap.PtrUint32(0x5D4594, 1308168) = uint32(v); return v }

//export sub_4A7EF0
func sub_4A7EF0() *C.char { return (*C.char)(memmap.PtrOff(0x5D4594, 1308732)) }

//export sub_4A6B50
func sub_4A6B50(p *C.wchar2_t) C.int {
	// Valid NUL-terminated caller memory is required, as before. A Go scratch
	// slice additionally avoids the old 26-word local overflow for long names.
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), 2*n)) != 0 {
		n++
	}
	s := unsafe.Slice((*uint16)(unsafe.Pointer(p)), n+1)
	space := func(v uint16) bool { return C.iswspace(C.wint_t(v)) != 0 }
	first := 0
	for first < n && space(s[first]) {
		first++
	}
	if first == n {
		return 0
	}
	switch s[first] {
	case '*', '?', '<', '>', '\\', '/', ':', '"', '|':
		s[first] = '-'
	}
	tmp := append([]uint16(nil), s[first:n]...)
	copy(s, tmp)
	s[len(tmp)] = 0
	last := len(tmp) - 1
	for last >= 0 && space(tmp[last]) {
		last--
	}
	s[last+1] = 0
	return 1
}
