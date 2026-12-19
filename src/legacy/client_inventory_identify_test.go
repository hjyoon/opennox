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
	"testing"
	"unsafe"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestInventoryIdentifyTitleStaysBeforeAmmoTypes(t *testing.T) {
	const titleUnits = 260
	var storage struct {
		title       [titleUnits]uint16
		arrow, bolt uint32
	}
	storage.arrow, storage.bolt = 0x12345678, 0x87654321
	prefix := [258]uint16{}
	for i := range len(prefix) - 1 {
		prefix[i] = 'A'
	}
	name := [...]uint16{0xd83d, 'B', 'C', 'D', 0}
	startIdentifyTitle_4629A4(&storage.title, &prefix[0])
	end := alloc.StrLenS(storage.title[:titleUnits-1])
	alloc.StrCopyZero16P(storage.title[end:], &name[0])

	if !slices.Equal(storage.title[257:], []uint16{' ', 0xd83d, 0}) {
		t.Fatalf("title tail = %04x, want space, original code unit and terminator", storage.title[257:])
	}
	if storage.arrow != 0x12345678 || storage.bolt != 0x87654321 {
		t.Fatalf("projectile types changed to %08x and %08x", storage.arrow, storage.bolt)
	}
}

type inventoryIdentifyClient struct {
	Client
	client *client.Client
	render inventoryIdentifyRender
}

func (c *inventoryIdentifyClient) Cli() *client.Client               { return c.client }
func (c *inventoryIdentifyClient) R2() Render2                       { return &c.render }
func (*inventoryIdentifyClient) GetMousePos() image.Point            { return image.Pt(100, 100) }
func (*inventoryIdentifyClient) Nox_client_setCursorType(gui.Cursor) {}

type inventoryIdentifyRender struct {
	Render2
	data noxrender.RenderData
}

func (r *inventoryIdentifyRender) Data() *noxrender.RenderData                         { return &r.data }
func (*inventoryIdentifyRender) DrawRectFilledOpaquePacked(int, int, int, int, uint32) {}

func TestInventoryIdentify4627F0ReloadsItemAfterListCallbacks(t *testing.T) {
	stringsPath := filepath.Join(t.TempDir(), "strings.json")
	data := `{"lang":8,"entries":[
		{"id":"guiinv.c:IdentifyItem","vals":[{"str":"Details"}]},
		{"id":"guiinv.c:IdentifyDurability","vals":[{"str":"durability %d/%d"}]},
		{"id":"guiinv.c:IdentifyWeight","vals":[{"str":"weight %d"}]}]}`
	if err := os.WriteFile(stringsPath, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	strings := strman.New()
	if err := strings.ReadJSON(stringsPath); err != nil {
		t.Fatal(err)
	}
	world := server.NewHigh(nil, nil, strings)
	t.Cleanup(world.Close)
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 200, nil)
	g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 100, 15, nil).SetID(inventoryIdentifyTitleID)
	preview := g.NewWindowRaw(root, gui.StatusEnabled, 0, 20, 40, 40, nil)
	preview.SetID(inventoryIdentifyImageID)

	front := &inventoryIdentifyClient{client: &client.Client{GUI: g}}
	things := &front.client.Things
	things.Nox_things_free_44C580_B()
	t.Cleanup(things.Nox_things_free_44C580_B)
	for _, name := range []string{"Described", "Shown"} {
		encoded, _ := alloc.Make([]byte(nil), len(name)+2)
		encoded[0] = byte(len(name))
		copy(encoded[1:], name)
		file := binfile.NewMemFile(unsafe.Pointer(&encoded[0]), len(encoded))
		err := things.ReadType(file, nil)
		file.Free()
		if err != nil {
			t.Fatal(err)
		}
	}
	things.TypeByInd(1).Desc = alloc.InternCString16("live description")
	things.TypeByInd(2).PrettyImage = 0x4592

	title := inventoryIdentifyTitleBuffer_6D7E68()
	oldTitle, oldOwner, oldFlags := *title, inventoryWindowOwner.identify, noxflags.GetGame()
	oldSelection, oldLast := inventoryIdentifyItem_6D7E60, inventoryIdentifyLastItem_6D7E64
	oldClient, oldServer, oldFactory := GetClient, GetServer, clientItemTooltipDepsFactory_4BF050
	t.Cleanup(func() {
		*title, inventoryWindowOwner.identify = oldTitle, oldOwner
		inventoryIdentifyItem_6D7E60, inventoryIdentifyLastItem_6D7E64 = oldSelection, oldLast
		GetClient, GetServer, clientItemTooltipDepsFactory_4BF050 = oldClient, oldServer, oldFactory
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	GetClient = func() Client { return front }
	GetServer = func() Server { return &netClientSendTestServer{srv: world} }
	var scratch, empty uint16
	clientItemTooltipDepsFactory_4BF050 = func() clientItemTooltipDeps_4BF050 {
		return clientItemTooltipDeps_4BF050{scratch: &scratch, initial: &empty, copyText: copyLegacyWide,
			prettyName: func(uint32) *uint16 { return alloc.InternCString16("initial selection") }}
	}
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeCoop)
	inventoryWindowOwner.identify = root
	initial := &client.Drawable{ItemDurability: 1, ItemMaxDurability: 3, Weight: 2}
	worn := &client.Drawable{ItemDurability: 4, ItemMaxDurability: 9, Weight: 6}
	described := &client.Drawable{TypeIDVal: 1, Weight: 23}
	shown := &client.Drawable{TypeIDVal: 2}
	inventoryIdentifyItem_6D7E60, inventoryIdentifyLastItem_6D7E64 = initial, nil
	var rows []string
	list := g.NewWindowRaw(root, gui.StatusEnabled, 0, 60, 200, 140, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		switch event.EventCode() {
		case gui.EventListClear:
			inventoryIdentifyItem_6D7E60 = worn
		case gui.EventListAddText:
			ptr := event.(interface{ EventArg1Pointer() unsafe.Pointer }).EventArg1Pointer()
			text := alloc.GoString16((*uint16)(ptr))
			if text != "" {
				rows = append(rows, text)
			}
			switch text {
			case "durability 4/9":
				inventoryIdentifyItem_6D7E60 = described
			case "live description":
				inventoryIdentifyItem_6D7E60 = shown
			}
		}
		return nil
	})
	list.SetID(inventoryIdentifyListID)
	drawInventoryIdentify_4627F0(0, 0)
	if !slices.Equal(rows, []string{"durability 4/9", "weight 23", "live description"}) {
		t.Fatalf("item description rows came from stale selections: %q", rows)
	}
	if image := uintptr(preview.DrawData().BgImageHnd); image != 0x4592 {
		t.Fatalf("item image = %#x, want %#x", image, 0x4592)
	}
}

type inventoryIdentifyPanelTestClient struct {
	clientMeterWindowTestClient
	mouse  image.Point
	cursor gui.Cursor
}

func (c *inventoryIdentifyPanelTestClient) GetMousePos() image.Point               { return c.mouse }
func (c *inventoryIdentifyPanelTestClient) Nox_client_setCursorType(id gui.Cursor) { c.cursor = id }

func TestInventoryIdentifyPanelAgainstGAMEEXE(t *testing.T) {
	const width, height = 128, 160
	type identifyCase struct {
		Point, Mouse  [2]int
		Stride        int
		Clip, Rect    [4]int
		Palette, Shop [2]uint32
		Occupied      bool
		Cursor        gui.Cursor
		Ink, Fill     uint32
		FrameSHA256   string
	}
	cases := []identifyCase{{
		Point: [2]int{4, 12}, Mouse: [2]int{254, 63}, Stride: 129, Clip: [4]int{22, 20, 101, 88},
		Rect: [4]int{15, 27, 200, 200}, Palette: [2]uint32{0x001F7FFF, 0x7C0003E0}, Shop: [2]uint32{1, 2},
		Occupied: true, Cursor: gui.CursorIdentify, Ink: 0x001F7FFF, Fill: 0x7C0003E0,
		FrameSHA256: "9b345004ea0ac6c785959679cbc6460c8a45affa9c602a0044d81aa4b7ccc519",
	}}
	if path := os.Getenv("NOX_ORIGINAL_INVENTORY_IDENTIFY_PANEL"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE inventory identify panel fixture")
		}
	}

	render := &inventoryPackedTestRenderer{meterRasterTestRenderer: meterRasterTestRenderer{noxrender.NewRender(nil, nil)}}
	t.Cleanup(render.Part.Free)
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(data)
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	panel := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 200, nil)
	front := &inventoryIdentifyPanelTestClient{clientMeterWindowTestClient: clientMeterWindowTestClient{render: render}}
	bounds := [...]*[4]int32{
		memmap.PtrT[[4]int32](0x587000, inventoryDollBoundsOffset_5A8490),
		memmap.PtrT[[4]int32](0x587000, inventoryStorageBoundsOffset_5A84A0),
		memmap.PtrT[[4]int32](0x587000, inventoryReservedColumnBoundsOffset_5A84B0),
		memmap.PtrT[[4]int32](0x5D4594, shopStockBoundsOffset_6E0820),
	}
	stockBounds := [...][4]int32{{11, 15, 210, 214}, {314, 13, 513, 162}, {254, 13, 313, 162}, {500, 10, 600, 110}}
	var oldBounds [len(bounds)][4]int32
	for i, rect := range bounds {
		oldBounds[i], *rect = *rect, stockBounds[i]
	}
	oldPanel, oldPalette, oldClient := inventoryWindowOwner.panel, *clientRenderColors, GetClient
	oldItem, oldLast := inventoryIdentifyItem_6D7E60, inventoryIdentifyLastItem_6D7E64
	oldShopActive, oldShopMode := clientUIWords.shopActive_6E0914, clientUIWords.shopMode_6E0918
	t.Cleanup(func() {
		for i, rect := range bounds {
			*rect = oldBounds[i]
		}
		inventoryWindowOwner.panel, *clientRenderColors, GetClient = oldPanel, oldPalette, oldClient
		inventoryIdentifyItem_6D7E60, inventoryIdentifyLastItem_6D7E64 = oldItem, oldLast
		clientUIWords.shopActive_6E0914, clientUIWords.shopMode_6E0918 = oldShopActive, oldShopMode
	})
	GetClient = func() Client { return front }
	inventoryWindowOwner.panel = panel

	canvas := image.Rect(0, 0, width, height)
	payload := make([]byte, 2*(width+1)*height)
	item := new(client.Drawable)
	differences, checkedPixels := 0, 0
	for _, tc := range cases {
		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*height), Stride: tc.Stride, Rect: canvas}
		for i := range frame.Pix {
			frame.Pix[i] = 0x2424
		}
		render.SetPixBuffer(frame)
		render.rects = render.rects[:0]
		data.SetRenderBounds(canvas)
		data.SetRenderClipRect_49F6F0(image.Pt(tc.Clip[0], tc.Clip[1]), image.Pt(tc.Clip[2]-tc.Clip[0], tc.Clip[3]-tc.Clip[1]))
		data.SetClip(true)
		data.SetAlphaEnabled(false)
		data.SetAlpha(73)
		data.SetTextColorPacked(0x07770777)
		data.SetColor2Packed(0x01230123)
		clientRenderColors.white, clientRenderColors.black = tc.Palette[0], tc.Palette[1]
		clientUIWords.shopActive_6E0914, clientUIWords.shopMode_6E0918 = tc.Shop[0], tc.Shop[1]
		inventoryIdentifyItem_6D7E60, inventoryIdentifyLastItem_6D7E64 = nil, nil
		if tc.Occupied {
			inventoryIdentifyItem_6D7E60, inventoryIdentifyLastItem_6D7E64 = item, item
		}
		x, y := tc.Point[0], tc.Point[1]
		panel.SetPos(image.Pt(x, y))
		front.mouse, front.cursor = image.Pt(x+tc.Mouse[0], y+tc.Mouse[1]), -1
		result := drawInventoryIdentify_4627F0(x, y)
		for i, pixel := range frame.Pix {
			binary.LittleEndian.PutUint16(payload[2*i:], pixel)
		}
		sum := sha256.Sum256(payload[:2*len(frame.Pix)])
		checkedPixels += len(frame.Pix)
		rect := inventoryPackedRect{"fill", tc.Rect, tc.Fill, false, 73}
		position := result == uintptr(unsafe.Pointer(inventoryIdentifyItem_6D7E60))
		pixels := hex.EncodeToString(sum[:]) == tc.FrameSHA256
		if position && pixels && front.cursor == tc.Cursor && len(render.rects) == 1 && render.rects[0] == rect &&
			data.TextColorPacked() == tc.Ink && data.Color2Packed() == tc.Fill {
			continue
		}
		differences++
		if differences <= 6 {
			t.Logf("mouse %v shop %v: cursor %d want %d, position=%t pixels=%t, draw %v want %v, colors %08x/%08x want %08x/%08x",
				tc.Mouse, tc.Shop, front.cursor, tc.Cursor, position, pixels, render.rects, rect,
				data.TextColorPacked(), data.Color2Packed(), tc.Ink, tc.Fill)
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d inventory identify panel draws differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d inventory identify panel draws and cursor updates over %d pixel words", len(cases), checkedPixels)
}
