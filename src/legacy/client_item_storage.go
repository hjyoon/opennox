package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type clientItemState struct {
	tradeLocal                          unsafe.Pointer
	tradeRemote                         unsafe.Pointer
	tradeSource                         unsafe.Pointer
	tradeDragged                        unsafe.Pointer
	secondarySelected                   uintptr
	secondaryPrevious                   uint32
	equippedItemCode                    uint32
	shopScroll                          uint32 // GAME.EXE 00478F6C clears the pixel offset at 006E29F0.
	lobbyJoinPending_69B558             uint32
	newestCenterMessageSlot_69DF1C      uint32 // GAME.EXE 004454A6 publishes the newest slot, 0044555C reads it.
	timestampIntervalSampleCount_69B818 uint32 // GAME.EXE 0043C6D3 records the number of timing samples.
}

var clientItemStorageNative, _ = alloc.New(clientItemState{})
