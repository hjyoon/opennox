package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	pixelSpanAllocator unsafe.Pointer // PE32 007122E8. Allocation class released at 0049AEAA.
	pixelSpanBuffer    unsafe.Pointer // PE32 007122EC. Pixel buffer released at 0049AEC6.
)

func FreeClientPixelSpans_49AEA0() {
	if pool := pixelSpanAllocator; pool != nil {
		alloc.AsClass(pool).Free()
		pixelSpanAllocator = nil
	}
	if pixels := pixelSpanBuffer; pixels != nil {
		alloc.FreeWithCRT(pixels)
		pixelSpanBuffer = nil
	}
}
