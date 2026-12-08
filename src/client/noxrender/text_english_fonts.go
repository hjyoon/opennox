package noxrender

import (
	"fmt"
	"image"
	"slices"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// LoadEnglishOriginal uses the English GAME.EXE catalog at 0059DFA0.
func (r *RenderFonts) LoadEnglishOriginal(defaultPath string) error {
	return r.loadCatalog(func(entry *fontFile) (font.Face, error) {
		path := datapath.Data(entry.File + noxfont.Ext)
		if entry.Name == noxfont.DefaultName {
			path = defaultPath
		}
		return readBitmapFont(path)
	})
}

// LoadEnglishGulim uses the supplied default bitmap at each English UI size.
func (r *RenderFonts) LoadEnglishGulim(lang int) error {
	source, err := readBitmapFont(datapath.Data(noxfont.DefaultFile + noxfont.Ext))
	if err != nil {
		return fmt.Errorf("cannot load Gulim font: %w", err)
	}
	numbers, err := readBitmapFont(datapath.Data(noxfont.NumbersFile + noxfont.Ext))
	if err != nil {
		return fmt.Errorf("cannot load number font metrics: %w", err)
	}
	sourceHeight := source.Metrics().CapHeight.Round()
	numberHeight := numbers.Metrics().CapHeight.Round()
	if sourceHeight <= 0 || numberHeight <= 0 {
		return fmt.Errorf("invalid Gulim or number font height")
	}
	regular := localizeBitmapFont_43F5A3(source, lang)
	linePadding := 0
	if localized, ok := regular.(*localizedBitmapFont); ok {
		linePadding = localized.lineHeight - sourceHeight
	}
	return r.loadCatalog(func(entry *fontFile) (font.Face, error) {
		switch entry.Name {
		case noxfont.DefaultName:
			return regular, nil
		case noxfont.LargeName:
			return newScaledBitmapFont(source, sourceHeight, 15, linePadding, nil), nil
		case noxfont.SmallName:
			return newScaledBitmapFont(source, sourceHeight, 9, linePadding, nil), nil
		case noxfont.NumbersName:
			return newScaledBitmapFont(source, sourceHeight, numberHeight, linePadding, numbers), nil
		default:
			return nil, fmt.Errorf("unsupported English font slot %q", entry.Name)
		}
	})
}

type scaledBitmapFont struct {
	source       *noxfont.Font
	sourceHeight int
	height       int
	lineHeight   int
	numerals     *noxfont.Font
	glyphs       map[rune]*noxfont.Bitmap
}

func newScaledBitmapFont(source *noxfont.Font, sourceHeight, height, linePadding int, numerals *noxfont.Font) *scaledBitmapFont {
	return &scaledBitmapFont{
		source: source, sourceHeight: sourceHeight, height: height,
		lineHeight: height + linePadding, numerals: numerals,
		glyphs: make(map[rune]*noxfont.Bitmap),
	}
}

func (f *scaledBitmapFont) Rune(r rune) *noxfont.Bitmap {
	if glyph, ok := f.glyphs[r]; ok {
		return glyph
	}
	source := f.source.Rune(r)
	if source == nil {
		return nil
	}
	bounds := source.Bounds()
	width := 0
	if bounds.Dx() > 0 {
		width = max(1, (bounds.Dx()*f.height+f.sourceHeight/2)/f.sourceHeight)
	}
	if f.numerals != nil {
		slot := f.numerals.Rune(r)
		if slot == nil {
			return nil
		}
		// HUD digits fill their existing cells, including at six pixels high.
		width = slot.Bounds().Dx()
		bounds = bitmapInkBounds(source)
	}
	glyph := scaleBitmapGlyph(source, bounds, image.Pt(width, f.height))
	f.glyphs[r] = glyph
	return glyph
}

func (f *scaledBitmapFont) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	glyph := f.Rune(r)
	if glyph == nil {
		glyph = f.Rune('\ufffd')
	}
	if glyph == nil {
		return image.Rectangle{}, nil, image.Point{}, 0, false
	}
	pos := image.Pt(dot.X.Round(), dot.Y.Round()-f.height)
	size := glyph.Bounds().Size()
	return image.Rectangle{Min: pos, Max: pos.Add(size)}, glyph, image.Point{}, fixed.I(size.X + 1), true
}

func (f *scaledBitmapFont) GlyphBounds(r rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	glyph := f.Rune(r)
	if glyph == nil {
		return fixed.Rectangle26_6{}, 0, false
	}
	width := glyph.Bounds().Dx()
	return fixed.R(0, 0, width, f.height), fixed.I(width + 1), true
}

func (f *scaledBitmapFont) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	glyph := f.Rune(r)
	if glyph == nil {
		return 0, false
	}
	return fixed.I(glyph.Bounds().Dx() + 1), true
}

func (f *scaledBitmapFont) Metrics() font.Metrics {
	height := fixed.I(f.height)
	return font.Metrics{Height: height, Ascent: height, XHeight: height, CapHeight: height, CaretSlope: image.Pt(0, 1)}
}

func (f *scaledBitmapFont) bitmapLineHeight() int        { return f.lineHeight }
func (f *scaledBitmapFont) Kern(_, _ rune) fixed.Int26_6 { return 0 }
func (f *scaledBitmapFont) Close() error                 { return nil }

func bitmapInkBounds(glyph *noxfont.Bitmap) image.Rectangle {
	var bounds image.Rectangle
	rect := glyph.Bounds()
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if _, _, _, alpha := glyph.At(x, y).RGBA(); alpha != 0 {
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return bounds
}

func scaleBitmapGlyph(source *noxfont.Bitmap, bounds image.Rectangle, size image.Point) *noxfont.Bitmap {
	rect := image.Rectangle{Max: size}
	stride := (size.X + 7) / 8
	glyph := &noxfont.Bitmap{Rect: rect, Stride: stride, Pix: make([]byte, stride*size.Y)}
	if rect.Empty() || bounds.Empty() {
		return glyph
	}
	mask := image.NewAlpha(rect)
	draw.BiLinear.Scale(mask, rect, source, bounds, draw.Src, nil)
	// Quantize back to the native one-bit renderer while retaining thin strokes.
	threshold := min(uint8(0x60), slices.Max(mask.Pix))
	for y := range size.Y {
		for x := range size.X {
			if alpha := mask.Pix[y*mask.Stride+x]; alpha != 0 && alpha >= threshold {
				glyph.Pix[y*stride+x/8] |= 0x80 >> uint(x%8)
			}
		}
	}
	return glyph
}
