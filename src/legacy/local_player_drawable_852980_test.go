//go:build !server

package legacy

import (
	"image"
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestLocalPlayerDrawableUsesNativePointer_852980(t *testing.T) {
	playerSlot := memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980)
	oldPlayer := *playerSlot
	t.Cleanup(func() { *playerSlot = oldPlayer })

	*playerSlot = nil
	if got := localPlayerDrawable_852980(); got != nil {
		t.Fatalf("empty player slot returned %p", got)
	}

	player := &client.Drawable{WorldPosition: image.Pt(100, 100)}
	var pin runtime.Pinner
	pin.Pin(player)
	defer pin.Unpin()
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(player)) <= math.MaxUint32 {
		t.Fatalf("drawable pointer = %p, want native address above 4 GiB", player)
	}

	*playerSlot = unsafe.Pointer(player)
	if got := localPlayerDrawable_852980(); got != player {
		t.Fatalf("player slot returned %p, want %p", got, player)
	}
	runtime.KeepAlive(player)
}
