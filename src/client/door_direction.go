package client

import "github.com/opennox/opennox/v1/common/memmap"

// DoorDirectionVectorsOffset_5B6E58 locates signed X/Y pairs in the PE32 data
// segment. GAME.EXE file offset 0x1B6E58.
const DoorDirectionVectorsOffset_5B6E58 = 0x5B6E58 - 0x587000

// DoorDirectionVector_5B6E58 uses the original DWORD address arithmetic.
// Sprite directions are bytes, while map transfer and AI can supply DWORDs.
func DoorDirectionVector_5B6E58(direction uint32) (dx, dy int32) {
	offset := DoorDirectionVectorsOffset_5B6E58 + 8*direction
	return memmap.Int32(0x587000, uintptr(offset)), memmap.Int32(0x587000, uintptr(offset+4))
}
