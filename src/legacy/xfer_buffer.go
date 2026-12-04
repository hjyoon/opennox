package legacy

import "unsafe"

// The transfer owners are separate from the original adjacent DWORD lengths.
// All retained values are foreign pointers; the caller owns their lifetime.
var incomingTransferBuffers_69E05C [2]unsafe.Pointer

func SetIncomingTransferBufferPointer_69E05C(index int, payload unsafe.Pointer) {
	slot := uint32(index)
	if slot < uint32(len(incomingTransferBuffers_69E05C)) {
		incomingTransferBuffers_69E05C[slot] = payload
	}
}

func IncomingTransferBuffer_69E05C(index int) unsafe.Pointer {
	slot := uint32(index)
	if slot < uint32(len(incomingTransferBuffers_69E05C)) {
		return incomingTransferBuffers_69E05C[slot]
	}
	return nil
}
