package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	incomingTransferBase                 = 0x5D4594
	incomingTransferLengthOffset_69E054  = 0x69E054 - incomingTransferBase
	incomingTransferPointerOffset_69E05C = 0x69E05C - incomingTransferBase
	incomingTransferReadyOffset_69E064   = 0x69E064 - incomingTransferBase
	incomingTransferSlotCount            = 2
	ClientMOTDTransferSlot               = 1 // GAME.EXE 0040AFC1 (PE32 0x0AFC1).
)

func incomingTransferPointerSlot(index int) *unsafe.Pointer {
	if uint(index) >= incomingTransferSlotCount {
		return nil
	}
	// PtrPtr keeps a single native pointer for this four-byte PE32 slot.
	return memmap.PtrPtr(incomingTransferBase, incomingTransferPointerOffset_69E05C+4*uintptr(index))
}

func SetIncomingTransferBufferPointer_69E05C(index int, payload unsafe.Pointer) {
	if slot := incomingTransferPointerSlot(index); slot != nil {
		*slot = payload
	}
}

func IncomingTransferBuffer_69E05C(index int) unsafe.Pointer {
	if slot := incomingTransferPointerSlot(index); slot != nil {
		return *slot
	}
	return nil
}

// incomingTransferPayload_4464F0 views the pointer and byte count stored for a
// received transfer. It is valid until the slot is replaced or released.
func incomingTransferPayload_4464F0(index int) []byte {
	p := IncomingTransferBuffer_69E05C(index)
	if p == nil {
		return nil
	}
	size := memmap.Uint32(incomingTransferBase, incomingTransferLengthOffset_69E054+4*uintptr(index))
	return unsafe.Slice((*byte)(p), size)
}

// StoreIncomingTransferBuffer_446520 publishes the payload length and ready word
// at GAME.EXE 0044655B and 00446562 (PE32 0x04655B and 0x046562).
func StoreIncomingTransferBuffer_446520(index int, data []byte) {
	// The original returns for an empty transfer before changing the slot.
	if len(data) == 0 {
		return
	}
	slot := incomingTransferPointerSlot(index)
	if slot == nil {
		return
	}
	buffer, _ := alloc.CloneSlice(data)
	if previous := *slot; previous != nil {
		// OpenNox releases the old owner on replacement.
		alloc.FreePtr(previous)
	}
	*slot = unsafe.Pointer(&buffer[0])
	offset := 4 * uintptr(index)
	*memmap.PtrUint32(incomingTransferBase, incomingTransferLengthOffset_69E054+offset) = uint32(len(buffer))
	*memmap.PtrUint32(incomingTransferBase, incomingTransferReadyOffset_69E064+offset) = 1
}

// ReleaseIncomingTransferBuffer_446580 frees the owner and clears its three
// words at GAME.EXE 00446585–004465AF (PE32 0x046585–0x0465AF).
func ReleaseIncomingTransferBuffer_446580(index int) {
	slot := incomingTransferPointerSlot(index)
	if slot == nil || *slot == nil {
		return
	}
	alloc.FreePtr(*slot)
	*slot = nil
	offset := 4 * uintptr(index)
	*memmap.PtrUint32(incomingTransferBase, incomingTransferPointerOffset_69E05C+offset) = 0
	*memmap.PtrUint32(incomingTransferBase, incomingTransferLengthOffset_69E054+offset) = 0
	*memmap.PtrUint32(incomingTransferBase, incomingTransferReadyOffset_69E064+offset) = 0
}
