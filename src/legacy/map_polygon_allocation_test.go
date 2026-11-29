package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapPolygonAngleRemapAllocation(t *testing.T) {
	old := mapAngleRemapHead
	mapAngleRemapHead = nil
	t.Cleanup(func() {
		clearMapAngleRemaps()
		mapAngleRemapHead = old
	})
	first := addMapAngleRemap(3, 17)
	second := addMapAngleRemap(5, 31)
	if first == nil || second == nil || first.next != nil || second.next != first {
		t.Fatal("angle remaps do not retain native link order")
	}
	if raw := (*[2]uint32)(unsafe.Pointer(second)); *raw != [2]uint32{5, 31} {
		t.Fatalf("public remap words %v", *raw)
	}
	if removed := clearMapAngleRemaps(); removed != second || mapAngleRemapHead != nil {
		t.Fatal("clear did not return the old head and reset ownership")
	}
	if alloc.TryFreePtr(unsafe.Pointer(first)) || alloc.TryFreePtr(unsafe.Pointer(second)) {
		t.Fatal("remap storage survived clear")
	}
}
