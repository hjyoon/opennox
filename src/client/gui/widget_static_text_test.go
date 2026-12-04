package gui

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestStaticTextRetainsGoBufferWhileDisplayed(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	initial := [...]uint16{'a', 0}
	draw := WindowData{Style: StyleStaticText}
	win := g.NewStaticTextRaw(nil, StatusEnabled, 0, 0, 200, 60, &draw, &StaticTextData{Text: &initial[0], Center: 1, Glow: 2})
	data := (*StaticTextData)(win.WidgetData)
	if data.Text != &initial[0] || data.Center != 1 || data.Glow != 2 {
		t.Fatalf("static text lost its initial buffer or layout fields: %+v", data)
	}
	replacement := [...]uint16{'b', 0}
	win.DispatchWindowMessage(AsWindowPointerEvent(eventStaticTextSetText, unsafe.Pointer(&replacement[0]), 0))
	runtime.GC()
	replacement[0] = 'c'
	if data.Text != &replacement[0] || alloc.GoString16(data.Text) != "c" {
		t.Fatalf("static text lost its live buffer: %p, %q", data.Text, alloc.GoString16(data.Text))
	}
	win.DispatchWindowMessage(&StaticTextSetText{})
	if data.Text != nil {
		t.Fatal("clearing static text retained its previous buffer")
	}
	win.DispatchWindowMessage(AsWindowPointerEvent(eventStaticTextSetText, unsafe.Pointer(&replacement[0]), 0))
	win.Destroy()
	g.FreeDestroyed()
	if alloc.TryFreePtr(unsafe.Pointer(data)) {
		t.Fatal("destroyed static text still owns its native record")
	}
	runtime.GC()
}
