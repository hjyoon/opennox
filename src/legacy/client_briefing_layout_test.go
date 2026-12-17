package legacy

import (
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestBriefingLayout450405(t *testing.T) {
	dir := t.TempDir()
	for _, entry := range []struct {
		name   string
		height int
	}{{noxfont.DefaultFile, 13}, {noxfont.SmallFile, 22}, {noxfont.NumbersFile, 8}} {
		glyph := &noxfont.Bitmap{
			Rect: image.Rect(0, 0, 1, entry.height), Stride: 1, Pix: make([]byte, entry.height),
		}
		face := noxfont.Font{Ranges: []noxfont.Range{{StartChar: 'A', EndChar: 'A', Glyphs: []*noxfont.Bitmap{glyph}}}}
		data, err := face.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, entry.name+noxfont.Ext), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	oldDir := datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldDir) })
	handles.InitHigh()
	t.Cleanup(handles.Release)
	renderer := noxrender.NewRender(slog.Default(), nil)
	// The alternate catalog loads a 13-pixel face with a 14-pixel line height.
	if err := renderer.Fonts.Load(8); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Fonts.Free)
	ui := gui.NewHigh(renderer)
	t.Cleanup(ui.DestroyAll)
	stopY := memmap.PtrInt32(0x5D4594, briefingScrollStopYOffset_69F4C4)
	scrollY := briefingScrollY_69F4C0()
	oldStop, oldScroll := *stopY, *scrollY
	t.Cleanup(func() { *stopY, *scrollY = oldStop, oldScroll })

	const initialScroll float32 = 100.5
	// Values captured at the resize event and on exit from GAME.EXE 00450405.
	for _, tc := range []struct {
		name                              string
		text                              *uint16
		credits, startCredits, changeFont bool
		liveHeight                        int32
		measured, stop                    int32
		scroll                            float32
	}{
		{name: "35 lines", text: alloc.InternCString16(strings.Repeat("\n", 34)), measured: 490, stop: -11, scroll: -11},
		{name: "resized font and height", text: alloc.InternCString16("A"), changeFont: true, liveHeight: 101, measured: 14, stop: 178, scroll: 178},
		{name: "odd live height", text: alloc.InternCString16("A"), liveHeight: 101, measured: 14, stop: 183, scroll: 183},
		{name: "empty text pointer", measured: 0, stop: 233, scroll: 233},
		{name: "signed scroll store", text: alloc.InternCString16("A"), liveHeight: 33554913, measured: 14, stop: -16777223, scroll: -16777222},
		{name: "start credits", text: alloc.InternCString16("A"), credits: true, startCredits: true, liveHeight: 101, measured: 14, stop: -121, scroll: 500},
		{name: "refresh credits", text: alloc.InternCString16("A"), credits: true, liveHeight: 101, measured: 14, stop: -121, scroll: initialScroll},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*stopY, *scrollY = 96, initialScroll
			resized := 0
			wantSize := image.Pt(640, int(tc.measured))
			win := ui.NewWindowRaw(nil, 0, 0, 0, 10, 480, func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() != gui.EventWindowResized {
					return nil
				}
				resized++
				if win.Size() != wantSize || *stopY != tc.measured || *scrollY != initialScroll {
					t.Errorf("resize sees size %v, stop %d, scroll %g, want %v, %d, %g", win.Size(), *stopY, *scrollY, wantSize, tc.measured, initialScroll)
				}
				if tc.liveHeight != 0 {
					*stopY = tc.liveHeight
				}
				if tc.changeFont {
					win.DrawData().SetFont(renderer.Fonts.FontPtrByName(noxfont.SmallName))
				}
				return nil
			})
			if win == nil {
				t.Fatal("creating briefing text window")
			}
			t.Cleanup(func() {
				win.Destroy()
				ui.FreeDestroyed()
			})
			data := &gui.StaticTextData{Text: tc.text}
			win.WidgetData = data.CWidgetData()
			win.DrawData().SetFont(renderer.Fonts.FontPtrByName(noxfont.LargeName))
			layoutClientBriefingText_450405(win, tc.credits, tc.startCredits)
			if resized != 1 || win.Size() != wantSize || *stopY != tc.stop || *scrollY != tc.scroll {
				t.Errorf("layout ended with %d resizes, size %v, stop %d, scroll %g, want 1, %v, %d, %g", resized, win.Size(), *stopY, *scrollY, wantSize, tc.stop, tc.scroll)
			}
		})
	}
}
