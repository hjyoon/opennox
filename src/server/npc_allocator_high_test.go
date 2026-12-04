package server

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestNPCNativeAllocatorPolicies(t *testing.T) {
	var ordinary, high serverNPCs
	ordinary.Init()
	high.InitHigh()
	t.Cleanup(func() {
		alloc.FreeSlice(ordinary.records)
		alloc.FreeSlice(high.records)
		ordinary.records, high.records = nil, nil
	})
	if ordinary.highAddresses || !high.highAddresses {
		t.Fatal("NPC allocation policy crossed owner boundaries")
	}
	a, b := ordinary.Allocate_49A300(19), high.Allocate_49A300(37)
	if a == nil || b == nil || a == b {
		t.Fatal("NPC owners did not allocate distinct records")
	}
	requireExplicitHighServerPointer(t, unsafe.Pointer(b))
	a.MaterialColors[0], b.MaterialColors[0] = 17, 29
	runtime.GC()
	if ordinary.ByNetCode_49A340(19) != a || high.ByNetCode_49A340(37) != b || a.MaterialColors[0] != 17 || b.MaterialColors[0] != 29 {
		t.Fatal("NPC owner lookup or storage changed across GC")
	}
	b.InUse = 0
	reused := high.Allocate_49A300(41)
	if reused != b || reused.InUse != 1 || reused.NetCode != 41 || reused.MaterialColors != [6]uint32{} || a.MaterialColors[0] != 17 {
		t.Fatal("NPC reuse failed to clear its record or modified another owner")
	}
	if high.ByNetCode_49A340(37) != nil || high.ByNetCode_49A340(41) != b || ordinary.ByNetCode_49A340(19) != a {
		t.Fatal("NPC owner lookup retained the previous record identity")
	}
}
