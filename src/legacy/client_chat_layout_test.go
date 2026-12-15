package legacy

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type clientChatLayoutClient struct {
	Client
	client *client.Client
	render clientChatLayoutRender
}

func (c *clientChatLayoutClient) Cli() *client.Client { return c.client }
func (c *clientChatLayoutClient) R2() Render2         { return &c.render }

type clientChatLayoutRender struct {
	Render2
	fonts noxrender.RenderFonts
}

func (r *clientChatLayoutRender) GetFonts() *noxrender.RenderFonts { return &r.fonts }

func TestClientChatWindowUsesOriginalCenteredEntryDraw(t *testing.T) {
	g := gui.NewHigh(nil)
	settings := clientChatSettings_6D853C()
	display := clientDisplayStorageNative
	oldRoot, oldEntry, oldSettings := clientChatRoot, clientChatEntry, *settings
	oldActive, oldWidth, oldHeight := *clientChatActive_6D8538, display.width, display.height
	oldClient, oldLoader := GetClient, Nox_new_window_from_file
	t.Cleanup(func() {
		g.DestroyAll()
		clientChatRoot, clientChatEntry, *settings = oldRoot, oldEntry, oldSettings
		*clientChatActive_6D8538, display.width, display.height = oldActive, oldWidth, oldHeight
		GetClient, Nox_new_window_from_file = oldClient, oldLoader
	})
	display.width, display.height = 640, 480
	front := &clientChatLayoutClient{client: &client.Client{GUI: g}}
	GetClient = func() Client { return front }
	Nox_new_window_from_file = func(name string, proc gui.WindowFunc) *gui.Window {
		if name != "GuiChat.wnd" {
			t.Fatalf("unexpected chat window %q", name)
		}
		root := g.NewWindowRaw(nil, gui.StatusAbove|gui.StatusHidden|gui.StatusEnabled, 0, 0, 320, 20, proc)
		data := gui.WindowData{Style: gui.StyleEntryField}
		entry := gui.NewEntryFieldRaw(g, root, gui.StatusEnabled|gui.StatusOneLine, 0, 0, 320, 20, &data, &gui.EntryFieldData{TextCapacity: 250})
		entry.SetID(clientChatEntryID)
		return root
	}

	if CreateClientChatWindow_46A730() == nil {
		t.Fatal("failed to create chat window")
	}
	if pos := clientChatRoot.Offs(); pos != image.Pt(320, 320) {
		t.Fatalf("unexpected chat anchor %v", pos)
	}
	clientChatRoot.ShowModal()
	clientChatEntry.Draw()
	if pos, size := clientChatEntry.GlobalPos(), clientChatEntry.Size(); pos != image.Pt(270, 320) || size != image.Pt(100, 20) {
		t.Fatalf("chat entry drew at %v with size %v, want (270,320) and (100,20)", pos, size)
	}
	if g.Focused() != clientChatEntry {
		t.Fatal("chat entry did not receive focus before drawing")
	}
}
