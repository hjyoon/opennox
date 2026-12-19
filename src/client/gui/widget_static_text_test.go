package gui

import (
	"image"
	"runtime"
	"slices"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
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
	win.DispatchWindowMessage(AsWindowPointerEvent(EventStaticTextSetText, unsafe.Pointer(&replacement[0]), 0))
	runtime.GC()
	replacement[0] = 'c'
	if data.Text != &replacement[0] || alloc.GoString16(data.Text) != "c" {
		t.Fatalf("static text lost its live buffer: %p, %q", data.Text, alloc.GoString16(data.Text))
	}
	win.DispatchWindowMessage(AsWindowPointerEvent(EventStaticTextSetText, nil, 1))
	if data.Text != &replacement[0] {
		t.Fatal("a null native text argument replaced the displayed buffer")
	}

	empty := [1]uint16{}
	win.DispatchWindowMessage(AsWindowPointerEvent(EventStaticTextSetText, unsafe.Pointer(&empty[0]), 0))
	response := win.DispatchWindowMessage(AsWindowEvent(eventStaticTextGetText, 17, 23))
	if EventRespPtr(response) != unsafe.Pointer(&empty[0]) {
		t.Fatalf("get text returned %p, want the exact empty buffer at %p", EventRespPtr(response), &empty[0])
	}

	win.DispatchWindowMessage(&StaticTextSetText{})
	if data.Text != nil {
		t.Fatal("clearing static text retained its previous buffer")
	}
	win.DispatchWindowMessage(AsWindowPointerEvent(EventStaticTextSetText, unsafe.Pointer(&replacement[0]), 0))
	win.Destroy()
	g.FreeDestroyed()
	if alloc.TryFreePtr(unsafe.Pointer(data)) {
		t.Fatal("destroyed static text still owns its native record")
	}
	runtime.GC()
}

func TestStaticTextDrawKeepsOriginalCenteredLineSpacing(t *testing.T) {
	r := listBoxTestRender(t)
	g := New(r)
	t.Cleanup(g.DestroyAll)
	draw := WindowData{
		Style:        StyleStaticText,
		DisColorVal:  noxcolor.Transparent32RGBA5551,
		EnColorVal:   0x8000001f,
		TextColorVal: 0x7fff7fff,
	}
	draw.SetFont(r.Fonts.FontPtrByName("default"))
	const label = "First\n\nSecond"
	win := g.NewStaticTextRaw(nil, 0, 20, 25, 120, 52, &draw, &StaticTextData{
		Text: alloc.InternCString16(label), Center: 1,
	})
	face := r.Fonts.DefaultFont()
	pos, size := win.GlobalPos(), win.Size()
	following := image.Pt(250, 12)
	textColor := noxcolor.RGBA5551(0x7fff)

	want := noximage.NewImage16(r.Data().RenderBounds())
	r.SetPixBuffer(want)
	r.DrawBorderPacked(pos.X, pos.Y, size.X, size.Y, draw.EnColorVal)
	r.Data().SetTextColor(textColor)
	r.SetTextSmooting(true)
	lineY := pos.Y + size.Y/2 - r.GetStringSizeWrapped(face, label, size.X).Y/2
	for _, line := range []string{"First", "", "Second"} {
		lineSize := r.GetStringSizeWrapped(face, line, size.X)
		linePos := image.Pt(pos.X+(size.X-lineSize.X)/2, lineY)
		r.DrawStringWrapped(face, line, image.Rectangle{Min: linePos, Max: linePos.Add(image.Pt(size.X, 0))})
		lineY += lineSize.Y + 1
	}
	r.SetTextSmooting(false)
	r.DrawString(face, "g", following)

	got := noximage.NewImage16(r.Data().RenderBounds())
	r.SetPixBuffer(got)
	r.SetTextSmooting(true)
	win.Draw()
	r.DrawString(face, "g", following)
	if r.Data().Color2Packed() != draw.EnColorVal {
		t.Fatalf("final primitive color = %#08x, want %#08x", r.Data().Color2Packed(), draw.EnColorVal)
	}
	if !slices.Equal(got.Pix, want.Pix) {
		t.Fatal("plain static text pixels differ from the original frame and line positions")
	}
}
