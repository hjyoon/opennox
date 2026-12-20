//go:build cgo

package legacy

import (
	"runtime"
	"testing"
	"unsafe"
)

func TestMapgenPendingScriptIDs503B30PreserveNativeObjectFields(t *testing.T) {
	got := mapgenPendingFixture503B30()
	if got.scriptIDs != [3]int32{} {
		t.Fatalf("pending script IDs = %v, want three zeroes", got.scriptIDs)
	}
	if got.extents != [3]uint32{0x10203040, 0x50607080, 0x90a0b0c0} {
		t.Errorf("object extents changed: %x", got.extents)
	}
	if got.nextTeamMembersPE32 != [3]uint32{0x11223344, 0x55667788, 0x99aabbcc} {
		t.Errorf("team links changed: %x", got.nextTeamMembersPE32)
	}
	if got.next != [2]uintptr{got.addresses[1], got.addresses[2]} {
		t.Errorf("pending-list links changed: %x, addresses %x", got.next, got.addresses)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && runtime.GOOS != "windows" && got.addresses[0] <= 0xffffffff {
		t.Fatalf("fixture object address = %#x, want above 4 GiB on this 64-bit host", got.addresses[0])
	}
}

func TestMapgenPlaceCEntry503B30ForwardsValuesWithoutPE32Pointer(t *testing.T) {
	old := mapgenPlaceEntry503B30
	t.Cleanup(func() { mapgenPlaceEntry503B30 = old })
	var got mapgenWorldPoint
	mapgenPlaceEntry503B30 = func(x, y float32) bool {
		got = mapgenWorldPoint{x: x, y: y}
		return true
	}

	result := mapgenPlaceEntryFixture503B30(123.25, -456.5)
	if !result.result || result.nullResult {
		t.Fatalf("entry results = (%t, %t), want (true, false)", result.result, result.nullResult)
	}
	if want := (mapgenWorldPoint{x: 123.25, y: -456.5}); got != want {
		t.Fatalf("forwarded point = %+v, want %+v", got, want)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && runtime.GOOS != "windows" && result.address <= 0xffffffff {
		t.Fatalf("entry pointer = %#x, want above 4 GiB", result.address)
	}
}
