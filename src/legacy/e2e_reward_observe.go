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
	displayDrawable *client.Drawable          // PE32 +0x00. The representative item drawn at 004C0F34.
	itemCount       uint32                    // PE32 +0x04. Read by 004C0F07.
	itemNetCodes    [tradeSlotCapacity]uint32 // PE32 +0x08. 004C11B2 reads the first network code.
	totalGoldValue  uint32                    // PE32 +0x88. Read by 004C0F77 for the slot price.
}

// GAME.EXE uses 0x8C-byte offer slots at 00716708 (local) and 00716B08
// (remote). Trade callbacks retain individual slot addresses during drags.
var tradeClientStorage, _ = alloc.New([2][tradeSlotCount]tradeOfferSlot{})

var tradeWindow_716D80 *gui.Window    // Trade.wnd root stored at 004C09E7.
var tradeActive_716D98 uint32         // Set at 004C1345.
var tradeLocalAccepted_716D84 uint32  // Written at 004C1BD3.
var tradeRemoteAccepted_716D88 uint32 // Written at 004C1BE1.

func tradeOfferAt(remote bool, index int) *tradeOfferSlot {
	if index < 0 || index >= tradeSlotCount {
		return nil
	}
	return &tradeClientStorage[bool2int(remote)][index]
}

// ClientP2PTradeWindow observes the trade popup and its active state.
func ClientP2PTradeWindow() (*gui.Window, bool) {
	return tradeWindow_716D80, tradeActive_716D98 != 0
}

// ClientP2PTradeOffer observes an item drawn by the live trade window.
func ClientP2PTradeOffer(remote bool, index int) (*client.Drawable, uint32, uint32) {
	slot := tradeOfferAt(remote, int(int32(index)))
	if slot == nil {
		return nil, 0, 0
	}
	return slot.displayDrawable, slot.itemCount, slot.totalGoldValue
}

func Nox_xxx_closeP2PTradeWnd_4C12A0() {
	destroyClientWindow(tradeWindow_716D80)
	tradeWindow_716D80, tradeActive_716D98 = nil, 0
}
