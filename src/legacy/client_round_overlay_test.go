package legacy

import (
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"golang.org/x/image/font"
)

type roundOverlayTestLine struct {
	text   string
	bounds image.Rectangle
}

type roundOverlayTestRender struct {
	Render2
	renderer *noxrender.NoxRender
	panel    image.Point
	lines    []roundOverlayTestLine
}

func (r *roundOverlayTestRender) Data() *noxrender.RenderData      { return r.renderer.Data() }
func (r *roundOverlayTestRender) GetFonts() *noxrender.RenderFonts { return r.renderer.GetFonts() }
func (r *roundOverlayTestRender) GetBag() *noxrender.RenderSprites { return r.renderer.GetBag() }

func (r *roundOverlayTestRender) DrawImageAt(_ *noxrender.Image, pos image.Point) {
	r.panel = pos
}

func (r *roundOverlayTestRender) GetStringSizeWrapped(_ font.Face, text string, _ int) image.Point {
	height := 9
	units := utf16.Encode([]rune(text))
	for _, unit := range units {
		if unit == '\n' || unit == '\r' {
			height += 2
		}
	}
	return image.Pt(len(units)*7, height)
}

func (r *roundOverlayTestRender) DrawStringWrapped(_ font.Face, text string, rect image.Rectangle) int {
	r.lines = append(r.lines, roundOverlayTestLine{text: text, bounds: rect})
	return 1
}

func (r *roundOverlayTestRender) FontHeight(_ font.Face) int { return 9 }

func newRoundOverlayTestRender(t *testing.T) *roundOverlayTestRender {
	t.Helper()
	dir := t.TempDir()
	glyph := &noxfont.Bitmap{Rect: image.Rect(0, 0, 1, 9), Stride: 1, Pix: make([]byte, 9)}
	fnt := noxfont.Font{Ranges: []noxfont.Range{{StartChar: 'A', EndChar: 'A', Glyphs: []*noxfont.Bitmap{glyph}}}}
	data, err := fnt.Encode()
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{noxfont.DefaultFile, noxfont.SmallFile, noxfont.NumbersFile} {
		if err := os.WriteFile(filepath.Join(dir, file+noxfont.Ext), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	oldDir := datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldDir) })
	handles.InitHigh()
	t.Cleanup(handles.Release)
	render := noxrender.NewRender(slog.Default(), nil)
	if err := render.Fonts.Load(8); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(render.Fonts.Free)
	rd, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(rd)
	return &roundOverlayTestRender{renderer: render}
}

func TestRoundEndOverlayCapturesResultBeforeLoadingPanel_4363E8(t *testing.T) {
	render := newRoundOverlayTestRender(t)
	oldClient, oldImage := GetClient, Nox_xxx_gLoadImg
	display := clientDisplayStorageNative
	oldWidth, oldHeight := display.width, display.height
	text := memmap.PtrT[[roundEndOverlayTextUnits]uint16](0x5D4594, roundEndOverlayTextOffset_69A704)
	style := memmap.PtrInt32(0x5D4594, roundEndOverlayStyleOffset_69A5C8)
	cache := memmap.PtrPtr(0x5D4594, roundEndOverlayBackgroundsOffset_69A904)
	oldText, oldStyle, oldCache := *text, *style, *cache
	oldNoText := noxflags.HasEngine(noxflags.EngineNoTextRendering)
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg = oldClient, oldImage
		display.width, display.height = oldWidth, oldHeight
		*text, *style, *cache = oldText, oldStyle, oldCache
		if oldNoText {
			noxflags.SetEngine(noxflags.EngineNoTextRendering)
		}
	})
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
	display.width, display.height, *cache = 801, 601, nil
	setRoundEndOverlayText_435700(alloc.InternCString16("A\r\nBB"), 0)
	GetClient = func() Client { return clientMeterWindowTestClient{render: render} }

	loaded := ""
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		loaded = name
		display.width, display.height = 640, 480
		setRoundEndOverlayText_435700(alloc.InternCString16("Next round"), 1)
		return nil
	}
	DrawRoundEndOverlay_4363E8()
	want := []roundOverlayTestLine{
		{text: "A", bounds: image.Rect(396, 361, 616, 361)},
		{text: "BB", bounds: image.Rect(393, 370, 613, 370)},
	}
	if loaded != "GameVictory" || render.panel != image.Pt(245, 200) || !slices.Equal(render.lines, want) {
		t.Fatalf("drawn panel %q at %v with text %+v, expected GameVictory at (245,200) with %+v",
			loaded, render.panel, render.lines, want)
	}
}
