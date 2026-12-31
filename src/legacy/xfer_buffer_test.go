package legacy

import (
	"bytes"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestIncomingTransferCopyAndPublish446520(t *testing.T) {
	for slot := range 2 {
		offset := 4 * uintptr(slot)
		length := memmap.PtrUint32(incomingTransferBase, incomingTransferLengthOffset_69E054+offset)
		ready := memmap.PtrUint32(incomingTransferBase, incomingTransferReadyOffset_69E064+offset)
		ptr := incomingTransferPointerSlot(slot)
		oldPtr, oldLen, oldReady := *ptr, *length, *ready
		*ptr, *length, *ready = nil, 0, 0
		t.Cleanup(func() {
			ReleaseIncomingTransferBuffer_446580(slot)
			*ptr, *length, *ready = oldPtr, oldLen, oldReady
		})
	}
	for slot := range 2 {
		offset := 4 * uintptr(slot)
		for _, n := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 127, 128, 129, 255} {
			want := make([]byte, n)
			for i := range want {
				want[i] = byte(i)
			}
			data := bytes.Clone(want)
			StoreIncomingTransferBuffer_446520(slot, data)
			clear(data)
			wantReady := uint32(0)
			if n != 0 {
				wantReady = 1
			}
			ready := memmap.Uint32(incomingTransferBase, incomingTransferReadyOffset_69E064+offset)
			if ready != wantReady || (IncomingTransferBuffer_69E05C(slot) == nil) != (n == 0) ||
				!bytes.Equal(incomingTransferPayload_4464F0(slot), want) ||
				IncomingTransferBuffer_69E05C(1-slot) != nil {
				t.Fatalf("copy failed for slot %d, length %d, ready %d", slot, n, ready)
			}
			ReleaseIncomingTransferBuffer_446580(slot)
		}
	}
}
