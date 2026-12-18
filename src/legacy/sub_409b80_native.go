package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	pendingMapStemAddress_5D5310 = 0x5D5310
	pendingMapStemOffset_5D5310  = pendingMapStemAddress_5D5310 - 0x5D4594
)

// GAME.EXE 00409B80 returns the live pending map stem at 005D5310.
func pendingMapStemPointer_409B80() unsafe.Pointer {
	return memmap.PtrOff(0x5D4594, pendingMapStemOffset_5D5310)
}
