package legacy

import (
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
)

func TestTradeSlotRemovalMatchesGAMEEXE_4C1710(t *testing.T) {
	for count := 0; count <= tradeSlotCapacity; count++ {
		var items [tradeSlotCapacity]uint32
		for index := range count {
			items[index] = uint32(0x1001 + index)
		}
		for index := 0; index <= count; index++ {
			slot := tradeOfferSlot{itemCount: uint32(count), itemNetCodes: items, totalGoldValue: 900}
			want, code, wantItemCodes := uint32(tradeSlotCapacity), uint32(0x9999), items
			if index < count {
				code = items[index]
				want = items[tradeSlotCapacity-1]
				if index == tradeSlotCapacity-1 {
					want = tradeSlotCapacity - 1
				}
				for j := index; j < count-1; j++ {
					wantItemCodes[j] = items[j+1]
				}
				wantItemCodes[count-1] = 0
			}
			got := uint32(removeTradeSlotItemID_4C1710(&slot, code))
			if got != want || slot.itemNetCodes != wantItemCodes || slot.itemCount != uint32(count) || slot.totalGoldValue != 900 {
				t.Fatalf("count %d, index %d returned %d and slot %+v, want %d and codes %v", count, index, got, slot, want, wantItemCodes)
			}
		}
	}
}

func TestTradeOfferRemovalFollowsVisualOrder_4C15D0(t *testing.T) {
	active, offers := tradeActive_716D98, *tradeClientStorage
	t.Cleanup(func() {
		tradeActive_716D98, *tradeClientStorage = active, offers
	})
	tradeActive_716D98 = 1
	*tradeClientStorage = [2][tradeSlotCount]tradeOfferSlot{}
	const sharedNetCode = 0x3142
	first := tradeOfferAt(false, 0)
	*first = tradeOfferSlot{
		displayDrawable: &client.Drawable{},
		itemCount:       1,
		itemNetCodes:    [tradeSlotCapacity]uint32{0x3141, tradeSlotCapacity - 1: sharedNetCode},
		totalGoldValue:  3,
	}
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
	if first.itemCount != 1 || first.totalGoldValue != 3 || first.itemNetCodes[tradeSlotCapacity-1] != sharedNetCode {
		t.Fatalf("unused item code affected removal in the first slot: %+v", first)
	}
	if bottomLeft.itemCount != 2 || bottomLeft.totalGoldValue != 12 || bottomLeft.itemNetCodes[0] != sharedNetCode {
		t.Fatalf("bottom-left slot changed: %+v", bottomLeft)
	}
	if topRight.itemCount != 1 || topRight.totalGoldValue != 9 || topRight.itemNetCodes[0] != 0x3144 {
		t.Fatalf("top-right slot did not remove its first item: %+v", topRight)
	}
}

func TestTradeOfferFindsAnotherSlotWhenPreferredStackIsFull_4C1790(t *testing.T) {
	storage := clientItemStorageNative
	active, offers := tradeActive_716D98, *tradeClientStorage
	local, remote := storage.tradeLocal, storage.tradeRemote
	localAccepted, remoteAccepted := tradeLocalAccepted_716D84, tradeRemoteAccepted_716D88
	t.Cleanup(func() {
		tradeActive_716D98, *tradeClientStorage = active, offers
		storage.tradeLocal, storage.tradeRemote = local, remote
		tradeLocalAccepted_716D84, tradeRemoteAccepted_716D88 = localAccepted, remoteAccepted
	})
	tradeActive_716D98 = 1
	*tradeClientStorage = [2][tradeSlotCount]tradeOfferSlot{}
	const thing, code = 73, 0x3100
	preferred := tradeOfferAt(false, 0)
	preferred.displayDrawable = &client.Drawable{TypeIDVal: thing}
	preferred.itemCount = tradeSlotCapacity
	storage.tradeLocal = unsafe.Pointer(preferred)
	available := tradeOfferAt(false, 2)
	available.displayDrawable = &client.Drawable{TypeIDVal: thing}
	available.itemCount = 1
	available.itemNetCodes[0] = code - 1
	var packet [server.TradeP2PItemPacketSize50FAE0]byte
	packet[2] = 1
	binary.LittleEndian.PutUint16(packet[3:5], thing)
	binary.LittleEndian.PutUint16(packet[5:7], code)
	binary.LittleEndian.PutUint32(packet[7:11], 7)

	if got := addTradeOffer_4C1790(packet[:]); got != available {
		t.Fatalf("trade offer used slot %p, want %p", got, available)
	}
	if preferred.itemCount != tradeSlotCapacity || available.itemCount != 2 || available.itemNetCodes[1] != code || available.totalGoldValue != 7 {
		t.Fatalf("unexpected offer after addition: full=%+v available=%+v", preferred, available)
	}
}
