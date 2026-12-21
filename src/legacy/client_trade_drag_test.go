package legacy

import (
	"bytes"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func TestTradeRelease4C0630UsesLiveOfferAfterTimeCheck(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 240, 150, nil)
	g.NewWindowRaw(root, gui.StatusEnabled, 10, 10, 100, 100, nil).SetID(tradeLocalItemsID)
	g.NewWindowRaw(root, gui.StatusEnabled, 130, 10, 100, 100, nil).SetID(tradeRemoteItemsID)
	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)

	origin := memmap.PtrT[ntype.Point32](0x5D4594, tradeDragOriginOffset_716700)
	side := memmap.PtrT[tradeDragSide](0x5D4594, tradeDragSideOffset_716B04)
	storage := clientItemStorageNative
	oldRoot, oldOrigin, oldSide := tradeWindow_716D80, *origin, *side
	oldDragged, oldSource := storage.tradeDragged, storage.tradeSource
	front := &cursorDragTestClient{}
	oldClient, oldServer, oldFPS, oldElapsed := GetClient, GetServer, gameFPSHook, LegacyInputSlotElapsed_4160F0
	var pin runtime.Pinner
	t.Cleanup(func() {
		tradeWindow_716D80, *origin, *side = oldRoot, oldOrigin, oldSide
		storage.tradeDragged, storage.tradeSource = oldDragged, oldSource
		GetClient, GetServer, gameFPSHook, LegacyInputSlotElapsed_4160F0 = oldClient, oldServer, oldFPS, oldElapsed
		pin.Unpin()
	})
	tradeWindow_716D80 = root
	GetClient = func() Client { return front }
	GetServer = func() Server { return &netClientSendTestServer{srv: &server.Server{NetList: list}} }
	gameFPSHook = func() uint32 { return 30 }

	for _, tc := range []struct {
		name     string
		side     tradeDragSide
		origin   ntype.Point32
		release  ntype.Point32
		timer    byte
		wantCode uint16
	}{
		{"local short click", tradeLocalDrag, ntype.Point32{X: 20, Y: 20}, ntype.Point32{X: 29, Y: 20}, tradeLocalClickTimerSlot, 0x2345},
		{"remote distance boundary", tradeRemoteDrag, ntype.Point32{X: 140, Y: 20}, ntype.Point32{X: 150, Y: 20}, tradeRemoteClickTimerSlot, 0},
		{"outside local window", tradeLocalDrag, ntype.Point32{X: 20, Y: 20}, ntype.Point32{X: 115, Y: 20}, 0, 0x1234},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := &client.Drawable{NetCode32: 0x1234}
			replacement := &client.Drawable{NetCode32: 0x2345}
			offer := new(tradeOfferSlot)
			pin.Pin(original)
			pin.Pin(replacement)
			pin.Pin(offer)
			*origin, *side = tc.origin, tc.side
			storage.tradeDragged, storage.tradeSource = unsafe.Pointer(original), unsafe.Pointer(offer)
			front.core.SetDraggedItem_477690(original)
			timerCalls := 0
			LegacyInputSlotElapsed_4160F0 = func(timer byte, frames uint32) bool {
				timerCalls++
				if timer != tc.timer || frames != 10 {
					t.Fatalf("timer = slot %d, %d frames", timer, frames)
				}
				storage.tradeDragged = unsafe.Pointer(replacement)
				return false
			}
			finishTradeDrag(tc.release)
			wantItem := original
			if tc.timer != 0 {
				wantItem = replacement
			}
			if cursorItem := front.core.DraggedItem_477680(); timerCalls != bool2int(tc.timer != 0) || cursorItem != nil || storage.tradeDragged != nil || storage.tradeSource != nil {
				t.Fatalf("drag cleanup = timer %d, cursor item %p, pointers %p %p", timerCalls, cursorItem, storage.tradeDragged, storage.tradeSource)
			}
			if offer.itemCount != 1 || offer.displayDrawable != wantItem || offer.itemNetCodes[0] != wantItem.NetCode32 {
				t.Fatalf("released offer was restored with the wrong item: %+v", offer)
			}
			var wantPacket []byte
			if tc.wantCode != 0 {
				wantPacket = []byte{0xc9, 16, byte(tc.wantCode), byte(tc.wantCode >> 8)}
			}
			if packet := list.CopyPacketsA(31, netlist.Kind0); !bytes.Equal(packet, wantPacket) {
				t.Fatalf("queued % x, want % x", packet, wantPacket)
			}
		})
	}
}
