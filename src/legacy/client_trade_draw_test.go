package legacy

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type tradeDrawTestRender struct {
	shopTradeTestRender
}

func (r *tradeDrawTestRender) DrawStringUTF16(_ font.Face, units []uint16, point image.Point, style noxrender.TextStyle) int {
	if style != noxrender.TextPlain {
		panic("unexpected trade caption style")
	}
	r.noteDraw("text", [4]int{point.X, point.Y}, string(utf16.Decode(units)))
	return 1
}

func loadRenderTestImages(t *testing.T, render *shopTradeTestRender, names []string) []*noxrender.Image {
	t.Helper()
	// A synthetic PCX lets the sprite owner assign normal image handles.
	pcx := make([]byte, 128+5+768)
	copy(pcx, []byte{10, 5, 1, 8})
	binary.LittleEndian.PutUint16(pcx[8:], 1)
	binary.LittleEndian.PutUint16(pcx[10:], 1)
	pcx[65] = 1
	binary.LittleEndian.PutUint16(pcx[66:], 2)
	copy(pcx[128:], []byte{0, 1, 1, 0, 0x0C})
	pcx[136] = 248
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "auxdir"), 0700); err != nil {
		t.Fatal(err)
	}
	oldData := ""
	if datapath.Found() {
		oldData = datapath.Data()
	}
	datapath.SetData(dir)
	defer datapath.SetData(oldData)
	images := make([]*noxrender.Image, len(names))
	for _, name := range names {
		file := name + ".pcx"
		if err := os.WriteFile(filepath.Join(dir, "auxdir", file), pcx, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for i, name := range names {
		img := render.GetBag().LoadExternalImage(3, name+".pcx")
		if img == nil {
			t.Fatalf("could not load test sprite %q", name)
		}
		images[i], render.images[img] = img, name
	}
	return images
}

func TestTradeDrawAgainstGAMEEXE(t *testing.T) {
	const initialInk, changedWhite, changedYellow = 0x07770777, 0x07FE0020, 0x03200411
	type tradeCase struct {
		Root, Parent [2]int
		Palette      [2]uint32
		Subset       uint8
		Flags        [5]bool
		FontHeight   int
		Mutate       bool
		Events       []shopTradeDrawEvent
		Ink          uint32
	}
	cases := []tradeCase{{
		Root: [2]int{42, 18}, Palette: [2]uint32{0x001F7FFF, 0x03E07FE0}, Subset: 0x25,
		Flags: [5]bool{true, true, false, false, true}, FontHeight: 12, Mutate: true, Ink: changedYellow,
		Events: []shopTradeDrawEvent{
			{"base", [4]int{42, 18}, "", initialInk},
			{"label", [4]int{3711}, "999", initialInk}, {"label", [4]int{3712}, "(12)", initialInk},
			{"label", [4]int{3713}, "-7", initialInk},
			{"gold", [4]int{37, 18}, "", initialInk}, {"gold", [4]int{285, 18}, "", initialInk},
			{"local-accepted", [4]int{42, 18}, "", initialInk}, {"remote-accepted", [4]int{42, 18}, "", initialInk},
			{"cancel-lit", [4]int{42, 18}, "", initialInk},
			{"item", [4]int{84, 68}, "0", initialInk}, {"text", [4]int{64, 48}, "8", changedWhite},
			{"text", [4]int{64, 76}, "-2096101598", changedYellow},
			{"item", [4]int{134, 68}, "2", changedYellow}, {"text", [4]int{114, 48}, "-2147483648", changedWhite},
			{"text", [4]int{114, 76}, "51", changedYellow},
			{"item", [4]int{256, 121}, "5", changedYellow}, {"text", [4]int{236, 101}, "-1", changedWhite},
			{"text", [4]int{236, 129}, "-4370", changedYellow},
		},
	}}
	if path := os.Getenv("NOX_ORIGINAL_TRADE_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE trade fixture")
		}
	}

	r := noxrender.NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	t.Cleanup(r.GetBag().Free)
	loadRenderTestFonts(t, r.GetFonts())
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	r.SetData(data)
	render := &tradeDrawTestRender{shopTradeTestRender{meterRasterTestRenderer: meterRasterTestRenderer{r}, images: make(map[*noxrender.Image]string)}}
	names := []string{"base", "accept-pressed", "local-accepted", "remote-accepted", "cancel-lit", "gold"}
	images := loadRenderTestImages(t, &render.shopTradeTestRender, names)
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	group := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	root := windows.NewWindowRaw(group, gui.StatusEnabled, 0, 0, 370, 280, nil)
	local := windows.NewWindowRaw(root, gui.StatusEnabled, 17, 25, 100, 100, nil)
	local.SetID(tradeLocalItemsID)
	remote := windows.NewWindowRaw(root, gui.StatusEnabled, 189, 28, 100, 100, nil)
	remote.SetID(tradeRemoteItemsID)
	accept := windows.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, nil)
	accept.SetID(tradeLocalAcceptID)
	cancel := windows.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, nil)
	cancel.SetID(tradeCancelID)
	labels := [...]string{"999", "(12)", "-7"}
	var labelBuffers [len(labels)]*[tradeGoldTextCapacity]uint16
	var oldLabels [len(labels)][tradeGoldTextCapacity]uint16
	for i, label := range tradeGoldLabels {
		control := windows.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			if caption, ok := event.(*gui.StaticTextSetText); ok {
				if caption.Val != 0 {
					t.Fatalf("unexpected trade label parameter %d", caption.Val)
				}
				render.noteDraw("label", [4]int{int(win.ID())}, caption.Text())
			}
			return nil
		})
		control.SetID(label.windowID)
		buffer := memmap.PtrT[[tradeGoldTextCapacity]uint16](0x5D4594, label.textOffset)
		labelBuffers[i], oldLabels[i] = buffer, *buffer
		alloc.StrCopyZero16P(buffer[:], alloc.InternCString16(labels[i]))
	}
	var imageSlots [6]*unsafe.Pointer
	var oldImages [6]unsafe.Pointer
	for i, img := range images {
		slot := memmap.PtrPtr(0x5D4594, tradeBackgroundImageOffset_716A78+4*uintptr(i))
		imageSlots[i], oldImages[i], *slot = slot, *slot, unsafe.Pointer(img.C())
	}
	coinCenters := memmap.PtrT[[2]ntype.Point32](0x587000, tradeGoldIconCentersOffset_5B3D90)
	cancelHighlight := memmap.PtrUint32(0x5D4594, tradeCancelHighlightOffset_716D94)
	oldCenters, oldCancel := *coinCenters, *cancelHighlight
	oldWindow, oldClient, oldOffers, oldPalette := tradeWindow_716D80, GetClient, *tradeClientStorage, *clientRenderColors
	oldLocalAccepted, oldRemoteAccepted := tradeLocalAccepted_716D84, tradeRemoteAccepted_716D88
	t.Cleanup(func() {
		for i, buffer := range labelBuffers {
			*buffer = oldLabels[i]
		}
		for i, slot := range imageSlots {
			*slot = oldImages[i]
		}
		*coinCenters, *cancelHighlight = oldCenters, oldCancel
		tradeWindow_716D80, GetClient, *tradeClientStorage, *clientRenderColors = oldWindow, oldClient, oldOffers, oldPalette
		tradeLocalAccepted_716D84, tradeRemoteAccepted_716D88 = oldLocalAccepted, oldRemoteAccepted
	})
	*coinCenters = [2]ntype.Point32{{X: 59, Y: 64}, {X: 307, Y: 64}}
	front := clientMeterWindowTestClient{front: &client.Client{GUI: windows}, render: render}
	tradeWindow_716D80, GetClient = root, func() Client { return front }

	var callbackID byte
	callback := unsafe.Pointer(&callbackID)
	oldDefault := client.ThingDrawDefault
	client.ThingDrawDefault = callback
	t.Cleanup(func() {
		client.ThingDrawDefault = oldDefault
		client.BindDrawGo(callback, nil)
	})
	mutate := false
	client.BindDrawGo(callback, func(_ *noxrender.Viewport, item *client.Drawable) int32 {
		at := item.Pos()
		render.noteDraw("item", [4]int{at.X, at.Y}, strconv.FormatUint(uint64(item.TypeIDVal), 10))
		if mutate {
			slot := tradeOfferAt(item.TypeIDVal >= 4, int(item.TypeIDVal%4))
			slot.itemCount, slot.totalGoldValue = 8, 0x83100722
			clientRenderColors.white, clientRenderColors.yellow = changedWhite, changedYellow
			mutate = false
		}
		return 1
	})
	var drawables [8]client.Drawable
	for i := range drawables {
		drawables[i] = client.Drawable{DrawFuncPtr: callback, TypeIDVal: uint32(i)}
	}
	counts := [8]uint32{2, 7, 0x80000000, 5, 1, 0xffffffff, 3, 9}
	prices := [8]uint32{0, 8, 51, 0x80000000, 50, 0xffffeeee, 90, 111}
	differences, events := 0, 0
	for _, tc := range cases {
		root.SetPos(image.Pt(tc.Root[0], tc.Root[1]))
		group.SetPos(image.Pt(tc.Parent[0], tc.Parent[1]))
		tradeLocalAccepted_716D84, tradeRemoteAccepted_716D88 = uint32(bool2int(tc.Flags[0])), uint32(bool2int(tc.Flags[1]))
		accept.DrawData().StateFlags = tradeButtonPressedMask * uint32(bool2int(tc.Flags[2]))
		*cancelHighlight = uint32(bool2int(tc.Flags[3]))
		cancel.DrawData().StateFlags = tradeButtonPressedMask * uint32(bool2int(tc.Flags[4]))
		clientRenderColors.white, clientRenderColors.yellow = tc.Palette[0], tc.Palette[1]
		clear(tradeClientStorage[:])
		for i := range drawables {
			if tc.Subset&(1<<i) != 0 {
				*tradeOfferAt(i >= 4, i%4) = tradeOfferSlot{displayDrawable: &drawables[i], itemCount: counts[i], totalGoldValue: prices[i]}
			}
		}
		mutate, render.fontHeight, render.events = tc.Mutate, tc.FontHeight, render.events[:0]
		data.SetTextColorPacked(initialInk)
		status := drawTradeWindow_4C0D00(root, root.DrawData())
		events += len(tc.Events)
		if status == 1 && slices.Equal(render.events, tc.Events) && data.TextColorPacked() == tc.Ink {
			continue
		}
		differences++
		if differences <= 3 {
			t.Logf("root=%v flags=%v offers=%#x changed=%t ink %08x want %08x", tc.Root, tc.Flags,
				tc.Subset, tc.Mutate, data.TextColorPacked(), tc.Ink)
			t.Logf("got %v\nwant %v", render.events, tc.Events)
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d trade draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d trade draws and %d draw events", len(cases), events)
}
