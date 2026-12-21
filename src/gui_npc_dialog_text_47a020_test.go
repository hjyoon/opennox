package opennox

import (
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func newNPCDialogTestGUI(t *testing.T) (*noxrender.NoxRender, *gui.GUI) {
	t.Helper()
	// Each WCHAR advances two pixels, including the fallback glyph.
	glyph := &noxfont.Bitmap{Rect: image.Rect(0, 0, 1, 8), Stride: 1, Pix: make([]byte, 8)}
	bitmapFont := &noxfont.Font{Ranges: []noxfont.Range{{StartChar: '?', EndChar: '?', Glyphs: []*noxfont.Bitmap{glyph}}}}
	fontData, err := bitmapFont.Encode()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, name := range []string{"default", "large", "number", "small"} {
		if err := os.WriteFile(filepath.Join(dir, name+".fnt"), fontData, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	oldData := datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	handles.InitHigh()
	t.Cleanup(handles.Release)
	render := noxrender.NewRender(nil, nil)
	if err := render.Fonts.Load(0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(render.Fonts.Free)
	render.SetTabWidth(8)
	g := gui.NewHigh(render)
	t.Cleanup(g.DestroyAll)
	return render, g
}

func TestNPCDialogTextRows47A020(t *testing.T) {
	render, g := newNPCDialogTestGUI(t)
	for _, tc := range []struct {
		name, text string
		width      int
		capacity   uint16
		want       []string
	}{
		{"long ASCII", strings.Repeat("x", 22), 20, 6, []string{"xxxxxxxxxx", "xxxxxxxxxx", "xx"}},
		{"long Hangul", strings.Repeat("한", 22), 20, 6, []string{"한한한한한한한한한한", "한한한한한한한한한한", "한한"}},
		{"prefer a space", "aaaaaa bbbb cc", 20, 6, []string{"aaaaaa", "bbbb cc"}},
		{"tabs", "a\tbbcc", 10, 6, []string{"a\tb", "bcc"}},
		{"CR and LF tokens", "aa\r\nbb\rcc\n\ndd", 20, 6, []string{"aa", "bb", "cc", "dd"}},
		{"empty tokens", "\n\r\r\n", 20, 6, nil},
		{"NUL terminator", "text\x00ignored", 20, 6, []string{"text"}},
		{"row limit", strings.Repeat("x", 22), 20, 2, []string{"xxxxxxxxxx", "xxxxxxxxxx"}},
		{"no fitting glyph", "xx", 0, 2, []string{"", ""}},
		{"signed capacity", "xx", 20, 0xffff, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := &gui.ScrollListBoxData{Capacity: tc.capacity}
			var rows []string
			list := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, tc.width+10, 80, nil)
			list.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if row, ok := event.(*WindowListAddText); ok {
					if row.cstr == nil || row.ColorIndex != -1 {
						t.Fatalf("unexpected list row %+v", row)
					}
					rows = append(rows, alloc.GoString16(row.cstr))
				}
				return nil
			})
			list.WidgetData = data.CWidgetData()
			appendNPCDialogTextRows_47A020(render, list, func() string {
				// A localization callback can resize the window. 0047A069
				// already captured the width used for the current text.
				list.SetSize(image.Pt(600, 80))
				return tc.text
			})
			if !slices.Equal(rows, tc.want) {
				t.Fatalf("rows = %q, want %q", rows, tc.want)
			}
		})
	}

	data := &gui.ScrollListBoxData{Capacity: 4}
	var wideRows [][]uint16
	list := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 14, 80, nil)
	list.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if row, ok := event.(*WindowListAddText); ok {
			wideRows = append(wideRows, slices.Clone(alloc.String16Units(row.cstr)))
			if len(wideRows) == 2 {
				data.Capacity = 2
			}
		}
		return nil
	})
	list.WidgetData = data.CWidgetData()
	appendNPCDialogTextRows_47A020(render, list, func() string { return "aaa😀b" })
	want := [][]uint16{{'a', 'a'}, {'a', 0xd83d}}
	if !slices.EqualFunc(wideRows, want, slices.Equal[[]uint16]) {
		t.Fatalf("wide rows = %04x, want %04x", wideRows, want)
	}
}
