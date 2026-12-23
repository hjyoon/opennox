//go:build cgo

package legacy

import (
	"encoding/json"
	"image"
	"os"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

func newGame3ListBoxDrawFixture(t *testing.T, flags gui.StatusFlags, pos, size image.Point) (*gui.GUI, *gui.Window, *noximage.Image16) {
	t.Helper()
	render := noxrender.NewRender(nil, nil)
	renderData, free := noxrender.NewRenderDataHigh()
	t.Cleanup(free)
	t.Cleanup(render.Part.Free)
	bounds := image.Rect(0, 0, 100, 100)
	renderData.SetRenderBounds(bounds)
	renderData.SetClip(true)
	renderData.SetImageClipBounds(bounds)
	renderData.SetPrimitiveClipBounds(bounds)
	render.SetData(renderData)
	frame := noximage.NewImage16(bounds)
	render.SetPixBuffer(frame)
	g := gui.NewHigh(render)
	t.Cleanup(g.DestroyAll)
	draw := gui.WindowData{
		Style: gui.StyleScrollListBox, BgColorVal: 0x03e003e0, DisColorVal: 0x7c007c00,
		EnColorVal: 0x80000000, HlColorVal: 0x80000000, SelColorVal: 0x001f001f, TextColorVal: 0x7fff7fff,
	}
	win := gui.NewScrollListBoxRaw(g, nil, flags, pos.X, pos.Y, size.X, size.Y, &draw,
		&gui.ScrollListBoxData{Capacity: 2, LineHeight: 10})
	if win == nil {
		t.Fatal("could not create the list")
	}
	return g, win, frame
}

func TestGame3ListBoxDrawOriginalRecordState4A3C50(t *testing.T) {
	type recordState struct {
		Flags       gui.StatusFlags
		HeightWords [2]uint32
	}
	var fixture struct {
		GameExeSHA256         string
		Position, Size        [2]int
		ClipSaveNewHeightWord uint32
		Cases                 []struct {
			Name                                 string
			Flags                                gui.StatusFlags
			Offset                               uint16
			Image, OwnsScrollbar, EditAtClipSave bool
			Result                               struct {
				Before, AtClipSave, After recordState
				Fills                     []struct {
					Color uint32
					Rect  [4]int
				}
			}
		}
	}
	raw, err := os.ReadFile("testdata/scroll_list_draw_record_state_original_4a3c50_4a3fc0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original list draw cases")
	}
	pos := image.Pt(fixture.Position[0], fixture.Position[1])
	size := image.Pt(fixture.Size[0], fixture.Size[1])
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g, win, frame := newGame3ListBoxDrawFixture(t, tc.Flags, pos, size)
			list := (*gui.ScrollListBoxData)(win.WidgetData)
			list.ItemCount, list.InsertIndex = 2, 2
			list.ContentHeight, list.ScrollOffset = 21, tc.Offset
			if tc.OwnsScrollbar {
				list.OwnsScrollbar = 1
			}
			rows := list.AllocatedRows()
			for i, bottom := range [2]uint32{9, 21} {
				rows[i].ContentBottom = bottom
				rows[i].Text[0] = uint16('A' + i)
				rows[i].TextColor = 0x7fff7fff
				rows[i].LineHeight = tc.Result.Before.HeightWords[i]
			}
			win.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, 0, 0))
			state := func() recordState {
				return recordState{Flags: win.Flags, HeightWords: [2]uint32{rows[0].LineHeight, rows[1].LineHeight}}
			}
			if got := state(); got != tc.Result.Before {
				t.Fatalf("record before draw %+v, want %+v", got, tc.Result.Before)
			}
			var saves int
			g.SetRenderClipSnapshot(func() {
				saves++
				if got := state(); got != tc.Result.AtClipSave {
					t.Errorf("record during clip save %+v, want %+v", got, tc.Result.AtClipSave)
				}
				if tc.EditAtClipSave {
					win.Flags |= gui.StatusActive
					rows[0].LineHeight = fixture.ClipSaveNewHeightWord
				}
			}, func() {})

			draw := nox_xxx_wndListboxDrawNoImage_4A3C50
			if tc.Image {
				draw = nox_xxx_wndListboxDrawWithImage_4A3FC0
			}
			nativeWin := (*nox_window)(win.C())
			if draw(nativeWin, &nativeWin.draw_data) != 1 || saves != 1 {
				t.Fatalf("expected one clip save from a successful draw, got %d", saves)
			}
			if got := state(); got != tc.Result.After {
				t.Errorf("record after draw %+v, want %+v", got, tc.Result.After)
			}

			x := pos.X + 3
			for y := pos.Y; y < pos.Y+size.Y; y++ {
				var expected uint16
				for _, fill := range tc.Result.Fills {
					box := image.Rect(fill.Rect[0], fill.Rect[1], fill.Rect[0]+fill.Rect[2], fill.Rect[1]+fill.Rect[3])
					if image.Pt(x, y).In(box) {
						expected = uint16(fill.Color >> 16)
					}
				}
				if got := frame.Pix[frame.PixOffset(x, y)]; got != expected {
					t.Fatalf("pixel at %d,%d is %#04x, want %#04x from the original fills", x, y, got, expected)
				}
			}
		})
	}
}

func TestGame3ListBoxDrawTextViewportUsesLegacyHeightByte(t *testing.T) {
	_, win, frame := newGame3ListBoxDrawFixture(t, gui.StatusEnabled|gui.StatusImage, image.Pt(10, 15), image.Pt(52, 64))
	gui.SetScrollListBoxTextMode(win)
	list := (*gui.ScrollListBoxData)(win.WidgetData)
	list.ItemCount, list.InsertIndex = 1, 1
	list.ContentHeight, list.ScrollOffset = 267, 244
	item := &list.AllocatedRows()[0]
	item.ContentBottom, item.LineHeight = 267, 266
	item.Text[0] = 'A'
	win.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, 0, 0))

	gui.ScrollListBoxDraw(win, win.DrawData())
	const x, beforeShortRow, withinShortRow = 13, 20, 28
	const selectedColor = 0x001f
	if got := frame.Pix[frame.PixOffset(x, beforeShortRow)]; got != selectedColor {
		t.Fatalf("Go text viewport did not paint the full selected row: %#04x", got)
	}
	clear(frame.Pix)
	nativeWin := (*nox_window)(win.C())
	nox_xxx_wndListboxDrawWithImage_4A3FC0(nativeWin, &nativeWin.draw_data)
	if got := frame.Pix[frame.PixOffset(x, beforeShortRow)]; got != 0 {
		t.Errorf("legacy text viewport painted beyond the short selected row: %#04x", got)
	}
	if got := frame.Pix[frame.PixOffset(x, withinShortRow)]; got != selectedColor {
		t.Errorf("legacy text viewport did not paint the short selected row: %#04x", got)
	}
}
