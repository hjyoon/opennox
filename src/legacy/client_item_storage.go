package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type clientItemState struct {
	tradeLocal              unsafe.Pointer
	tradeRemote             unsafe.Pointer
	tradeSource             unsafe.Pointer
	tradeDragged            unsafe.Pointer
	secondarySelected       uintptr
	secondaryPrevious       uint32
	equippedItemCode        uint32
	shopScroll              uint32
	lobbyJoinPending_69B558 uint32
	centerMessageIndex      uint32
	frameSampleCount        uint32
}

var clientItemStorageNative, _ = alloc.New(clientItemState{})
