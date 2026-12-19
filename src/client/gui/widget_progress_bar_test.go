package gui

import (
	"image"
	"image/color"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noximage"
)

func TestProgressBarNativeParentAndValue(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	parent := g.NewWindowRaw(nil, StatusEnabled, 5, 7, 300, 200, nil)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(parent.C()) <= math.MaxUint32 {
		t.Fatalf("parent pointer = %p, want native address above 4 GiB", parent)
	}
	draw := WindowData{Window: parent, Style: StyleProgressBar}
	win := NewProgressBarRaw(g, parent, StatusEnabled|StatusSmoothText, 10, 20, 120, 16, &draw)
	if win == nil {
		t.Fatal("NewProgressBarRaw returned nil")
	}
	if win.Parent() != parent {
		t.Fatalf("parent = %p, want %p", win.Parent(), parent)
	}
	if win.GetFlags().Has(StatusEnabled) {
		t.Fatal("progress bar retained StatusEnabled")
	}
	if win.DrawData().Window != parent {
		t.Fatalf("draw owner = %p, want %p", win.DrawData().Window, parent)
	}
	if win.ext().MessageProc == nil || win.ext().Draw == nil || win.messageProc != nil || win.drawFunc != nil {
		t.Fatal("progress bar callbacks are not native Go callbacks")
	}

	win.DispatchWindowMessage(AsWindowEvent(progressBarSetValueEvent, 42, 0))
	if got := progressBarPercent(win); got != 42 {
		t.Fatalf("progress = %d, want 42", got)
	}
	win.DispatchWindowMessage(AsWindowEvent(progressBarSetValueEvent, 101, 0))
	if got := progressBarPercent(win); got != 42 {
		t.Fatalf("progress after 101 = %d, want 42", got)
	}
	win.DispatchWindowMessage(AsWindowEvent(progressBarSetValueEvent, ^uintptr(0), 0))
	if got := progressBarPercent(win); got != 42 {
		t.Fatalf("progress after -1 = %d, want 42", got)
	}
	win.DispatchWindowMessage(AsWindowEvent(progressBarSetValueEvent, 100, 0))
	if got := progressBarPercent(win); got != 100 {
		t.Fatalf("progress = %d, want 100", got)
	}
	if unsafe.Sizeof(uintptr(0)) > 4 {
		const percent = 61
		withUpperBits := uint64(0xa31ef599)<<32 | percent
		win.DispatchWindowMessage(AsWindowEvent(progressBarSetValueEvent, uintptr(withUpperBits), 0))
		if got := progressBarPercent(win); got != percent {
			t.Fatalf("progress from the low PE32 word = %d, want %d", got, percent)
		}
	}
	released := false
	win.AddCleanup(func() { released = win.WidgetData == nil })
	win.Destroy()
	g.FreeDestroyed()
	if !released {
		t.Fatal("destroying the progress window retained its percent storage")
	}
}

func TestProgressBarNativeRejectsWrongStyle(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	if win := NewProgressBarRaw(g, nil, 0, 0, 0, 100, 10, &WindowData{}); win != nil {
		t.Fatalf("NewProgressBarRaw returned %p for non-progress style", win)
	}
}

func TestProgressBarFillUsesSignedPE32Product(t *testing.T) {
	r := listBoxTestRender(t)
	g := New(r)
	defer g.DestroyAll()
	frame := noximage.NewImage16(r.Data().RenderBounds())
	r.SetPixBuffer(frame)

	draw := WindowData{Style: StyleProgressBar}
	draw.SetBackgroundColor(color.Transparent)
	draw.SetHighlightColor(color.White)
	draw.SetEnabledColor(color.Transparent)
	draw.SetTextColor(color.Transparent)
	bar := NewProgressBarRaw(g, nil, 0, 20, 25, math.MaxInt32, 16, &draw)
	if bar == nil {
		t.Fatal("cannot create progress bar")
	}
	bar.DispatchWindowMessage(AsWindowEvent(progressBarSetValueEvent, 100, 0))
	bar.Draw()
	for index, packed := range frame.Pix {
		if packed != 0 {
			t.Fatalf("pixel %d = %#x after the PE32 product wrapped to a negative fill width", index, packed)
		}
	}
}

func TestImageProgressBarClipsSpriteAtBackingSurface(t *testing.T) {
	r := listBoxTestRender(t)
	img := loadControlImageTestSprites(t, r)[2]
	frame := noximage.NewImage16(image.Rect(0, 0, 4, 4))
	r.SetPixBuffer(frame)
	data := r.Data()
	data.SetRenderBounds(frame.Rect)
	clip := image.Rect(1, 1, 3, 3)
	data.SetClip(false)
	data.SetImageClipBounds(clip)
	data.SetPrimitiveClipBounds(clip)

	g := New(r)
	defer g.DestroyAll()
	draw := WindowData{Style: StyleProgressBar}
	draw.SetBackgroundImage(img)
	bar := NewProgressBarRaw(g, nil, StatusImage, -1, 0, 4, 4, &draw)
	bar.DispatchWindowMessage(AsWindowEvent(progressBarSetValueEvent, 100, 0))
	bar.Draw()

	if frame.Pix[0] == 0 || frame.Pix[3] != 0 {
		t.Fatalf("first row = %v, want a sprite clipped at the left of the surface", frame.Pix[:4])
	}
	if data.ClipFlag() != 0 || data.ImageClipBounds() != clip || data.PrimitiveClipBounds() != clip {
		t.Fatal("progress bar did not restore the caller's clip")
	}
}

func TestProgressBarTextUsesOriginalCenterAndSmoothing(t *testing.T) {
	r := listBoxTestRender(t)
	g := New(r)
	defer g.alloc.Free()

	draw := WindowData{Style: StyleProgressBar}
	draw.SetBackgroundColor(color.Transparent)
	draw.SetHighlightColor(color.Transparent)
	draw.SetEnabledColor(color.Transparent)
	draw.SetTextColor(color.White)
	draw.SetFont(r.Fonts.FontPtrByName("default"))
	font := r.Fonts.DefaultFont()
	const text = "0%"
	size := r.GetStringSizeWrapped(font, text, 64)
	if size.X%2 == 0 && size.Y%2 == 0 {
		t.Fatalf("test label measures %v, want odd width or height", size)
	}

	win := NewProgressBarRaw(g, nil, 0, 20, 25, 120, 36, &draw)
	if win == nil {
		t.Fatal("cannot create progress bar")
	}
	following := image.Rect(20, 90, 140, 90)

	expected := noximage.NewImage16(r.Data().RenderBounds())
	r.SetPixBuffer(expected)
	r.Data().SetTextColor(draw.TextColor())
	r.SetTextSmooting(true)
	// The original truncates each half before subtracting them.
	origin := image.Pt(20+60-size.X/2, 25+18-size.Y/2+1)
	r.DrawStringWrapped(font, text, image.Rectangle{Min: origin, Max: origin.Add(image.Pt(120, 0))})
	r.SetTextSmooting(false)
	r.DrawStringWrapped(font, text, following)

	actual := noximage.NewImage16(r.Data().RenderBounds())
	r.SetPixBuffer(actual)
	r.SetTextSmooting(true)
	win.Draw()
	r.DrawStringWrapped(font, text, following)
	for i, want := range expected.Pix {
		if got := actual.Pix[i]; got != want {
			t.Fatalf("pixel %d = %#x, want %#x for %q measured at %v", i, got, want, text, size)
		}
	}
}
