package legacy

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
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

func (r *inventoryIdentifyRender) Data() *noxrender.RenderData                        { return &r.data }
func (*inventoryIdentifyRender) DrawRectFilledOpaque(int, int, int, int, color.Color) {}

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
