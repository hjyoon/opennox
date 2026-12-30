//go:build cgo && !server

package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func TestDrawablePredicateNativeWrapper(t *testing.T) {
	drawablePredicateNativeRun(t, []int{3}, func(_ int, index int, owner unsafe.Pointer) int32 {
		dr := (*client.Drawable)(owner)
		switch index {
		case 0:
			return int32(CanQueueBackWallDrawable_4756E0(dr))
		case 1:
			return int32(CanQueueFrontLayerDrawable_475740(dr))
		case 2:
			return int32(CanQueueOverlayDrawable_4757A0(dr))
		case 3:
			return int32(CanQueueWorldDrawable_4757D0(dr))
		default:
			panic("invalid original Drawable wrapper")
		}
	}, false)
	t.Log("Original Drawable wrappers:13460 contexts x3 placements x4 entries; whole64KiB readonly after every call")
}
