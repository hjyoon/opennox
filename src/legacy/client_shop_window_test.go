package legacy

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func TestShopAmountCallbacksQueueOriginalPackets(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	world.NetList.Init()
	oldServer := GetServer
	oldSell, oldRepair := legacyWords.shopSellDialogActive_6E090C, legacyWords.shopRepairDialogActive_6E0910
	GetServer = func() Server { return &clientStringsTestServer{game: world} }
	t.Cleanup(func() {
		legacyWords.shopSellDialogActive_6E090C, legacyWords.shopRepairDialogActive_6E0910 = oldSell, oldRepair
		GetServer = oldServer
		world.NetList.Free()
		world.Close()
	})
	for _, tc := range []struct {
		name   string
		action itemAmountAction
		item   uint32
		thing  uint32
		amount uint32
		packet []byte
	}{
		{"empty sale", shopSellAction, 0x8123, 0xbeef, 0, nil},
		{"single sale", shopSellAction, 0x8123, 0xbeef, 1, []byte{0xc9, 0x18, 0x23, 0x81}},
		{"bulk sale", shopSellAction, 0x8123, 0xbeef, 0x122, []byte{0xc9, 0x19, 0xef, 0xbe, 0x22}},
		{"repair", shopRepairAction, 0xcafe, 0, 1, []byte{0xc9, 0x1a, 0xfe, 0xca}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
			tc.action.run(nil, tc.item, tc.thing, tc.amount, 0)
			packet := world.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0)
			if !bytes.Equal(packet, tc.packet) {
				t.Fatalf("queued packet = %x, want %x", packet, tc.packet)
			}
		})
	}
}

func TestShopStockPoint4798A0DistinguishesEmptyCellsFromOutside(t *testing.T) {
	bounds := memmap.PtrT[[4]int32](0x5D4594, shopStockBoundsOffset_6E0820)
	first := shopStockAt(0, 0)
	empty := shopStockAt(0, 1)
	oldBounds, oldFirst, oldEmpty := *bounds, *first, *empty
	oldScroll := clientItemStorageNative.shopScroll
	t.Cleanup(func() {
		*bounds, *first, *empty = oldBounds, oldFirst, oldEmpty
		clientItemStorageNative.shopScroll = oldScroll
	})
	*bounds = [4]int32{50, 100, 350, 600}
	clientItemStorageNative.shopScroll = 0
	item := &client.Drawable{}
	const firstCode = 0x80005243
	*first = shopStockCell{drawable: item, count: 1, netCodes: [shopStackMax]uint32{firstCode}}
	*empty = shopStockCell{}

	if got, inside := findShopItemDrawableAtPoint_4798A0(&ntype.Point32{X: 49, Y: 100}); got != nil || inside {
		t.Fatalf("outside stock = %p, %t", got, inside)
	}
	if got, inside := findShopItemDrawableAtPoint_4798A0(&ntype.Point32{X: 100, Y: 100}); got != nil || !inside {
		t.Fatalf("empty stock cell = %p, %t", got, inside)
	}
	if got, inside := findShopItemDrawableAtPoint_4798A0(&ntype.Point32{X: 50, Y: 100}); got != item || !inside || item.NetCode32 != firstCode {
		t.Fatalf("occupied stock cell = %p, %t, code %#x", got, inside, item.NetCode32)
	}
}

func TestShopTooltipUsesSignedStockCoordinates_478E50(t *testing.T) {
	bounds := memmap.PtrT[[4]int32](0x5D4594, shopStockBoundsOffset_6E0820)
	tooltip := cursorTooltipBuffer_6E0178()
	firstCell, lastCell := shopStockAt(0, 0), shopStockAt(0, shopCols-1)
	oldBounds, oldTooltip, oldFirst, oldLast := *bounds, *tooltip, *firstCell, *lastCell
	oldMode, oldScroll := clientUIWords.shopMode_6E0918, clientItemStorageNative.shopScroll
	oldFactory := clientItemTooltipDepsFactory_4BF050
	t.Cleanup(func() {
		*bounds, *tooltip, *firstCell, *lastCell = oldBounds, oldTooltip, oldFirst, oldLast
		clientUIWords.shopMode_6E0918, clientItemStorageNative.shopScroll = oldMode, oldScroll
		clientItemTooltipDepsFactory_4BF050 = oldFactory
	})

	*bounds = [4]int32{50, 100, 350, 200}
	clientUIWords.shopMode_6E0918, clientItemStorageNative.shopScroll = ShopModeStock, 0
	firstItem, lastItem := &client.Drawable{}, &client.Drawable{}
	const firstCode, lastCode = 0x80000001, 0x80000002
	*firstCell = shopStockCell{drawable: firstItem, count: 1, netCodes: [shopStackMax]uint32{firstCode}}
	*lastCell = shopStockCell{drawable: lastItem, count: 1, netCodes: [shopStackMax]uint32{lastCode}}
	var empty, scratch uint16
	clientItemTooltipDepsFactory_4BF050 = func() clientItemTooltipDeps_4BF050 {
		return clientItemTooltipDeps_4BF050{
			scratch: &scratch, initial: &empty, copyText: copyLegacyWide,
			prettyName: func(uint32) *uint16 { return &empty },
		}
	}

	showShopItemTooltip_478E50(nil, nil, 49|(100<<16))
	if firstItem.NetCode32 != firstCode || lastItem.NetCode32 != 0 {
		t.Fatalf("stock tooltip assigned the first and last drawable codes %#x and %#x, want %#x and 0",
			firstItem.NetCode32, lastItem.NetCode32, uint32(firstCode))
	}
}
