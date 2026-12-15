package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	bookRewardSavedQuickbarRowOffset_6D3DE8 = 1046612
	bookRewardPathSegmentOffset_6D3DF8      = 1046628
	bookRewardTargetXOffset_6D3E20          = 1046668
	bookRewardKindOffset_6D3E28             = 1046676
	bookRewardPathPointsOffset_6D3E30       = 1046684
	bookRewardOriginOffset_6D3ED0           = 1046844
	bookRewardMaxSegments                   = 20
	bookRewardPointStride                   = 8
)

type bookRewardKind uintptr

const (
	bookSpellReward   bookRewardKind = 2
	bookAbilityReward bookRewardKind = 3
	bookGuideReward   bookRewardKind = 4
)

type bookRewardRoute struct {
	target       rayPoint // PE32 006D3E20 and 006D3E24.
	kind         uint32   // PE32 006D3E28.
	segmentCount uint32   // PE32 006D3E2C.
}

func bookRewardRoute_6D3E20() *bookRewardRoute {
	return memmap.PtrT[bookRewardRoute](0x5D4594, bookRewardTargetXOffset_6D3E20)
}

func bookRewardPathPoint_6D3E30(index uintptr) *types.Pointf {
	// Point 20 shares the origin coordinates at 006D3ED0 in GAME.EXE.
	return memmap.PtrT[types.Pointf](0x5D4594, bookRewardPathPointsOffset_6D3E30+bookRewardPointStride*index)
}

type clientBookState struct {
	playerWord             uintptr
	rewardVelocity         types.Pointf // PE32 006D3DF0 and 006D3DF4. Step per draw.
	rewardPosition         types.Pointf // PE32 006D3E00 and 006D3E04. Current binary32 coordinates.
	rewardStartTick_6D3E0C uint32       // GAME.EXE 0045D796 stores the input tick from 00430B40.
	rewardAbility          uint32       // PE32 006D3E10. Set for ability rewards at 0045D6AD.
	lineHeight             uint32
	rewardSlot             uint32 // PE32 006D3ED8. Destination quickbar slot.
	openRequested          uint32 // PE32 006D3EE4. Read by 0045D500.
	pageMode               uint32
	guideMode              uint32
	entryIndex             uint32
	listPage               uint32
	hiddenEntryCount       uint32
	rewardActive           uint32 // PE32 006D4174. Read by 0045D9B0.
	rewardID               uint32 // PE32 006D4178. Spell or ability ID stored at 0045D6A7.
	listDragID             uint32
	listDragX              uint32
	listDragY              uint32
	pageDragID             uint32
	showDetailPage         uint32
	listDragIndex          uint32
}

var clientBookStateStorage, _ = alloc.New(clientBookState{
	showDetailPage: 1,
	listDragIndex:  ^uint32(0),
})

func BookRewardActive_45D9B0() int { return int(int32(clientBookStateStorage.rewardActive)) }

type clientBookWindows struct {
	list                                 *gui.Window // PE32 006D3EE0.
	arrows                               [8]noxrender.ImageHandle
	background, guideTabLit, spellTabLit noxrender.ImageHandle
}

type clientBookDetails struct {
	leftArrow, rightArrow, pageIcon *gui.Window
	reward                          *gui.Window // PE32 006D3F40. Hidden at 0045D82B.
	forward, backward               *ImageRef
}

var bookWindowStorage, _ = alloc.New(clientBookWindows{})
var bookDetailStorage, _ = alloc.New(clientBookDetails{})
