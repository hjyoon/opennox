package gui

import (
	"image"
	"image/color"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noximage"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func listBoxTestRender(t *testing.T) *noxrender.NoxRender {
	t.Helper()
	path := t.TempDir()
	for _, name := range []string{"default", "large", "number", "small"} {
		if err := os.WriteFile(filepath.Join(path, name+".ttf"), goregular.TTF, 0600); err != nil {
			t.Fatal(err)
		}
	}
	oldData := datapath.Data()
	datapath.SetData(path)
	t.Cleanup(func() { datapath.SetData(oldData) })
	handles.InitHigh()
	t.Cleanup(handles.Release)
	r := noxrender.NewRender(slog.Default(), nil)
	if err := r.Fonts.Load(0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Fonts.Free)
	data, free := noxrender.NewRenderDataHigh()
	t.Cleanup(free)
	data.SetRenderBounds(image.Rect(0, 0, 320, 160))
	data.SetClip(true)
	data.SetImageClipBounds(image.Rect(1, 1, 319, 159))
	data.SetPrimitiveClipBounds(image.Rect(1, 1, 318, 158))
	r.SetData(data)
	return r
}

func TestScrollListBoxFrameColorsOnFocus(t *testing.T) {
	render := listBoxTestRender(t)
	g := New(render)
	t.Cleanup(g.DestroyAll)
	for _, tc := range []struct {
		name   string
		status StatusFlags
		border uint16
		fill   uint16
	}{
		{"active plain", StatusEnabled, 0x7fe0, 0x03e0},
		{"disabled plain", 0, 0x001f, 0x7c00},
		{"active image", StatusEnabled | StatusImage, 0x001f, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draw := WindowData{
				Style: StyleScrollListBox, StateFlags: 0x2,
				BgColorVal: 0x03e003e0, DisColorVal: 0x7c007c00,
				EnColorVal: 0x001f001f, HlColorVal: 0x7fe07fe0,
			}
			list := NewScrollListBoxRaw(g, nil, tc.status, 10, 10, 90, 30, &draw, &ScrollListBoxData{})
			if list == nil {
				t.Fatal("list creation failed")
			}
			frame := noximage.NewImage16(render.Data().RenderBounds())
			render.SetPixBuffer(frame)
			list.Draw()
			if got := frame.Pix[frame.PixOffset(20, 10)]; got != tc.border {
				t.Fatalf("border pixel = %#x, want %#x", got, tc.border)
			}
			if got := frame.Pix[frame.PixOffset(20, 20)]; got != tc.fill {
				t.Fatalf("interior pixel = %#x, want %#x", got, tc.fill)
			}
			if got := render.Data().Color2(); got != noxcolor.RGBA5551(tc.border) {
				t.Fatalf("final primitive color = %v, want %#x", got, tc.border)
			}
		})
	}
}

func TestScrollListBoxDrawTruncatesSingleLine(t *testing.T) {
	render := listBoxTestRender(t)
	g := New(render)
	t.Cleanup(g.DestroyAll)
	draw := WindowData{Style: StyleScrollListBox}
	draw.SetFont(render.Fonts.FontPtrByName("default"))
	draw.SetBackgroundColor(color.Transparent)
	draw.SetEnabledColor(color.Transparent)
	draw.SetTextColor(color.White)
	face := render.Fonts.DefaultFont()
	textWidth := render.GetStringSizeWrapped(face, "MM", 0).X
	list := NewScrollListBoxRaw(g, nil, StatusEnabled|StatusOneLine, 12, 12, textWidth+7, 36, &draw,
		&ScrollListBoxData{Capacity: 1})
	if list == nil {
		t.Fatal("list creation failed")
	}
	AddScrollListBoxLine(list, "MMMMMM")
	frame := noximage.NewImage16(render.Data().RenderBounds())
	render.SetPixBuffer(frame)
	list.Draw()

	want := noximage.NewImage16(render.Data().RenderBounds())
	render.SetPixBuffer(want)
	render.Data().SetTextColor(color.White)
	textPos := image.Pt(17, 14)
	render.DrawStringWrapped(face, "MM", image.Rectangle{
		Min: textPos, Max: textPos.Add(image.Pt(textWidth, render.FontHeight(face)+1)),
	})
	if !slices.Equal(frame.Pix, want.Pix) {
		t.Fatal("single-line list drew glyphs beyond the fitting prefix")
	}
}

func TestScrollListBoxDrawClipsRows(t *testing.T) {
	r := listBoxTestRender(t)
	g := New(r)
	defer g.alloc.Free()
	for _, tc := range []struct {
		name      string
		image     bool
		title     string
		scrollbar bool
		partial   bool
		multi     bool
		disabled  bool
	}{
		{name: "plain bottom row"},
		{name: "image bottom row", image: true},
		{name: "title and partial rows", title: "Inventory", partial: true},
		{name: "image title and partial rows", image: true, title: "Inventory", partial: true},
		{name: "scrollbar and partial rows", scrollbar: true, partial: true},
		{name: "stock identify style", image: true, scrollbar: true},
		{name: "multi selection", title: "Inventory", scrollbar: true, partial: true, multi: true},
		{name: "disabled list", image: true, disabled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flags := StatusEnabled
			if tc.image {
				flags |= StatusImage
			}
			draw := WindowData{Style: StyleScrollListBox}
			draw.SetBackgroundColor(color.Transparent)
			draw.SetEnabledColor(color.Transparent)
			draw.SetDisabledColor(color.Transparent)
			draw.SetSelectedColor(color.RGBA{R: 128, A: 255})
			draw.SetTextColor(color.White)
			draw.SetText(tc.title)
			draw.SetFont(r.Fonts.FontPtrByName("default"))
			opts := ScrollListBoxData{Capacity: 4, LineHeight: uint16(r.FontHeight(r.Fonts.DefaultFont()))}
			if tc.scrollbar {
				opts.OwnsScrollbar = 1
			}
			if tc.multi {
				opts.MultiSelect = 1
			}
			win := NewScrollListBoxRaw(g, nil, flags, 35, 20, 148, 46, &draw, &opts)
			if win == nil {
				t.Fatal("cannot create listbox")
			}
			defer func() { win.Destroy(); g.FreeDestroyed() }()
			if tc.disabled {
				win.Flags &^= StatusEnabled
			}
			for _, line := range []string{
				"Durability: 50/50",
				"An item description with enough words to wrap.\nA second line of detail.\nA third line below the viewport.",
				"Last line",
			} {
				if !insertScrollListBoxLine_4A34B8(win, line, -1) {
					t.Fatal("cannot add description line")
				}
			}
			d := scrollListBoxData(win)
			if tc.partial {
				d.ScrollOffset = 5
			}
			scrollListBoxSetSelection(win, 0)
			if tc.multi {
				scrollListBoxSetSelection(win, 1)
			}
			clip := image.Rectangle{Min: win.GlobalPos(), Max: win.GlobalPos().Add(win.Size())}
			if tc.title != "" {
				clip.Min.Y += r.FontHeight(win.DrawData().Font()) + 1
			}
			if tc.scrollbar {
				clip.Max.X -= 10
			}
			clip = clip.Intersect(r.Data().RenderBounds())
			beforeClip, beforeClip2, enabled := r.Data().ImageClipBounds(), r.Data().PrimitiveClipBounds(), r.Data().Clip()
			// The title/background belong outside the row content clip. Use
			// the same window without populated rows as their pixel baseline.
			baseline := noximage.NewImage16(r.Data().RenderBounds())
			r.SetPixBuffer(baseline)
			count := d.ItemCount
			d.ItemCount = 0
			win.Draw()
			d.ItemCount = count
			pix := noximage.NewImage16(r.Data().RenderBounds())
			r.SetPixBuffer(pix)
			win.Draw()
			if r.Data().Clip() != enabled || r.Data().ImageClipBounds() != beforeClip || r.Data().PrimitiveClipBounds() != beforeClip2 {
				t.Fatal("listbox did not restore caller clip state")
			}
			changed := 0
			for y := pix.Rect.Min.Y; y < pix.Rect.Max.Y; y++ {
				for x := pix.Rect.Min.X; x < pix.Rect.Max.X; x++ {
					ind := pix.PixOffset(x, y)
					if pix.Pix[ind] == baseline.Pix[ind] {
						continue
					}
					changed++
					if !image.Pt(x, y).In(clip) {
						t.Fatalf("row pixel (%d,%d) escaped content bounds %v", x, y, clip)
					}
				}
			}
			if changed == 0 {
				t.Fatal("listbox rows disappeared")
			}
		})
	}
}
