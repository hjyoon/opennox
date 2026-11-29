package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_itoa
func nox_itoa(val C.int, s *C.char, radix_cgo int32) *C.char {
	radix := int(radix_cgo)
	str := strconv.FormatInt(int64(val), radix)
	buf := unsafe.Slice((*byte)(unsafe.Pointer(s)), len(str)+1)
	i := copy(buf, str)
	buf[i] = 0
	return s
}

var (
	_ [C.sizeof_noxSYSTEMTIME - unsafe.Sizeof(server.SystemTime{})]struct{}
	_ [unsafe.Sizeof(server.SystemTime{}) - C.sizeof_noxSYSTEMTIME]struct{}
)

//export noxGetLocalTime
func noxGetLocalTime(p *C.noxSYSTEMTIME) {
	*(*server.SystemTime)(unsafe.Pointer(p)) = systemLocalTime()
}
