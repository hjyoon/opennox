package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestFriendListNative495980(t *testing.T) {
	handles.InitHigh()
	defer handles.Release()

	if got := InitClientFriendList_495980(); got == 0 {
		t.Fatal("friend-list allocation failed")
	}
	defer FreeClientFriendList_4959D0()

	if head := unsafe.Pointer(clientFriendHead_6FA42C); head != nil {
		t.Fatalf("initial head = %p, want nil", head)
	}
	if got := ClientFriendListed_495A80(0x1234); got != 0 {
		t.Fatalf("empty lookup = %d, want 0", got)
	}

	first := AddClientFriend_4959F0(0x1234)
	if first == nil {
		t.Fatal("first friend allocation failed")
	}
	if head := unsafe.Pointer(clientFriendHead_6FA42C); head != first {
		t.Fatalf("first head = %p, want full native pointer %p", head, first)
	}
	if got := ClientFriendListed_495A80(0x1234); got != 1 {
		t.Fatalf("first lookup = %d, want 1", got)
	}

	second := AddClientFriend_4959F0(0x5678)
	if second == nil {
		t.Fatal("second friend allocation failed")
	}
	if head := unsafe.Pointer(clientFriendHead_6FA42C); head != second {
		t.Fatalf("second head = %p, want full native pointer %p", head, second)
	}
	if got := ClientFriendListed_495A80(0x1234); got != 1 {
		t.Fatalf("tail lookup = %d, want 1", got)
	}

	RemoveClientFriend_495A20(0xffff)
	if head := unsafe.Pointer(clientFriendHead_6FA42C); head != second {
		t.Fatalf("missing removal changed head to %p, want %p", head, second)
	}
	RemoveClientFriend_495A20(0x5678)
	if head := unsafe.Pointer(clientFriendHead_6FA42C); head != first {
		t.Fatalf("head removal produced %p, want %p", head, first)
	}
	if got := ClientFriendListed_495A80(0x5678); got != 0 {
		t.Fatalf("removed lookup = %d, want 0", got)
	}

	duplicate := AddClientFriend_4959F0(0x1234)
	if duplicate == nil {
		t.Fatal("duplicate friend allocation failed")
	}
	RemoveClientFriend_495A20(0x1234)
	if got := ClientFriendListed_495A80(0x1234); got != 1 {
		t.Fatalf("one duplicate removal lookup = %d, want 1", got)
	}
	RemoveClientFriend_495A20(0x1234)
	if got := ClientFriendListed_495A80(0x1234); got != 0 {
		t.Fatalf("two duplicate removals lookup = %d, want 0", got)
	}

	if node := AddClientFriend_4959F0(0x7ffe); node == nil {
		t.Fatal("pre-reset friend allocation failed")
	}
	ResetClientFriendList_4959B0()
	if head := unsafe.Pointer(clientFriendHead_6FA42C); head != nil {
		t.Fatalf("reset head = %p, want nil", head)
	}
	if got := ClientFriendListed_495A80(0x7ffe); got != 0 {
		t.Fatalf("reset lookup = %d, want 0", got)
	}
}
