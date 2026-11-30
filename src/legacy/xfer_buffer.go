package legacy

import "unsafe"

// The transfer owners are separate from the original adjacent DWORD lengths.
// All retained values are foreign pointers; the caller owns their lifetime.
var game1TransferBuffers [2]unsafe.Pointer

func SetXferBuffer446520(index int, ptr unsafe.Pointer) {
	slot := uint32(index)
	if slot < uint32(len(game1TransferBuffers)) {
		game1TransferBuffers[slot] = ptr
	}
}

func GetXferBuffer446520(index int) unsafe.Pointer {
	slot := uint32(index)
	if slot < uint32(len(game1TransferBuffers)) {
		return game1TransferBuffers[slot]
	}
	return nil
}
