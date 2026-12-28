//go:build cgo

package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerProtectionRecordOwnership56F280(t *testing.T) {
	s := server.New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	oldServer, oldState := GetServer, playerProtectionState
	count := playerProtectionCount()
	oldCount := *count
	GetServer = func() Server { return &chatLegacyServer528AC0{srv: s} }
	playerProtectionState.head, playerProtectionState.tail = nil, nil
	playerProtectionState.key, playerProtectionState.checksum = 0xff000005, 0
	*count = 0
	t.Cleanup(func() {
		ClearPlayerProtectionRecords_56F3B0()
		GetServer, playerProtectionState = oldServer, oldState
		*count = oldCount
	})

	const token = minimumPlayerProtectionToken
	key := playerProtectionState.key
	if createPlayerProtectionRecord(token, 27) != 1 {
		t.Fatal("cannot allocate native record")
	}
	owned := findPlayerProtectionRecord_56F590(token)
	if owned == nil || cfixture.ProtectionRecordC(token) != unsafe.Pointer(owned) {
		t.Fatal("C lookup did not return the native record address")
	}
	if owned.token != token^key || owned.value != 27^key || playerProtectionState.checksum != token^27 {
		t.Fatalf("encoded words = %#x, %#x, global checksum = %#x", owned.token, owned.value, playerProtectionState.checksum)
	}
	foreign := cfixture.InstallProtectionRecordC((token+1)^key, 31^key)
	if foreign == nil || cfixture.ProtectionRecordC(token+1) != foreign || *count != 2 {
		t.Fatal("C insertion did not add the foreign record")
	}
	head, tail := playerProtectionState.head, playerProtectionState.tail
	if unsafe.Pointer(head) != foreign || tail != owned || head.next != tail || tail.prev != head {
		t.Fatal("mixed-owner list links differ from the original insertion order")
	}
	if result, retainedToken := cfixture.RemoveProtectionRecordC(token); result != 1 || retainedToken != 0 {
		t.Fatalf("C removal returned (%d, %#x)", result, retainedToken)
	}
	if cfixture.ProtectionRecordC(token) != nil || alloc.TryFreePtr(unsafe.Pointer(owned)) {
		t.Fatal("removed native record is still present")
	}
	if *count != 1 || playerProtectionState.head != playerProtectionState.tail || playerProtectionState.head.next != nil {
		t.Fatal("removal left stale links")
	}
	ClearPlayerProtectionRecords_56F3B0()
	if *count != 0 || playerProtectionState.head != nil || playerProtectionState.tail != nil ||
		playerProtectionState.checksum != 0 || playerProtectionState.key != 0 || alloc.TryFreePtr(foreign) {
		t.Fatal("clear did not release the foreign owner and reset the list")
	}
	if result, retainedToken := cfixture.RemoveProtectionRecordC(token); result != 0 || retainedToken != token {
		t.Fatalf("missing token removal returned (%d, %#x)", result, retainedToken)
	}
}
