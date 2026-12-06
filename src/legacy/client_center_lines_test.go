package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestCenterMessageUsesTheSampledFrameForExpiration(t *testing.T) {
	const expires = 19
	slots := [centerMessageSlotCount]centerMessageSlot{{
		text:            [centerMessageTextCapacity]uint16{'A'},
		expirationFrame: expires,
	}}
	previous := clientItemStorageNative.newestCenterMessageSlot_69DF1C
	clientItemStorageNative.newestCenterMessageSlot_69DF1C = 0
	t.Cleanup(func() { clientItemStorageNative.newestCenterMessageSlot_69DF1C = previous })

	frame := uint32(expires)
	draws := 0
	result := drawClientMessageLinesWith(centerLineRenderServices{
		viewport: func() (int32, int32) { return 480, 0 },
		frame: func() uint32 {
			sample := frame
			frame++
			return sample
		},
		color: func(uint32) {},
		memory: func(base, offset uintptr) unsafe.Pointer {
			if base == centerMessageBase {
				return unsafe.Pointer(&slots[(offset-centerMessageSlotsOffset_69D790)/centerMessageSlotSize])
			}
			return memmap.PtrOff(base, offset)
		},
		width:      func(*uint16) int32 { return 8 },
		draw:       func(*uint16, int32, int32) { draws++ },
		fontHeight: func() int32 { return 12 },
	})
	if draws != 5 || result != expires+1 || frame != expires+2 {
		t.Fatalf("draw calls = %d, result = %d, next frame = %d, want 5, %d, %d", draws, result, frame, expires+1, expires+2)
	}
}
