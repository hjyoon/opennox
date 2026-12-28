package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

var renderVideoDescriptorToken byte
var renderVideoDescriptorIdentity = unsafe.Pointer(&renderVideoDescriptorToken)

func DisplayModeCallback_47FCE0() unsafe.Pointer { return renderVideoDescriptorIdentity }

func registerDisplayMode_47FCE0(descriptor *uint32) int32 {
	// GAME.EXE receives a PE32 DDSURFACEDESC and keys modes by four DWORDs.
	words := unsafe.Slice(descriptor, 0x6C/4)
	width := words[0x0C/4]
	height := words[0x08/4]
	rgbBitCount := words[0x54/4]
	surfaceCaps := words[0x68/4]
	mode := [4]uint32{width, height, rgbBitCount, surfaceCaps}

	const displayModeTableOffset_9756E0 = 0x9756E0 - 0x973F18 // GAME.EXE 00430B80 returns the table address.
	const displayModeRecordSize = 16
	count := int32(legacyAddressableWords.displayModeCount_9753A0)
	for i := range count {
		offset := uintptr(displayModeTableOffset_9756E0 + displayModeRecordSize*i)
		if *memmap.PtrT[[4]uint32](0x973F18, offset) == mode {
			return 1
		}
	}
	offset := uintptr(displayModeTableOffset_9756E0 + displayModeRecordSize*count)
	*memmap.PtrT[[4]uint32](0x973F18, offset) = mode
	legacyAddressableWords.displayModeCount_9753A0++
	return 1
}
