//go:build cgo

package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

func callForeignDuration(phase string, callback unsafe.Pointer, record *server.DurSpell) int32 {
	traceCDurationCall(phase, callback, record)
	return int32(ccall.CallIntPtr(callback, record.C()))
}

func callForeignDurationDestroy(callback unsafe.Pointer, record *server.DurSpell) {
	traceCDurationCall("destroy", callback, record)
	ccall.CallVoidPtr(callback, record.C())
}
