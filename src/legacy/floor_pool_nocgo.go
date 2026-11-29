//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func allocateFloorSubtileBatch(count uintptr) *tileListNativeNode411350 {
	return (*tileListNativeNode411350)(alloc.CallocC(count, unsafe.Sizeof(tileListNativeNode411350{})))
}
