package legacy

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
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

func TestClientChatEscapeDelegates46A7E0(t *testing.T) {
	g := gui.NewHigh(nil)
	hidden := memmap.PtrUint32(0x5D4594, InGameHUDHiddenOffset_6E0174)
	oldClient, oldRoot, oldEntry := GetClient, clientChatRoot, clientChatEntry
	oldHidden, oldActive := *hidden, *clientChatActive_6D8538
	oldFade, oldModal := Nox_video_inFadeTransition_44E0D0, CancelModalDialog_44A4E0
	t.Cleanup(func() {
		g.DestroyAll()
		GetClient, clientChatRoot, clientChatEntry = oldClient, oldRoot, oldEntry
		*hidden, *clientChatActive_6D8538 = oldHidden, oldActive
		Nox_video_inFadeTransition_44E0D0, CancelModalDialog_44A4E0 = oldFade, oldModal
	})
	front := &clientChatLayoutClient{client: &client.Client{GUI: g}}
	GetClient = func() Client { return front }
	clientChatRoot = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 320, 20, nil)
	clientChatEntry = g.NewWindowRaw(clientChatRoot, gui.StatusEnabled, 0, 0, 320, 20, nil)
	clientChatEntry.SetInputProc(handleClientChatEntry_46A7E0)
	clientChatRoot.StackPush()
	*clientChatActive_6D8538 = 1
	var fading, checks, cancels int
	Nox_video_inFadeTransition_44E0D0 = func() int { checks++; return fading }
	CancelModalDialog_44A4E0 = func() int { cancels++; return 1 }
	for _, step := range []struct {
		word            uintptr
		hide            uint32
		fade            int
		closed          bool
		checks, cancels int
	}{
		{1, 0, 0, false, 0, 0},
		{2, 1, 0, false, 0, 0},
		{2, 0, 1, false, 1, 0},
		{2, 0, 0, true, 2, 0},
		// A late key press delivered to the same entry reaches the modal.
		{2, 0, 0, true, 3, 1},
	} {
		*hidden, fading = step.hide, step.fade
		got := clientChatEntry.DispatchInputEvent(gui.AsWindowEvent(gui.EventKeyPress, 1, step.word))
		if gui.EventRespInt(got) != 1 || clientChatRoot.GetFlags().IsHidden() != step.closed ||
			(*clientChatActive_6D8538 == 0) != step.closed || checks != step.checks || cancels != step.cancels {
			t.Fatalf("after %+v: response %v, active %d, fade checks %d, modal cancels %d", step, got, *clientChatActive_6D8538, checks, cancels)
		}
	}
}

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
