package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var pixelSpanAllocator, pixelSpanBuffer unsafe.Pointer

func Sub_49AEA0() {
	if pool := pixelSpanAllocator; pool != nil {
		alloc.AsClass(pool).Free()
		pixelSpanAllocator = nil
	}
	if pixels := pixelSpanBuffer; pixels != nil {
		alloc.FreeWithCRT(pixels)
		pixelSpanBuffer = nil
	}
}
