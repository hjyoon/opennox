package gui

import (
	"strings"
	"testing"
)

func TestScrollListBoxMeasuresScrollbarWidth(t *testing.T) {
	r := listBoxTestRender(t)
	g := New(r)
	defer g.alloc.Free()
	font := r.Fonts.DefaultFont()
	const narrowWidth = 131
	const wideWidth = 141
	advance, ok := font.GlyphAdvance('M')
	glyphWidth := advance.Round()
	if !ok || glyphWidth <= 0 || glyphWidth > wideWidth-narrowWidth {
		t.Fatalf("fixture M advance = %d, want a width between 1 and %d", glyphWidth, wideWidth-narrowWidth)
	}
	// The unbroken run fits the wider list and hard-wraps in the narrower list.
	text := strings.Repeat("M", narrowWidth/glyphWidth+1)
	for _, scrollbar := range []bool{false, true} {
		for _, oneLine := range []bool{false, true} {
			flags := StatusEnabled
			if oneLine {
				flags |= StatusOneLine
			}
			draw := WindowData{Style: StyleScrollListBox}
			draw.SetFont(r.Fonts.FontPtrByName("default"))
			opts := ScrollListBoxData{Capacity: 3, LineHeight: 60}
			wrapWidth := wideWidth
			if scrollbar {
				opts.OwnsScrollbar = 1
				wrapWidth = narrowWidth
			}
			win := NewScrollListBoxRaw(g, nil, flags, 0, 0, 148, 140, &draw, &opts)
			if win == nil {
				t.Fatal("cannot create listbox")
			}
			want := r.FontHeight(font)
			if scrollbar && !oneLine {
				want *= 2
			}
			for i := 0; i < 3; i++ {
				if !insertScrollListBoxLine_4A34B8(win, text, -1) {
					t.Fatal("cannot add line")
				}
				d := scrollListBoxData(win)
				item := scrollListBoxItems(d)[i]
				if item.LineHeight != uint32(want) || item.ContentBottom != uint32((i+1)*(want+1)) || d.ContentHeight != item.ContentBottom {
					t.Errorf("scrollbar=%t oneLine=%t row=%d height=%d bottom=%d total=%d; want height=%d bottom=%d for width=%d", scrollbar, oneLine, i, item.LineHeight, item.ContentBottom, d.ContentHeight, want, (i+1)*(want+1), wrapWidth)
				}
			}
			win.Destroy()
			g.FreeDestroyed()
		}
	}
}
