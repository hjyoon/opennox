package gui

import (
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestBitmapWidgetsKeepNativeUTF16(t *testing.T) {
	const surrogate = 0xd801
	bitmap := &noxfont.Font{Ranges: []noxfont.Range{
		{StartChar: surrogate, EndChar: surrogate, Glyphs: []*noxfont.Bitmap{
			{Pix: []byte{0xfc, 0x84, 0xfc}, Stride: 1, Rect: image.Rect(0, 0, 6, 3)},
		}},
		{StartChar: 0xfffd, EndChar: 0xfffd, Glyphs: []*noxfont.Bitmap{
			{Pix: []byte{0x80, 0x80, 0x80}, Stride: 1, Rect: image.Rect(0, 0, 1, 3)},
		}},
	}}
	fontFile, err := bitmap.Encode()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, name := range []string{noxfont.DefaultFile, noxfont.LargeFile, noxfont.NumbersFile, noxfont.SmallFile} {
		if err := os.WriteFile(filepath.Join(dir, name+noxfont.Ext), fontFile, 0600); err != nil {
			t.Fatal(err)
		}
	}
	previous := datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(previous) })
	handles.InitHigh()
	t.Cleanup(handles.Release)
	r := noxrender.NewRender(slog.Default(), nil)
	if err := r.Fonts.Load(0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Fonts.Free)
	bounds := image.Rect(0, 0, 64, 36)
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	data.SetRenderBounds(bounds)
	data.SetImageClipBounds(bounds)
	data.SetClip(true)
	r.SetData(data)
	g := New(r)
	t.Cleanup(g.DestroyAll)

	const transparent = noxcolor.Transparent32RGBA5551
	const ink = 0x7fff
	draw := WindowData{BgColorVal: transparent, EnColorVal: transparent, DisColorVal: transparent,
		HlColorVal: transparent, SelColorVal: transparent, TextColorVal: ink | ink<<16}
	frame := noximage.NewImage16(bounds)
	r.SetPixBuffer(frame)

	t.Run("static label", func(t *testing.T) {
		raw := [...]uint16{surrogate, 0}
		draw.Style = StyleStaticText
		win := g.NewStaticTextRaw(nil, StatusEnabled, 6, 4, 25, 12, &draw, &StaticTextData{Text: &raw[0]})
		t.Cleanup(win.Destroy)
		win.Draw()
		// The first row of the original six-pixel glyph starts at (8, 9).
		if got := frame.Row(9)[13]; got != ink {
			t.Fatalf("static label glyph pixel = %#x, want %#x", got, ink)
		}
	})

	t.Run("list row", func(t *testing.T) {
		raw := [...]uint16{surrogate, surrogate, surrogate, 0}
		draw.Style = StyleScrollListBox
		draw.Window = nil
		for _, textOnly := range []bool{false, true} {
			win := NewScrollListBoxRaw(g, nil, StatusEnabled, 6, 4, 21, 24, &draw, &ScrollListBoxData{Capacity: 2})
			if textOnly {
				SetScrollListBoxTextMode(win)
			}
			win.DispatchWindowMessage(AsWindowPointerEvent(EventListAddText, unsafe.Pointer(&raw[0]), ^uintptr(0)))
			list := scrollListBoxData(win)
			item := &scrollListBoxItems(list)[0]
			if !slices.Equal(item.Text[:len(raw)], raw[:]) || item.LineHeight != 6 {
				t.Errorf("text mode %t stored %#x at height %d, want %#x at height 6",
					textOnly, item.Text[:len(raw)], item.LineHeight, raw)
			}
			clear(frame.Pix)
			win.Draw()
			if got := frame.Row(6)[16]; got != ink {
				t.Errorf("text mode %t first glyph pixel = %#x, want %#x", textOnly, got, ink)
			}
			if textOnly {
				list.InsertIndex = 0
				win.DispatchWindowMessage(AsWindowPointerEvent(EventListAddText, unsafe.Pointer(&item.Text[0]), ^uintptr(0)))
				if !slices.Equal(item.Text[:len(raw)], raw[:]) || item.LineHeight != 6 {
					t.Errorf("inserting the first row's own buffer stored %#x at height %d", item.Text[:len(raw)], item.LineHeight)
				}
			}
			win.Destroy()
			g.FreeDestroyed()
			draw.Window = nil
		}
	})

	t.Run("button caption", func(t *testing.T) {
		draw.Style = StylePushButton
		draw.Window = nil
		draw.TextColorVal = 0x80007fff
		win := NewButtonRaw(g, nil, StatusEnabled, 8, 4, 28, 12, &draw)
		t.Cleanup(win.Destroy)
		for i := range win.DrawData().text {
			win.DrawData().text[i] = 'x'
		}
		raw := [...]uint16{surrogate, 0, 'A', 0}
		win.DispatchWindowMessage(AsWindowPointerEvent(EventStaticTextSetText, unsafe.Pointer(&raw[0]), 0))
		if got := win.DrawData().text; got != [64]uint16{surrogate} {
			t.Fatalf("button caption has unexpected units %#x", got)
		}
		clear(frame.Pix)
		win.Draw()
		// The centered six-pixel glyph starts at (19, 9) and uses the low color word.
		if got := frame.Row(9)[24]; got != ink {
			t.Fatalf("button caption glyph pixel = %#x, want %#x", got, ink)
		}
	})
}
