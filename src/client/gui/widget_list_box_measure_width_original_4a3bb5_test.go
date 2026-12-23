package gui

import (
	"encoding/json"
	"os"
	"testing"
)

func TestScrollListBoxOriginalRowMeasurementWidth4A3BB5(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		FontHeight    int
		GlyphAdvance  int
		Cases         []struct {
			Name              string
			WindowWidth       int
			OwnsScrollbar     bool
			OneLine           bool
			WrappedWidth      *int
			Height            int
			RepeatsFirstGlyph bool
		}
	}
	raw, err := os.ReadFile("testdata/scroll_list_measure_width_original_4a3bb5.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || fixture.FontHeight == 0 || fixture.GlyphAdvance == 0 || len(fixture.Cases) == 0 {
		t.Fatal("missing original list measurement cases")
	}

	r := listBoxTestRender(t)
	g := New(r)
	t.Cleanup(g.alloc.Free)
	t.Cleanup(g.DestroyAll)
	const text = "AB"
	face := r.Fonts.DefaultFont()
	fontHeight := r.FontHeight(face)
	firstGlyphWidth := r.GetStringSizeWrapped(face, "A", 0).X
	textWidth := r.GetStringSizeWrapped(face, text, 0).X
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			width := tc.WindowWidth
			// Keep the same glyph-fit boundary with the Go test font.
			if tc.WrappedWidth != nil && *tc.WrappedWidth > 0 {
				if *tc.WrappedWidth == 2*fixture.GlyphAdvance {
					width += textWidth - *tc.WrappedWidth
				} else {
					width += firstGlyphWidth - fixture.GlyphAdvance
				}
			}
			flags := StatusEnabled
			if tc.OneLine {
				flags |= StatusOneLine
			}
			draw := WindowData{Style: StyleScrollListBox}
			draw.SetFont(r.Fonts.FontPtrByName("default"))
			options := ScrollListBoxData{Capacity: 2, LineHeight: uint16(fontHeight)}
			if tc.OwnsScrollbar {
				options.OwnsScrollbar = 1
			}
			if tc.WrappedWidth != nil {
				if got := options.RowWrapWidth_4A3ACD(tc.WindowWidth); got != *tc.WrappedWidth {
					t.Errorf("raw wrap width %d, want %d", got, *tc.WrappedWidth)
				}
			}
			win := NewScrollListBoxRaw(g, nil, flags, 0, 0, width, 80, &draw, &options)
			if win == nil {
				t.Fatal("could not create the list")
			}
			t.Cleanup(func() {
				win.Destroy()
				g.FreeDestroyed()
			})

			want := fontHeight * (tc.Height / fixture.FontHeight)
			if tc.RepeatsFirstGlyph {
				// Keep progressing when the original remeasures the same glyph.
				want = 2 * fontHeight
			}
			AddScrollListBoxLine(win, text)
			list := scrollListBoxData(win)
			if list.ItemCount != 1 {
				t.Fatal("could not append a row")
			}
			item := &list.AllocatedRows()[0]
			if int(item.renderedHeight(false)) != want {
				t.Errorf("appended row height %d, want %d", item.renderedHeight(false), want)
			}
			g.RefreshFontLayout()
			if int(item.renderedHeight(false)) != want {
				t.Errorf("remeasured row height %d, want %d", item.renderedHeight(false), want)
			}
		})
	}
}
