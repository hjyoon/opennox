package legacy

import (
	"bytes"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestWOLReconnectSkipsSavedAddressWithoutSession(t *testing.T) {
	owner := memmap.PtrPtr(0x5D4594, wolSessionRecordPointerOffset_656EB0)
	scratch := memmap.Slice(0x85B3FC, wolReconnectScratchOffset_85DC40-1)[:wolReconnectScratchSize+2]
	oldOwner, oldIndex := *owner, worldWordStorage.wolSelectedLoginRecordIndex_595A8C
	oldScratch := bytes.Clone(scratch)
	t.Cleanup(func() {
		*owner = oldOwner
		worldWordStorage.wolSelectedLoginRecordIndex_595A8C = oldIndex
		copy(scratch, oldScratch)
	})

	*owner = nil
	for _, test := range []struct {
		index uint32
		want  int32
	}{
		{wolNoSavedLoginRecord, 0},
		{128, 1},
		{0x05000000, 1}, // The saved address is unmapped, and GAME.EXE never reads it.
	} {
		worldWordStorage.wolSelectedLoginRecordIndex_595A8C = test.index
		copy(scratch, bytes.Repeat([]byte{0xa5}, len(scratch)))
		if got := restoreWOLSessionRecord_41FDE0(); got != test.want {
			t.Fatalf("index %#x: got %d, want %d", test.index, got, test.want)
		}
		if scratch[0] != 0xa5 || scratch[len(scratch)-1] != 0xa5 ||
			!bytes.Equal(scratch[1:len(scratch)-1], make([]byte, wolReconnectScratchSize)) {
			t.Fatalf("index %#x: scratch clear exceeds the PE32 range", test.index)
		}
	}
}
