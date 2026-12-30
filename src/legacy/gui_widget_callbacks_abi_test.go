//go:build cgo

package legacy

import (
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"image"
	"image/color"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// The 32-bit C draw callbacks use the client's renderer directly. Supply the
// same software renderer to the owning GUI and client on both architectures.
// Unused root-renderer extensions still fail if unexpectedly called.
type widgetCallbackUnusedRender interface {
	SetFullRenderClip_437290()
	SetColorMultAndIntensityRGB(cr, cg, cb byte) byte
	DrawCircleSegment_4AE6F0(cx, cy, rad, ang int, cl color.Color)
	DrawImageAt(img *noxrender.Image, pos image.Point)
	ClipToCroppedSpriteBottom_49F7C0()
}

type widgetCallbackRender struct {
	*noxrender.NoxRender
	widgetCallbackUnusedRender
}

type widgetCallbackClient struct {
	Client
	cli    *client.Client
	render *widgetCallbackRender
}

func (c *widgetCallbackClient) Cli() *client.Client { return c.cli }
func (c *widgetCallbackClient) R2() Render2         { return c.render }

type widgetCallbackServer struct {
	Server
	srv *server.Server
}

func (s *widgetCallbackServer) S() *server.Server { return s.srv }

func newWidgetCallbackGUI(t *testing.T) *gui.GUI {
	t.Helper()
	data, free := noxrender.NewRenderDataHigh()
	r := noxrender.NewRender(nil, nil)
	r.SetData(data)
	r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))
	g := gui.NewHigh(r)
	c := &widgetCallbackClient{cli: &client.Client{GUI: g}, render: &widgetCallbackRender{NoxRender: r}}
	s := server.NewHigh(nil, nil, strman.New())
	oldClient, oldServer := GetClient, GetServer
	GetClient = func() Client { return c }
	GetServer = func() Server { return &widgetCallbackServer{srv: s} }
	t.Cleanup(func() { GetClient = oldClient; GetServer = oldServer; s.Close(); free() })
	return g
}

func requireNativeWindowAddress(t *testing.T, win *gui.Window) {
	t.Helper()
	if unsafe.Sizeof(uintptr(0)) > 4 && uintptr(win.C()) <= math.MaxUint32 {
		t.Fatalf("test window address = %p, want a pointer above the PE32 range", win.C())
	}
}

func TestWindowConstructorUsesNativeCallbackABI(t *testing.T) {
	g := newWidgetCallbackGUI(t)
	defer g.DestroyAll()

	win, calls := cfixture.WindowWithInitializerC()
	if win == nil || calls != 1 {
		t.Fatalf("constructor window = %p, initializer calls = %d", win, calls)
	}
	requireNativeWindowAddress(t, win)
	addr := uintptr(win.C())
	response := win.DispatchWindowMessage(&gui.RawEvent{Event: 0x5005, Arg1: addr, Arg2: ^addr})
	if response == nil || response.EventRespC() != addr {
		t.Fatalf("constructor callback response = %v, want address %#x", response, addr)
	}
	if got := g2ServerEvent((*nox_window)(win.C()), 0x5005, addr, ^addr); got != addr {
		t.Fatalf("server window event response = %#x, want address %#x", got, addr)
	}

	if !cfixture.WindowSetSignedProcC(win) {
		t.Fatal("C setters did not store the signed event callback in both slots")
	}
	event := &gui.RawEvent{Event: 0x5005, Arg1: addr, Arg2: ^addr}
	for _, call := range []func(gui.WindowEvent) gui.WindowEventResp{win.DispatchInputEvent, win.DispatchWindowMessage} {
		got := call(event)
		if got == nil || gui.EventRespInt(got) != -3 || got.EventRespC() != 0xfffffffd {
			t.Fatalf("signed event callback response = %v, want C int -3", got)
		}
	}
}

func TestWindowCallbackSettersRejectNullThroughC(t *testing.T) {
	if !cfixture.WindowNullSettersC() {
		t.Fatal("a window callback setter did not return -2 for a null window")
	}
}

func TestWindowChildLookup46B0C0UsesGlobalRoot(t *testing.T) {
	g := newWidgetCallbackGUI(t)
	defer g.DestroyAll()
	id := int32(-7)
	if found := cfixture.WindowChildByIDC(nil, id); found != nil {
		t.Fatalf("empty global lookup = %p", found)
	}
	older := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	first := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 8, 8, nil)
	last := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 8, 8, nil)
	for _, win := range []*gui.Window{older, first, last} {
		win.SetID(uint(int(id)))
	}
	requireNativeWindowAddress(t, last)
	if found := cfixture.WindowChildByIDC(nil, id); found != last {
		t.Fatalf("global lookup = %p, want last child %p", found, last)
	}
	if found := cfixture.WindowChildByIDC(older, id); found != older {
		t.Fatalf("explicit root lookup = %p, want %p", found, older)
	}
	if found := cfixture.WindowChildByIDC(nil, 900); found != nil {
		t.Fatalf("missing ID returned %p", found)
	}
	root.Destroy()
	g.FreeDestroyed()
	if found := cfixture.WindowChildByIDC(nil, id); found != older {
		t.Fatalf("lookup after root cleanup = %p, want %p", found, older)
	}
}

func TestServerOptionsChildLookupKeepsGoOwnedWindow(t *testing.T) {
	child := new(gui.Window)
	child.SetID(71)
	root := &gui.Window{LastChildPtr: child}
	if found := asWindow(g2ServerChild((*nox_window)(root.C()), 71)); found != child {
		t.Fatalf("server options child = %p, want Go-owned child %p", found, child)
	}
}

func TestWindowDrawAndTooltipNativeABI(t *testing.T) {
	g := newWidgetCallbackGUI(t)
	defer g.DestroyAll()

	win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 120, 20, nil)
	requireNativeWindowAddress(t, win)
	if !cfixture.WindowSetDrawAndTooltipC(win) {
		t.Fatal("C setter did not store the draw and tooltip procedure addresses")
	}
	win.Draw()
	if got := cfixture.WindowCallbackStateC(win); got != 1 {
		t.Fatalf("draw callback did not receive its window data: %d", got)
	}
	win.TooltipFunc(0x80010003)
	if got := cfixture.WindowCallbackStateC(win); got != 2 {
		t.Fatalf("tooltip callback did not receive its native arguments: %d", got)
	}
}

func TestEditEventCallbackPreservesNativeWindowPointer(t *testing.T) {
	g := newWidgetCallbackGUI(t)
	defer g.DestroyAll()

	parent := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	draw := gui.WindowData{Window: parent, Style: gui.StyleEntryField}
	win := gui.NewEntryFieldRaw(g, parent, gui.StatusEnabled, 0, 0, 120, 20, &draw, &gui.EntryFieldData{TextCapacity: 32})
	if win == nil {
		t.Fatal("NewEntryFieldRaw returned nil")
	}
	requireNativeWindowAddress(t, win)

	// This is the exact event and packed cursor position from the reported
	// crash. The PE32 implementation faulted while reading window offset 44.
	if got := cfixture.EditEventCallbackC(win, 17, 0x005c0210, 0); got != 1 {
		t.Fatalf("edit callback response = %d, want 1", got)
	}
	if got, want := cfixture.EditPreCallbackC(win, 0x401d, 0, 0), uintptr(win.WidgetData); got != want {
		t.Fatalf("edit data pointer = %#x, want %#x", got, want)
	}
	if got := cfixture.EditDrawCallbackC(win); got != 1 {
		t.Fatalf("edit draw callback response = %d, want 1", got)
	}

	cDraw := gui.WindowData{Window: parent, Style: gui.StyleEntryField}
	cWin := cfixture.EditConstructorC(parent, &cDraw, &gui.EntryFieldData{TextCapacity: 32})
	if cWin == nil {
		t.Fatal("C entry-field constructor returned nil")
	}
	requireNativeWindowAddress(t, cWin)
	if got, want := cfixture.EditPreCallbackC(cWin, 0x401d, 0, 0), uintptr(cWin.WidgetData); got != want {
		t.Fatalf("C entry-field data pointer = %#x, want %#x", got, want)
	}
	got := cWin.DispatchWindowMessage(gui.AsWindowEvent(0x401d, 0, 0))
	if want := uintptr(cWin.WidgetData); got == nil || got.EventRespC() != want {
		t.Fatalf("installed entry-field data pointer = %v, want %#x", got, want)
	}
}

func TestListBoxCallbacksPreserveNativePointers(t *testing.T) {
	for _, multi := range []bool{false, true} {
		t.Run(map[bool]string{false: "single", true: "multi"}[multi], func(t *testing.T) {
			g := newWidgetCallbackGUI(t)
			defer g.DestroyAll()

			parent := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			draw := gui.WindowData{Window: parent, Style: gui.StyleScrollListBox | gui.StyleMouseTrack}
			opts := gui.ScrollListBoxData{Capacity: 4, LineHeight: 10}
			if multi {
				opts.MultiSelect = 1
			}
			win := gui.NewScrollListBoxRaw(g, parent, gui.StatusEnabled, 10, 20, 120, 60, &draw, &opts)
			if win == nil {
				t.Fatal("NewScrollListBoxRaw returned nil")
			}
			requireNativeWindowAddress(t, win)

			text := alloc.InternCString16("alpha")
			if got := cfixture.ListBoxPreCallbackC(win, 0x400d, uintptr(unsafe.Pointer(text)), ^uintptr(0)); got != 1 {
				t.Fatalf("add-line callback response = %d, want 1", got)
			}
			gotText := cfixture.ListBoxPreCallbackC(win, 0x4016, 0, 0)
			if gotText == 0 || alloc.GoString16((*uint16)(unsafe.Pointer(gotText))) != "alpha" {
				t.Fatalf("item text pointer = %#x, want alpha", gotText)
			}
			if unsafe.Sizeof(uintptr(0)) > 4 && gotText <= math.MaxUint32 {
				t.Fatalf("item text pointer = %#x, want a native-width address", gotText)
			}
			if got := cfixture.ListBoxEventCallbackC(win, multi, 17, 0x005c0210, 0); got != 1 {
				t.Fatalf("list-box callback response = %d, want 1", got)
			}

			// The legacy initializer used to reinstall PE32 draw and event
			// callbacks. It must retain the native Go callbacks instead.
			cfixture.ListBoxInitCallbackC(win, &opts)
			win.Draw()
		})
	}
}

func TestListBoxCInputUsesSuppliedMode4A3C00(t *testing.T) {
	g := newWidgetCallbackGUI(t)
	defer g.DestroyAll()
	draw := gui.WindowData{Style: gui.StyleScrollListBox}
	win := gui.NewScrollListBoxRaw(g, nil, gui.StatusEnabled, 10, 20, 120, 60, &draw,
		&gui.ScrollListBoxData{Capacity: 4, LineHeight: 10, MultiSelect: 1})
	if win == nil {
		t.Fatal("could not create list box")
	}
	requireNativeWindowAddress(t, win)
	gui.AddScrollListBoxLine(win, "a")
	gui.AddScrollListBoxLine(win, "b")
	data := (*gui.ScrollListBoxData)(win.WidgetData)
	keyWord := uintptr(keybind.KeyDown)
	event := gui.AsWindowEvent(gui.EventKeyPress, keyWord, gui.KeyPressWord)

	cfixture.ListBoxInitCallbackC(win, &gui.ScrollListBoxData{})
	if got := gui.EventRespInt(win.DispatchInputEvent(event)); got != 1 || gui.ScrollListBoxSelection(win) != 0 {
		t.Errorf("initializer with single options: response %d, selected %d", got, gui.ScrollListBoxSelection(win))
	}
	if data.MultiSelect != 1 {
		t.Error("initializer changed the attached list data")
	}
	if got := cfixture.ListBoxEventCallbackC(win, false, gui.EventKeyPress, keyWord, gui.KeyPressWord); got != 1 || gui.ScrollListBoxSelection(win) != 1 {
		t.Errorf("named single callback: response %d, selected %d", got, gui.ScrollListBoxSelection(win))
	}
	data.MultiSelect = 0
	if got := cfixture.ListBoxEventCallbackC(win, true, gui.EventKeyPress, keyWord, gui.KeyPressWord); got != 0 {
		t.Errorf("named multiple callback returned %d, want 0", got)
	}
	cfixture.ListBoxInitCallbackC(win, &gui.ScrollListBoxData{MultiSelect: 0x80000000})
	if got := gui.EventRespInt(win.DispatchInputEvent(event)); got != 0 {
		t.Errorf("initializer with multiple options returned %d, want 0", got)
	}
	cfixture.ListBoxInitCallbackC(win, nil)
	if got := gui.EventRespInt(win.DispatchInputEvent(event)); got != 1 {
		t.Errorf("initializer with nil options returned %d, want 1 from the attached mode", got)
	}
}

func TestWindowResizeNativeUsesOriginalDWords46AB20(t *testing.T) {
	g := newWidgetCallbackGUI(t)
	defer g.DestroyAll()
	win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 1, 1, nil)
	requireNativeWindowAddress(t, win)
	win.SetOffs(image.Pt(math.MaxInt32-4, -2))
	var notifications int
	win.SetMessageProc(func(w *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() != gui.EventWindowResized {
			return nil
		}
		notifications++
		width, height := event.EventArgsC()
		if w != win || w.Size() != image.Pt(6, -4) || w.End() != image.Pt(math.MinInt32+1, -6) || width != 6 || height != 0xfffffffc {
			t.Errorf("resize saw owner %p, size %v, end %v, words %#x %#x", w, w.Size(), w.End(), width, height)
		}
		return gui.RawEventResp(1)
	})
	if status := windowResizeNativeCall(win.C(), 6, -4); status != 0 || notifications != 1 {
		t.Errorf("resize returned %d with %d notifications", status, notifications)
	}
	if status := windowResizeNativeCall(nil, 6, -4); status != -2 {
		t.Errorf("nil resize returned %d, want -2", status)
	}
}

func TestInputConfigCallbacksPreserveNativeWindowPointer(t *testing.T) {
	for _, shell := range []bool{false, true} {
		t.Run(map[bool]string{false: "in_game", true: "shell"}[shell], func(t *testing.T) {
			g := newWidgetCallbackGUI(t)
			defer g.DestroyAll()

			parent := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			draw := gui.WindowData{Window: parent, Style: gui.StyleScrollListBox | gui.StyleMouseTrack}
			win := gui.NewScrollListBoxRaw(
				g, parent, gui.StatusEnabled, 10, 20, 120, 60, &draw,
				&gui.ScrollListBoxData{Capacity: 4, LineHeight: 10},
			)
			if win == nil {
				t.Fatal("NewScrollListBoxRaw returned nil")
			}
			requireNativeWindowAddress(t, win)

			// Event 17 makes the list callback inspect the native Window, while
			// the control callback immediately reads its native widget data.
			if got := cfixture.InputConfigListCallbackC(win, shell, 17, 0x005c0210, 0); got != 1 {
				t.Fatalf("list callback response = %d, want 1", got)
			}
			if got := cfixture.InputConfigControlCallbackC(win, shell, 17, 0x005c0210, 0); got != 0 {
				t.Fatalf("control callback response = %d, want 0", got)
			}
		})
	}
}
