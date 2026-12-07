package legacy

import (
	"encoding/binary"
	"testing"

	"github.com/opennox/opennox/v1/client"
)

func TestTradeOfferRemovalFollowsVisualOrder_4C15D0(t *testing.T) {
	active, offers := tradeActive_716D98, *tradeClientStorage
	t.Cleanup(func() {
		tradeActive_716D98, *tradeClientStorage = active, offers
	})
	tradeActive_716D98 = 1
	*tradeClientStorage = [2][tradeSlotCount]tradeOfferSlot{}
	const sharedNetCode = 0x3142
	bottomLeft := tradeOfferAt(false, 1)
	*bottomLeft = tradeOfferSlot{
		displayDrawable: &client.Drawable{},
		itemCount:       2,
		itemNetCodes:    [tradeSlotCapacity]uint32{sharedNetCode, 0x3143},
		totalGoldValue:  12,
	}
	topRight := tradeOfferAt(false, 2)
	*topRight = tradeOfferSlot{
		displayDrawable: &client.Drawable{},
		itemCount:       2,
		itemNetCodes:    [tradeSlotCapacity]uint32{sharedNetCode, 0x3144},
		totalGoldValue:  17,
	}
	packet := binary.LittleEndian.AppendUint16([]byte{0xC9, 5}, sharedNetCode)
	if got := removeTradeOffer_4C15D0(packet); got != 1 {
		t.Fatalf("remaining offer count = %d, want 1", got)
	}
	if bottomLeft.itemCount != 2 || bottomLeft.totalGoldValue != 12 || bottomLeft.itemNetCodes[0] != sharedNetCode {
		t.Fatalf("bottom-left slot changed: %+v", bottomLeft)
	}
	if topRight.itemCount != 1 || topRight.totalGoldValue != 9 || topRight.itemNetCodes[0] != 0x3144 {
		t.Fatalf("top-right slot did not remove its first item: %+v", topRight)
	}
}
