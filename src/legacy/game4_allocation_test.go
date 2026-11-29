package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestGame4DefaultNativeAllocation(t *testing.T) {
	if game4SupportAllocationService != nil || game4SupportReleaseService != nil {
		t.Fatal("fixture allocation service is still installed")
	}
	if p := game4SupportAllocate(^uintptr(0), 2); p != nil {
		game4SupportReleaseMemory(p)
		t.Fatal("overflowing allocation returned an owner")
	}
	for _, size := range []uintptr{0, 4} {
		p := game4SupportAllocate(8, size)
		if p == nil {
			t.Fatalf("allocation of width %d returned no owner", size)
		}
		for _, value := range unsafe.Slice((*byte)(p), 8*size) {
			if value != 0 {
				t.Fatalf("allocation of width %d contained %#x", size, value)
			}
		}
		if !alloc.TryFreePtr(p) {
			game4SupportReleaseMemory(p)
			t.Fatalf("width %d did not register a native allocation", size)
		}
	}
}
