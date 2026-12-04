package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	tradeSlotCount    = 4
	tradeSlotCapacity = 32
)

type tradeOfferSlot struct {
	drawable *client.Drawable          // PE32 +0x00.
	count    uint32                    // PE32 +0x04.
	itemIDs  [tradeSlotCapacity]uint32 // PE32 +0x08.
	total    uint32                    // PE32 +0x88. Total gold value displayed at 004C0F77.
}

// GAME.EXE uses 0x8C-byte offer slots at 00716708 (local) and 00716B08
// (remote). Trade callbacks retain individual slot addresses during drags.
var tradeClientStorage, _ = alloc.New([2][tradeSlotCount]tradeOfferSlot{})

var tradeWindow *gui.Window // PE32 00716D80. Trade.wnd root at 004C09E7.
var tradeActive uint32      // PE32 00716D98. Set at 004C1345.
var tradeLocalAccepted, tradeRemoteAccepted uint32

func tradeOfferAt(remote bool, index int) *tradeOfferSlot {
	if index < 0 || index >= tradeSlotCount {
		return nil
	}
	return &tradeClientStorage[bool2int(remote)][index]
}

// ClientP2PTradeWindow observes the trade popup and its active state.
func ClientP2PTradeWindow() (*gui.Window, bool) {
	return tradeWindow, tradeActive != 0
}

// ClientP2PTradeOffer observes an item drawn by the live trade window.
func ClientP2PTradeOffer(remote bool, index int) (*client.Drawable, uint32, uint32) {
	slot := tradeOfferAt(remote, int(int32(index)))
	if slot == nil {
		return nil, 0, 0
	}
	return slot.drawable, slot.count, slot.total
}

func Nox_xxx_closeP2PTradeWnd_4C12A0() {
	destroyClientWindow(tradeWindow)
	tradeWindow, tradeActive = nil, 0
}
