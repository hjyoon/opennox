package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type clientBookState struct {
	playerWord       uintptr
	rewardVelocity   [2]float32
	rewardXBits      uint32
	rewardYBits      uint32
	rewardStartFrame uint32
	rewardAbility    uint32
	lineHeight       uint32
	rewardSlot       uint32
	openRequested    uint32
	pageMode         uint32
	guideMode        uint32
	entryIndex       uint32
	listPage         uint32
	hiddenEntryCount uint32
	rewardActive     uint32
	rewardID         uint32
	listDragID       uint32
	listDragX        uint32
	listDragY        uint32
	pageDragID       uint32
	showDetailPage   uint32
	listDragIndex    uint32
}

var clientBookStateStorage, _ = alloc.New(clientBookState{
	showDetailPage: 1,
	listDragIndex:  ^uint32(0),
})

func Sub_45D9B0() int { return int(int32(clientBookStateStorage.rewardActive)) }

type clientBookWindows struct {
	list                                 *gui.Window
	arrows                               [8]noxrender.ImageHandle
	background, guideTabLit, spellTabLit noxrender.ImageHandle
}

type clientBookDetails struct {
	leftArrow, rightArrow, pageIcon, reward *gui.Window
	forward, backward                       *ImageRef
}

var bookWindowStorage, _ = alloc.New(clientBookWindows{})
var bookDetailStorage, _ = alloc.New(clientBookDetails{})
