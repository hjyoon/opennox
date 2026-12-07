package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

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
