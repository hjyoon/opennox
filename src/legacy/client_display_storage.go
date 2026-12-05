package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type clientDisplayState struct {
	width, height                 int32
	floorBufferPixelWidth_973CA4  uint32
	floorBufferByteStride_973CA8  uint32
	floorBufferPixelHeight_973CAC uint32
	floorBufferCellColumns_973CB0 uint32
	floorBufferCellRows_973CB4    uint32
	edgeCount                     uint32
	edgeImages                    [64]unsafe.Pointer
	healthChangeAlloc             unsafe.Pointer // PE32 007122A0. Floating health change pool.
	healthChangeHead              unsafe.Pointer // PE32 007122A4. Newest change inserted at 0049A697.
	healthChangeFont              unsafe.Pointer // PE32 007122A8. Numbers font.
}

var clientDisplayStorageNative, _ = alloc.New(clientDisplayState{})
