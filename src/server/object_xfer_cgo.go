//go:build cgo

package server

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

func callForeignObjectXfer(addr unsafe.Pointer, obj *Object, context unsafe.Pointer) int32 {
	return int32(ccall.CallIntPtr2(addr, obj.CObj(), context))
}
