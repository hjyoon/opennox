package noxrender

import (
	"image"
	"slices"

	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage"
	"golang.org/x/image/font"
)

const (
	bitmapFontKorean  = 6
	bitmapFontChinese = 8
)

type localizedBitmapFont struct {
	*noxfont.Font
	lineHeight int // Original font record offset 28. Glyph height is stored separately at offset 8.
}

func (f *localizedBitmapFont) bitmapLineHeight() int { return f.lineHeight }

type bitmapFontFace interface {
	font.Face
	Rune(rune) *noxfont.Bitmap
}

func bitmapTextFont(face font.Face) bitmapFontFace {
	bitmap, _ := face.(bitmapFontFace)
	return bitmap
}

// localizeBitmapFont_43F5A3 applies the language-specific FNT line and space metrics.
// GAME.EXE PE32 file offset 0x03F5A3.
func localizeBitmapFont_43F5A3(face *noxfont.Font, language int) font.Face {
	if language != bitmapFontKorean && language != bitmapFontChinese {
		return face
	}
	space := face.Char16(' ')
	if language == bitmapFontChinese {
		if space != nil {
			space.Rect.Max.X = space.Rect.Min.X + int(uint8(space.Rect.Dx()+1))
		}
	} else if fullWidthSpace := face.Char16(0x3000); fullWidthSpace != nil {
		width := uint8(face.Field0)
		if space != nil {
			width = uint8(2 * space.Rect.Dx())
		}
		fullWidthSpace.Rect.Max.X = fullWidthSpace.Rect.Min.X + int(width)
	}
	return &localizedBitmapFont{Font: face, lineHeight: face.Metrics().CapHeight.Round() + 1}
}

// drawBitmapText_4407F0 walks the glyphs of a bitmap font.
// GAME.EXE PE32 file offset 0x0407F0.
func (r *NoxRender) drawBitmapText_4407F0(face bitmapFontFace, text textRun, pos image.Point, singleLine bool) int {
	pix := r.PixBuffer()
	clip := pix.Rect
	if r.Data().Clip() {
		clip = clip.Intersect(r.Data().ImageClipBounds())
	}
	ink := uint16(r.Data().textColor)
	baseline := pos.Y + face.Metrics().CapHeight.Round()
	for offset, end := 0, text.length(); offset < end; {
		char, size := text.charAt(offset)
		offset += size
		switch char {
		case 0:
			return pos.X
		case '\r', '\n':
			if singleLine {
				continue
			}
		case '\t':
			originX := r.text.lineOriginX
			pos.X = originX + nextTextTabOffset(pos.X-originX, r.text.tabWidth)
			continue
		}
		glyph := face.Rune(char)
		glyphInk := ink
		if glyph == nil {
			glyph = face.Rune('?')
			if glyph == nil {
				continue
			}
			glyphInk = r.missingBitmapGlyphInk_4408A0(ink)
		}
		origin := image.Pt(pos.X, baseline-glyph.Rect.Dy())
		r.drawBitmapGlyph_43FE90(glyph, origin, clip, glyphInk)
		pos.X += glyph.Rect.Dx() + 1 + r.text.extraGlyphAdvance
	}
	return pos.X
}

// missingBitmapGlyphInk_4408A0 changes the replacement glyph's ink on bit 3 of the video copy count.
// GAME.EXE PE32 file offset 0x0408A0.
func (r *NoxRender) missingBitmapGlyphInk_4408A0(ink uint16) uint16 {
	if copies := r.text.backBufferCopies_973C10; copies != nil && *copies&8 != 0 {
		return ink ^ 0x5555
	}
	return ink
}

// drawBitmapGlyph_43FE90 paints a glyph, smooths the framebuffer, and repaints its strokes.
// GAME.EXE PE32 file offset 0x03FE90.
func (r *NoxRender) drawBitmapGlyph_43FE90(glyph *noxfont.Bitmap, origin image.Point, clip image.Rectangle, ink uint16) {
	bounds := image.Rectangle{Min: origin, Max: origin.Add(glyph.Rect.Size())}
	visible := bounds.Intersect(clip)
	if visible.Empty() {
		return
	}
	pix := r.PixBuffer()
	writeBitmapGlyph(pix, glyph, origin, visible, ink)
	if r.text.smooth {
		// 00440185 uses the original position and width, with the visible height.
		smoothing := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(bounds.Dx(), visible.Dy()))}
		// The second pass receives the resolved glyph and reloads the configured color.
		foreground := uint16(r.Data().textColor)
		smoothBitmapGlyph_49E060(pix, smoothing, foreground)
		writeBitmapGlyph(pix, glyph, origin, visible, foreground)
	}
}

func writeBitmapGlyph(pix *noximage.Image16, glyph *noxfont.Bitmap, origin image.Point, visible image.Rectangle, ink uint16) {
	firstCol := visible.Min.X - origin.X
	lastCol := min(firstCol+visible.Dx(), glyph.Stride*8)
	for y := visible.Min.Y; y < visible.Max.Y; y++ {
		maskStart := (y - origin.Y) * glyph.Stride
		mask := glyph.Pix[maskStart : maskStart+glyph.Stride]
		row := pix.Row(y)
		for col := firstCol; col < lastCol; col++ {
			if mask[col/8]&(0x80>>uint(col%8)) != 0 {
				row[origin.X+col-pix.Rect.Min.X] = ink
			}
		}
	}
}

// smoothBitmapGlyph_49E060 averages foreground neighborhoods in framebuffer order.
// GAME.EXE PE32 file offset 0x09E060.
func smoothBitmapGlyph_49E060(pix *noximage.Image16, glyph image.Rectangle, ink uint16) {
	bounds := glyph.Intersect(pix.Rect.Inset(1))
	if bounds.Empty() {
		return
	}
	foreground := SplitColor16(ink)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		above, row, below := pix.Row(y-1), pix.Row(y), pix.Row(y+1)
		for x := bounds.Min.X - pix.Rect.Min.X; x < bounds.Max.X-pix.Rect.Min.X; x++ {
			neighbors := [9]uint16{
				above[x-1], above[x], above[x+1],
				row[x-1], row[x], row[x+1],
				below[x-1], below[x], below[x+1],
			}
			if !slices.Contains(neighbors[:], ink) {
				continue
			}
			// The table at 00583A20 counts the center five times.
			sum := SplitColor16(row[x])
			sum.R *= 4
			sum.G *= 4
			sum.B *= 4
			for _, pixel := range neighbors {
				color := SplitColor16(pixel)
				sum.R += color.R
				sum.G += color.G
				sum.B += color.B
			}
			row[x] = Color16{
				R: min(sum.R/12, foreground.R),
				G: min(sum.G/12, foreground.G),
				B: min(sum.B/12, foreground.B),
			}.Make16()
		}
	}
}
