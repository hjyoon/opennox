package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type shopTradeDrawEvent struct {
	Kind string
	At   [4]int
	Text string
	Ink  uint32
}

type shopTradeTestRender struct {
	meterRasterTestRenderer
	events     []shopTradeDrawEvent
	images     map[*noxrender.Image]string
	fontHeight int
}

func (r *shopTradeTestRender) noteDraw(kind string, rect [4]int, text string) {
	r.events = append(r.events, shopTradeDrawEvent{kind, rect, text, r.Data().TextColorPacked()})
}

func (r *shopTradeTestRender) FontHeight(font.Face) int { return r.fontHeight }

func (r *shopTradeTestRender) DrawImageAt(img *noxrender.Image, at image.Point) {
	r.noteDraw(r.images[img], [4]int{at.X, at.Y}, "")
}

func (r *shopTradeTestRender) DrawRectFilledAlpha(x, y, w, h int) {
	r.noteDraw("dim", [4]int{x, y, w, h}, "")
	r.meterRasterTestRenderer.DrawRectFilledAlpha(x, y, w, h)
}

func (r *shopTradeTestRender) DrawStringWrappedUTF16(_ font.Face, units []uint16, rect image.Rectangle, _ noxrender.TextStyle) int {
	r.noteDraw("text", [4]int{rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy()}, string(utf16.Decode(units)))
	return 1
}

func TestShopDrawAgainstGAMEEXE(t *testing.T) {
	const width, height, initialInk = 128, 160, 0x07770777
	const white, yellow = 0x001F7FFF, 0x03E07FE0
	type shopCase struct {
		Mode         uint32
		Window       [2]int32
		Origin, Size [2]int
		Palette      [2]uint32
		Cached       bool
		Scroll, Gold uint32
		Stride       int
		ChangeBounds int
		Bounds       [4]int32
		FontHeight   int
		Clip         [4]int
		Events       []shopTradeDrawEvent
		Ink          uint32
		BoundsAfter  [4]int32
		ClipAfter    [8]int
		ClipFlag     int32
		FrameSHA256  string
	}
	base := shopCase{Palette: [2]uint32{white, yellow}, Stride: width, FontHeight: 12,
		Clip: [4]int{3, 5, 123, 151}, ClipAfter: [8]int{3, 5, 123, 151, 3, 5, 122, 150}, ClipFlag: 1}
	greeting, stock := base, base
	greeting.Mode, greeting.Window = ShopModeGreeting, [2]int32{640, 480}
	greeting.Origin, greeting.Size, greeting.Cached = [2]int{14, 20}, [2]int{115, 92}, true
	greeting.Bounds, greeting.BoundsAfter = [4]int32{11, 24, 117, 142}, [4]int32{11, 24, 117, 142}
	greeting.Ink, greeting.FrameSHA256 = white, "9797ccb0f9e460eadb427df2a8cd7ac746b53a1178e7ffad828dfc9530c4a085"
	greeting.Events = []shopTradeDrawEvent{
		{"base", [4]int{}, "", initialInk}, {"buttons", [4]int{}, "", initialInk},
		{"border", [4]int{}, "", white}, {"text", [4]int{22, 28, 99, 76}, "Cached 안내", white},
	}
	stock.Mode, stock.Window, stock.Gold = ShopModeStock, [2]int32{800, 600}, 50
	stock.Origin, stock.Size = [2]int{8, 13}, [2]int{118, 84}
	stock.Bounds, stock.BoundsAfter = [4]int32{13, 21, 111, 21}, [4]int32{13, 21, 111, 21}
	stock.Ink, stock.FrameSHA256 = yellow, "9f3425775c4165bdbbe98badfbd0da8e275b54e7fddd915bccf3c892057f3dc2"
	stock.Events = []shopTradeDrawEvent{
		{"base", [4]int{160, 120}, "", initialInk}, {"stock", [4]int{160, 120}, "", initialInk},
		{"stripe-even", [4]int{13, 21}, "", initialInk}, {"item", [4]int{38, 46}, "0", initialInk},
		{"text", [4]int{18, 54, 320}, "50", yellow}, {"item", [4]int{88, 46}, "1", yellow},
		{"dim", [4]int{63, 21, 50, 50}, "", yellow}, {"text", [4]int{68, 26, 320}, "2", white},
		{"text", [4]int{68, 54, 320}, "51", yellow}, {"item", [4]int{288, 46}, "2", yellow},
		{"dim", [4]int{263, 21, 50, 50}, "", yellow}, {"text", [4]int{268, 26, 320}, "-2147483648", white},
		{"text", [4]int{268, 54, 320}, "-1", yellow},
	}
	cases := []shopCase{greeting, stock}
	if path := os.Getenv("NOX_ORIGINAL_SHOP_DRAW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE shop fixture")
		}
	}

	r := noxrender.NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	loadRenderTestFonts(t, r.GetFonts())
	render := &shopTradeTestRender{meterRasterTestRenderer: meterRasterTestRenderer{r}, images: make(map[*noxrender.Image]string)}
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	r.SetData(data)
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	root := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	inventory := windows.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, nil)
	inventory.SetID(3806)
	front := clientMeterWindowTestClient{front: &client.Client{GUI: windows}, render: render}
	path := filepath.Join(t.TempDir(), "strings.json")
	const labels = `{"entries":[
		{"id":"guishop.c:SellInstructions","vals":[{"str":"Sell first"}]},
		{"id":"guishop.c:RepairInstructions","vals":[{"str":"Repair first"}]}
	]}`
	if err := os.WriteFile(path, []byte(labels), 0600); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	world := server.NewHigh(nil, nil, sm)
	t.Cleanup(world.Close)

	bounds := memmap.PtrT[[4]int32](0x5D4594, shopStockBoundsOffset_6E0820)
	snapshotImage := memmap.PtrT[[4]int32](0x5D4594, savedImageClipBoundsOffset_713230)
	snapshotPrimitive := memmap.PtrT[[4]int32](0x5D4594, savedPrimitiveClipBoundsOffset_713218)
	snapshotFlag := memmap.PtrInt32(0x5D4594, savedClipFlagOffset_713240)
	display := clientDisplayStorageNative
	oldWidth, oldHeight, oldBounds, oldWindow := display.width, display.height, *bounds, shopWindow
	oldImageClip, oldPrimitiveClip, oldClipFlag := *snapshotImage, *snapshotPrimitive, *snapshotFlag
	oldData, oldSnapshot := currentRenderData_973FA8, renderClipSnapshotActive_713228
	oldClient, oldServer, oldImages, oldBorder := GetClient, GetServer, shopImages, shopTextBorderImage_6E086C
	oldText, oldStock, oldPalette := *shopDialogText, *shopInventoryRuntime, *clientRenderColors
	oldMode, oldGold, oldScroll := clientUIWords.shopMode_6E0918, clientUIWords.localPlayerGold_6D7C2C, clientItemStorageNative.shopScroll
	t.Cleanup(func() {
		display.width, display.height, *bounds, shopWindow = oldWidth, oldHeight, oldBounds, oldWindow
		*snapshotImage, *snapshotPrimitive, *snapshotFlag = oldImageClip, oldPrimitiveClip, oldClipFlag
		currentRenderData_973FA8, renderClipSnapshotActive_713228 = oldData, oldSnapshot
		GetClient, GetServer, shopImages, shopTextBorderImage_6E086C = oldClient, oldServer, oldImages, oldBorder
		*shopDialogText, *shopInventoryRuntime, *clientRenderColors = oldText, oldStock, oldPalette
		clientUIWords.shopMode_6E0918, clientUIWords.localPlayerGold_6D7C2C, clientItemStorageNative.shopScroll = oldMode, oldGold, oldScroll
	})
	SetCurrentRenderData_973FA8(data)
	GetClient = func() Client { return front }
	GetServer = func() Server {
		key := "SellInstructions"
		if clientUIWords.shopMode_6E0918 == ShopModeRepair {
			key = "RepairInstructions"
		}
		render.noteDraw("lookup", [4]int{}, key)
		return clientInformTestServer{core: world}
	}
	shopWindow = root
	images := []**noxrender.Image{&shopImages.base, &shopImages.stockOverlay, &shopImages.sellOverlay, &shopImages.repairOverlay,
		&shopImages.rowStripes[0], &shopImages.rowStripes[1], &shopTextBorderImage_6E086C}
	for i, name := range []string{"base", "stock", "sell", "buttons", "stripe-even", "stripe-odd", "border"} {
		img := noxrender.NewRawImage(0, nil)
		*images[i], render.images[img] = img, name
	}
	clear(shopInventoryRuntime[:])
	coords := [...][2]int{{0, 0}, {0, 1}, {0, 5}, {1, 0}, {1, 1}, {2, 2}, {3, 0}, {8, 0}, {9, 0}}
	counts := [...]uint32{1, 2, 0x80000000, 3, 0xffffffff, 1, 16, 0, 5}
	prices := [...]uint32{50, 51, 0xffffffff, 0, 0x80000000, 0x7fffffff, 300, 0, 12}
	var callbackID byte
	callback := unsafe.Pointer(&callbackID)
	oldDefault := client.ThingDrawDefault
	client.ThingDrawDefault = callback
	t.Cleanup(func() {
		client.ThingDrawDefault = oldDefault
		client.BindDrawGo(callback, nil)
	})
	changeBounds := 0
	client.BindDrawGo(callback, func(_ *noxrender.Viewport, item *client.Drawable) int32 {
		at := item.Pos()
		render.noteDraw("item", [4]int{at.X, at.Y}, strconv.FormatUint(uint64(item.TypeIDVal), 10))
		switch changeBounds {
		case 1:
			bounds[3] = bounds[1] + 34
		case 2:
			bounds[1] += 120
		}
		changeBounds = 0
		return 1
	})
	for i, point := range coords {
		drawable := &client.Drawable{DrawFuncPtr: callback, TypeIDVal: uint32(i)}
		*shopStockAt(point[0], point[1]) = shopStockCell{drawable: drawable, count: counts[i], price: prices[i]}
	}

	canvas := image.Rect(0, 0, width, height)
	pixelBuffer := make([]uint16, (width+1)*height)
	pixelBytes := make([]byte, 2*len(pixelBuffer))
	cached := alloc.InternCString16("Cached 안내")
	differences, pixels, events := 0, 0, 0
	for _, tc := range cases {
		frame := &noximage.Image16{Pix: pixelBuffer[:tc.Stride*height], Stride: tc.Stride, Rect: canvas}
		for i := range frame.Pix {
			frame.Pix[i] = 0x2424
		}
		r.SetPixBuffer(frame)
		data.SetRenderBounds(canvas)
		data.SetImageClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2], tc.Clip[3]))
		data.SetPrimitiveClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2]-1, tc.Clip[3]-1))
		data.SetClip(true)
		data.SetAlphaEnabled(false)
		data.SetAlpha(73)
		data.SetTextColorPacked(initialInk)
		data.SetColor2Packed(0x01230123)
		renderClipSnapshotActive_713228 = 0
		display.width, display.height = tc.Window[0], tc.Window[1]
		inventory.SetPos(image.Pt(tc.Origin[0], tc.Origin[1]))
		inventory.SetSize(image.Pt(tc.Size[0], tc.Size[1]))
		shopDialogText.buy, shopDialogText.sell, shopDialogText.repair = nil, nil, nil
		if tc.Cached {
			shopDialogText.buy, shopDialogText.sell, shopDialogText.repair = cached, cached, cached
		}
		clientUIWords.shopMode_6E0918, clientUIWords.localPlayerGold_6D7C2C, clientItemStorageNative.shopScroll = tc.Mode, tc.Gold, tc.Scroll
		clientRenderColors.white, clientRenderColors.yellow = tc.Palette[0], tc.Palette[1]
		*bounds, changeBounds = tc.Bounds, tc.ChangeBounds
		render.fontHeight, render.events = tc.FontHeight, render.events[:0]
		status := drawClientShop_478970(root, root.DrawData())
		for i, pixel := range frame.Pix {
			binary.LittleEndian.PutUint16(pixelBytes[2*i:], pixel)
		}
		hash := sha256.Sum256(pixelBytes[:2*len(frame.Pix)])
		clip, primitive := data.ImageClipBounds(), data.PrimitiveClipBounds()
		clipAfter := [8]int{clip.Min.X, clip.Min.Y, clip.Max.X, clip.Max.Y, primitive.Min.X, primitive.Min.Y, primitive.Max.X, primitive.Max.Y}
		matchedPixels := hex.EncodeToString(hash[:]) == tc.FrameSHA256
		matchedEvents := slices.Equal(render.events, tc.Events)
		pixels, events = pixels+len(frame.Pix), events+len(tc.Events)
		if status == 1 && matchedPixels && matchedEvents && *bounds == tc.BoundsAfter &&
			clipAfter == tc.ClipAfter && data.ClipFlag() == tc.ClipFlag && data.TextColorPacked() == tc.Ink {
			continue
		}
		differences++
		if differences <= 3 {
			t.Logf("mode=%d scroll=%d bounds=%v change=%d pixels=%t events=%t ink=%08x want %08x bounds=%v want %v clip=%v want %v",
				tc.Mode, tc.Scroll, tc.Bounds, tc.ChangeBounds, matchedPixels, matchedEvents, data.TextColorPacked(), tc.Ink,
				*bounds, tc.BoundsAfter, clipAfter, tc.ClipAfter)
			t.Logf("got %v, want %v", render.events, tc.Events)
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d shop draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d shop draws, %d draw events and %d pixel words", len(cases), events, pixels)
}
