package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type clientDisplayState struct {
	width, height     int32
	tileWidth         uint32
	tileStride        uint32
	tileHeight        uint32
	tileColumns       uint32
	tileRows          uint32
	edgeCount         uint32
	edgeImages        [64]unsafe.Pointer
	healthChangeAlloc unsafe.Pointer
	healthChangeHead  unsafe.Pointer
	healthChangeFont  unsafe.Pointer
}

var clientDisplayStorageNative, _ = alloc.New(clientDisplayState{})
