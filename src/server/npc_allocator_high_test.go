package server

import (
	"runtime"
	"testing"
	"unsafe"
)

func TestNPCNativeAllocatorPolicies(t *testing.T) {
	var ordinary, high serverNPCs
	ordinary.Init()
	high.InitHigh()
	t.Cleanup(ordinary.Free)
	t.Cleanup(high.Free)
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

func TestNPCBankResetReleasesOldAllocationAndClearsRecords(t *testing.T) {
	var bank serverNPCs
	bank.Init()
	t.Cleanup(bank.Free)
	first := bank.Allocate_49A300(17)
	active := bank.Allocate_49A300(17)
	first.InUse = 2
	first.MaterialColors[0] = 0x1000
	if bank.ByNetCode_49A340(17) != active {
		t.Fatal("lookup accepted a marker other than one")
	}
	originalFree := bank.freeNative
	released := false
	bank.freeNative = func() {
		released = true
		originalFree()
	}
	bank.Init()
	if !released {
		t.Fatal("reset leaked the previous NPC bank")
	}
	if bank.ByNetCode_49A340(17) != nil || bank.records_6FD9A0[0] != (NPC{}) {
		t.Fatal("reset retained the previous NPC data")
	}
	bank.Free()
	bank.Free()
	if bank.Allocate_49A300(17) != nil {
		t.Fatal("freed bank is still accessible")
	}
}
