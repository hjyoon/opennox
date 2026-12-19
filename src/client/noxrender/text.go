package noxrender

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

type fontFile struct {
	Name    string // Name pointer at PE32 catalog entry offset 0.
	File    string // Filename pointer at PE32 catalog entry offset 4.
	FileAlt string // Filename from the alternate catalog at 0059DFE0.
	Size    int    // OpenType point size.
	face    font.Face
	handle  unsafe.Pointer // Opaque counterpart of the font pointer at PE32 catalog entry offset 8.
}

const smallFontSize = 9

// GAME.EXE selects the catalog at 0059DFA0 or 0059DFE0 before loading the faces.
var noxFontFiles = []fontFile{
	{Name: noxfont.DefaultName, File: noxfont.DefaultFile, Size: 10},
	{Name: noxfont.LargeName, File: noxfont.LargeFile, FileAlt: noxfont.DefaultFile, Size: 16},
	{Name: noxfont.NumbersName, File: noxfont.NumbersFile, Size: 7},
	{Name: noxfont.SmallName, File: noxfont.SmallFile, Size: smallFontSize},
}

type RenderFonts struct {
	byName map[string]*fontFile
	byPtr  map[unsafe.Pointer]*fontFile
	def    font.Face
}

func (r *RenderFonts) Load(lang int) error {
	bitmapFaces := make(map[string]*localizedBitmapFont)
	return r.loadCatalog(func(entry *fontFile) (font.Face, error) {
		filename := entry.File
		if (lang == bitmapFontKorean || lang == bitmapFontChinese) && entry.FileAlt != "" {
			filename = entry.FileAlt
		}
		if loaded := bitmapFaces[filename]; loaded != nil {
			return loaded, nil
		}
		face, err := loadFont(datapath.Data(filename), entry.Size, lang)
		if bitmap, ok := face.(*localizedBitmapFont); ok {
			bitmapFaces[filename] = bitmap
		}
		return face, err
	})
}

// LoadEnglishOriginal uses the English GAME.EXE catalog at 0059DFA0.
func (r *RenderFonts) LoadEnglishOriginal(defaultPath string) error {
	return r.loadCatalog(func(entry *fontFile) (font.Face, error) {
		if entry.Name == noxfont.DefaultName {
			return readBitmapFont(defaultPath)
		}
		return readBitmapFont(datapath.Data(entry.File + noxfont.Ext))
	})
}

func (r *RenderFonts) loadCatalog(loadFace func(*fontFile) (font.Face, error)) error {
	faces := make([]font.Face, len(noxFontFiles))
	for i := range noxFontFiles {
		entry := &noxFontFiles[i]
		face, err := loadFace(entry)
		if err != nil {
			for _, loaded := range faces[:i] {
				loaded.Close()
			}
			return fmt.Errorf("cannot load %s font: %w", entry.Name, err)
		}
		faces[i] = face
	}

	previous := r.byPtr
	fontHandles := make(map[*fontFile]unsafe.Pointer, len(previous))
	r.byName = make(map[string]*fontFile)
	r.byPtr = make(map[unsafe.Pointer]*fontFile)
	// Video reset frees the faces, but live GUI windows retain their opaque
	// FontPtr fields. Rebind those handles to the new faces instead of making
	// every existing window silently fall back to the default font.
	for handle, entry := range previous {
		if handles.IsValid(uintptr(handle)) {
			r.byPtr[handle] = entry
			fontHandles[entry] = handle
		}
	}
	for i := range noxFontFiles {
		entry := &noxFontFiles[i]
		r.byName[entry.Name] = entry
		if entry.face != nil {
			entry.face.Close()
		}
		entry.face = faces[i]
		entry.handle = fontHandles[entry]
		if entry.handle == nil {
			entry.handle = handles.NewPtr()
		}
		r.byPtr[entry.handle] = entry
	}
	r.def = r.FontByName(noxfont.DefaultName)
	return nil
}

func (r *RenderFonts) Free() {
	for i := range noxFontFiles {
		entry := &noxFontFiles[i]
		if entry.face != nil {
			entry.face.Close()
			entry.face = nil
		}
		entry.handle = nil
	}
}

func (r *RenderFonts) DefaultFont() font.Face {
	return r.def
}

func (r *RenderFonts) FontByName(name string) font.Face {
	name = strings.ToLower(name)
	f := r.byName[name]
	if f == nil {
		Log.Printf("font not found: %q", name)
		return nil
	}
	return f.face
}

func (r *RenderFonts) AsFont(fontHandle unsafe.Pointer) font.Face {
	if fontHandle == nil {
		return nil
	}
	entry := r.byPtr[fontHandle]
	if entry == nil {
		return nil
	}
	return entry.face
}

func (r *RenderFonts) FontPtrByName(name string) unsafe.Pointer {
	name = strings.ToLower(name)
	f := r.byName[name]
	if f == nil {
		Log.Printf("font not found: %q", name)
		return nil
	}
	return f.handle
}

// LoadStandardSmallFont loads the standard small face independently of the
// active catalog. The caller owns the returned face.
func LoadStandardSmallFont(language int) (font.Face, error) {
	return loadFont(datapath.Data(noxfont.SmallFile), smallFontSize, language)
}

func loadFont(path string, pointSize, language int) (font.Face, error) {
	f, err := ifs.Open(path + ".ttf")
	if os.IsNotExist(err) {
		f, err = ifs.Open(path + ".otf")
	}
	if err == nil {
		data, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		fnt, err := opentype.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(f.Name()), err)
		}
		face, err := opentype.NewFace(fnt, &opentype.FaceOptions{
			Size: float64(pointSize), DPI: 72,
			Hinting: font.HintingNone,
		})
		if err != nil {
			return nil, err
		}
		return face, nil
	}
	fnt, err := readBitmapFont(path + noxfont.Ext)
	if err != nil {
		return nil, err
	}
	return localizeBitmapFont_43F5A3(fnt, language), nil
}

func readBitmapFont(path string) (*noxfont.Font, error) {
	f, err := ifs.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return noxfont.Decode(f)
}

type noxRenderText struct {
	face *renderFace
	font.Drawer
	src               image.Uniform
	dst               textDrawTarget
	tabWidth          int  // GAME.EXE 0069BADC, tab width in pixels.
	lineOriginX       int  // GAME.EXE 0069BAE0, origin for tab stops.
	extraGlyphAdvance int  // GAME.EXE 0069BACC, the additional pixel used for bold.
	useBold           bool // GAME.EXE 0069BAF8, enable the second styled pass.
	smooth            bool // GAME.EXE 0069BAD8, text smoothing flag.

	backBufferCopies_973C10 *uint32
}

// Use the typed color path in image/draw for text on the packed framebuffer.
type textDrawTarget struct {
	noximage.Image16
}

func (p *textDrawTarget) RGBA64At(x, y int) color.RGBA64 {
	r, g, b, a := p.RGBAAt(x, y).RGBA()
	return color.RGBA64{R: uint16(r), G: uint16(g), B: uint16(b), A: uint16(a)}
}

func (p *textDrawTarget) SetRGBA64(x, y int, c color.RGBA64) {
	p.SetRGBA5551(x, y, noxcolor.RGBA5551FromRGBA64(c))
}

func (r *NoxRender) initText() {
	r.text.tabWidth = 64
	r.text.face = &renderFace{r: r}
	r.text.Face = r.text.face
	r.text.Src = &r.text.src
	r.text.Dst = &r.text.dst
	r.text.useBold = true
}

func (r *NoxRender) SetTextSmooting(enabled bool) {
	r.text.smooth = enabled
}

// BindBackBufferCopyCounter shares the original video copy count with the missing glyph renderer.
func (r *NoxRender) BindBackBufferCopyCounter(counter *uint32) {
	r.text.backBufferCopies_973C10 = counter
}

func (r *NoxRender) SetBold(enable bool) {
	r.text.useBold = enable
}

func (r *NoxRender) TabWidth() int {
	return r.text.tabWidth
}

func (r *NoxRender) SetTabWidth(w int) {
	r.text.tabWidth = w
}

func (r *NoxRender) fontOrDefault(fnt font.Face) font.Face {
	if fnt != nil {
		return fnt
	}
	return r.Fonts.DefaultFont()
}

func (r *NoxRender) FontHeight(fnt font.Face) int {
	fnt = r.fontOrDefault(fnt)
	if bitmap, ok := fnt.(*localizedBitmapFont); ok {
		return bitmap.lineHeight
	}
	return FontGlyphHeight(fnt)
}

// FontGlyphHeight returns the nominal glyph height at PE32 font offset 8.
func FontGlyphHeight(fnt font.Face) int {
	if fnt == nil {
		return 0
	}
	return fnt.Metrics().CapHeight.Round()
}

func (r *NoxRender) GetFonts() *RenderFonts {
	return &r.Fonts
}

func (r *NoxRender) GetBag() *RenderSprites {
	return &r.Bag
}

type TextStyle uint8

const (
	TextPlain TextStyle = iota
	TextHighlight
	TextBold
)

func (r *NoxRender) DrawString(face font.Face, text string, pos image.Point) int {
	return r.drawSingleLineText_43F6E0(face, textRun{text: text}, pos, TextPlain)
}

func (r *NoxRender) DrawStringStyle(face font.Face, text string, pos image.Point) int {
	return r.drawSingleLineText_43F6E0(face, textRun{text: text}, pos, TextBold)
}

func (r *NoxRender) DrawStringHL(face font.Face, text string, pos image.Point) int {
	return r.drawSingleLineText_43F6E0(face, textRun{text: text}, pos, TextHighlight)
}

// DrawStringUTF16 draws the original wide buffer, including individual code units in a bitmap font.
func (r *NoxRender) DrawStringUTF16(face font.Face, text []uint16, pos image.Point, style TextStyle) int {
	return r.drawSingleLineText_43F6E0(face, newUTF16TextRun(text), pos, style)
}

// drawSingleLineText_43F6E0 preserves the common origin for tab stops in both passes.
// GAME.EXE PE32 file offsets 0x03F6E0, 0x03F730 and 0x03F7B0.
func (r *NoxRender) drawSingleLineText_43F6E0(face font.Face, run textRun, pos image.Point, style TextStyle) int {
	if !r.p.ShouldDrawText() {
		return pos.X
	}
	face = r.fontOrDefault(face)
	if face == nil {
		return pos.X
	}
	run = run.forFont(face)
	r.text.lineOriginX = pos.X
	switch style {
	case TextHighlight:
		old := r.p.TextColorPacked()
		r.p.SetTextColorPacked(r.p.primitiveColor)
		r.drawTextRun(face, run, pos.Add(image.Pt(1, 1)), true)
		r.p.SetTextColorPacked(old)
	case TextBold:
		if r.text.useBold {
			r.text.extraGlyphAdvance = 1
			r.drawTextRun(face, run, pos, true)
			end := r.drawTextRun(face, run, pos.Add(image.Pt(1, 0)), true)
			r.text.extraGlyphAdvance = 0
			return end
		}
	}
	return r.drawTextRun(face, run, pos, true)
}

var lineBreakRemover = strings.NewReplacer("\n", "", "\r", "")

// nextTextTabOffset follows the signed remainder in both GAME.EXE glyph
// renderers at PE32 file offsets 0x03FEC1 and 0x040391.
func nextTextTabOffset(offset, tabWidth int) int {
	if tabWidth == 0 {
		return offset
	}
	next := offset + tabWidth
	return next - next%tabWidth
}

func (r *NoxRender) drawTextRun(fnt font.Face, run textRun, pos image.Point, singleLine bool) int {
	if bitmap := bitmapTextFont(fnt); bitmap != nil {
		return r.drawBitmapText_4407F0(bitmap, run, pos, singleLine)
	}
	dy := fnt.Metrics().CapHeight.Round()
	r.text.face.f = fnt
	r.text.src.C = r.p.TextColor()
	r.text.dst.Image16 = *r.pix.SubImage(r.p.ImageClipBounds())
	r.text.Dot = fixed.P(pos.X, pos.Y+dy)
	s := run.text
	if singleLine {
		s = lineBreakRemover.Replace(s)
	}
	for {
		text, rest, hasTab := strings.Cut(s, "\t")
		r.text.DrawString(text)
		x := r.text.Dot.X.Round()
		if !hasTab {
			return x
		}
		originX := r.text.lineOriginX
		r.text.Dot.X = fixed.I(originX + nextTextTabOffset(x-originX, r.text.tabWidth))
		s = rest
	}
}

// DrawStringWrapped paints the original wrapped lines and returns the last pen X.
// GAME.EXE 0043FAF0, PE32 file offset 0x03FAF0.
func (r *NoxRender) DrawStringWrapped(face font.Face, text string, rect image.Rectangle) int {
	return r.drawWrappedText(face, textRun{text: text}, rect, TextPlain)
}

// DrawStringWrappedUTF16 wraps the original wide buffer at bitmap code unit boundaries.
func (r *NoxRender) DrawStringWrappedUTF16(face font.Face, text []uint16, rect image.Rectangle, style TextStyle) int {
	return r.drawWrappedText(face, newUTF16TextRun(text), rect, style)
}

func (r *NoxRender) drawWrappedText(face font.Face, run textRun, rect image.Rectangle, style TextStyle) int {
	if !r.p.ShouldDrawText() {
		return rect.Min.X
	}
	face = r.fontOrDefault(face)
	if face == nil || run.length() == 0 {
		return rect.Min.X
	}
	run = run.forFont(face)
	switch style {
	case TextHighlight:
		old := r.p.TextColorPacked()
		r.p.SetTextColorPacked(r.p.primitiveColor)
		r.drawWrappedTextRun_43FAF0(face, run, rect.Add(image.Pt(1, 1)))
		r.p.SetTextColorPacked(old)
	case TextBold:
		if r.text.useBold {
			r.text.extraGlyphAdvance = 1
			r.drawWrappedTextRun_43FAF0(face, run, rect)
			end := r.drawWrappedTextRun_43FAF0(face, run, rect.Add(image.Pt(1, 0)))
			r.text.extraGlyphAdvance = 0
			return end
		}
	}
	return r.drawWrappedTextRun_43FAF0(face, run, rect)
}

func (r *NoxRender) drawWrappedTextRun_43FAF0(face font.Face, run textRun, rect image.Rectangle) int {
	r.text.lineOriginX = rect.Min.X
	penX := rect.Min.X
	_, complete := r.layoutWrappedText_43F840(face, run, rect.Dx(), rect.Dy(), func(line textRun, lineY int) {
		penX = rect.Min.X
		if line.length() != 0 {
			penX = r.drawTextRun(face, line, rect.Min.Add(image.Pt(0, lineY)), false)
		}
	})
	if !complete {
		return rect.Min.X
	}
	return penX
}

// DrawStringWrappedHL paints the highlight offset by one pixel in each axis.
// GAME.EXE 0043FD00, PE32 file offset 0x03FD00.
func (r *NoxRender) DrawStringWrappedHL(face font.Face, text string, rect image.Rectangle) int {
	return r.drawWrappedText(face, textRun{text: text}, rect, TextHighlight)
}

func (r *NoxRender) wrappedGlyphAdvance(face font.Face, char rune) (int, bool) {
	advance, found := face.GlyphAdvance(char)
	if !found {
		advance, found = face.GlyphAdvance('?')
	}
	return advance.Round() + r.text.extraGlyphAdvance, found
}

// layoutWrappedText_43F840 walks the measurement and draw break points.
// GAME.EXE PE32 file offsets 0x03F840 and 0x03FAF0.
func (r *NoxRender) layoutWrappedText_43F840(face font.Face, text textRun, maxWidth, maxHeight int, drawLine func(textRun, int)) (image.Point, bool) {
	lineHeight := r.FontHeight(face)
	measureWidth, lineWidth, lineY := 0, 0, 0
	scanLineStart, drawStart, lastSpace, widthAtLastSpace := 0, 0, -1, 0
	var previous rune
	for scan := 0; scan < text.length(); {
		char, charSize := text.charAt(scan)
		if char == 0 {
			text = text.slice(0, scan)
			break
		}
		next, drawEnd, delimiterSize := scan+charSize, -1, 0
		switch char {
		case '\t':
			lineWidth = nextTextTabOffset(lineWidth, r.text.tabWidth)
		case '\r', '\n':
			if previous == '\r' {
				drawStart += charSize
			} else {
				drawEnd, delimiterSize = scan, charSize
			}
		default:
			if char == ' ' {
				lastSpace, widthAtLastSpace = scan, measureWidth
			}
			advance, found := r.wrappedGlyphAdvance(face, char)
			if found {
				lineWidth += advance
				if maxWidth > 0 && lineWidth > maxWidth && lastSpace >= 0 {
					drawEnd, delimiterSize = lastSpace, 1
					next, measureWidth = lastSpace+1, widthAtLastSpace
					lastSpace = -1
				} else if maxWidth > 0 && lineWidth > maxWidth && scan > scanLineStart {
					// 0043FC29 flushes through the boundary before the preceding glyph.
					drawEnd, next = scan-text.previousCharSize(scan), scan
					measureWidth = max(measureWidth, lineWidth-advance)
				} else {
					measureWidth = max(measureWidth, lineWidth)
				}
			}
		}
		if drawEnd >= 0 {
			if drawLine != nil && drawStart <= drawEnd {
				drawLine(text.slice(drawStart, drawEnd), lineY)
			}
			drawStart = max(drawStart, drawEnd) + delimiterSize
			scanLineStart, lineWidth = next, 0
			lineY += lineHeight
			if maxHeight != 0 && lineY >= maxHeight {
				return image.Pt(measureWidth, lineY+lineHeight), false
			}
		}
		scan, previous = next, char
	}
	if drawLine != nil && drawStart <= text.length() {
		drawLine(text.slice(drawStart, text.length()), lineY)
	}
	return image.Pt(measureWidth, lineY+lineHeight), true
}

// DrawStringWrappedStyle applies the two original bold passes with the same bounds.
// GAME.EXE 0043FD80, PE32 file offset 0x03FD80.
func (r *NoxRender) DrawStringWrappedStyle(face font.Face, text string, rect image.Rectangle) int {
	return r.drawWrappedText(face, textRun{text: text}, rect, TextBold)
}

func (r *NoxRender) SplitStringWrapped(face font.Face, text string, maxWidth int) []string {
	face = r.fontOrDefault(face)
	if face == nil || text == "" {
		return nil
	}
	var lines []string
	r.layoutWrappedText_43F840(face, (textRun{text: text}).forFont(face), maxWidth, 0, func(line textRun, _ int) {
		lines = append(lines, line.String())
	})
	if len(lines) != 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// GetStringSizeWrapped measures the original wrapped text bounds.
// GAME.EXE 0043F840, PE32 file offset 0x03F840.
func (r *NoxRender) GetStringSizeWrapped(face font.Face, text string, maxWidth int) image.Point {
	return r.measureWrappedText(face, textRun{text: text}, maxWidth, TextPlain)
}

// GetStringSizeWrappedUTF16 measures a wide buffer with the same code units used to draw it.
func (r *NoxRender) GetStringSizeWrappedUTF16(face font.Face, text []uint16, maxWidth int, style TextStyle) image.Point {
	return r.measureWrappedText(face, newUTF16TextRun(text), maxWidth, style)
}

func (r *NoxRender) measureWrappedText(face font.Face, run textRun, maxWidth int, style TextStyle) image.Point {
	face = r.fontOrDefault(face)
	if face == nil {
		return image.Point{}
	}
	bold := style == TextBold && r.text.useBold
	if bold {
		r.text.extraGlyphAdvance = 1
	}
	size, _ := r.layoutWrappedText_43F840(face, run.forFont(face), maxWidth, 0, nil)
	if bold {
		r.text.extraGlyphAdvance = 0
	}
	return size
}

// GetStringSizeWrappedStyle includes the extra glyph spacing for bold text.
// GAME.EXE 0043FA80, PE32 file offset 0x03FA80.
func (r *NoxRender) GetStringSizeWrappedStyle(face font.Face, text string, maxWidth int) image.Point {
	return r.measureWrappedText(face, textRun{text: text}, maxWidth, TextBold)
}

type renderFace struct {
	r    *NoxRender
	f    font.Face
	mask bitmapGlyphMask
}

type bitmapGlyphMask struct {
	*noxfont.Bitmap
}

func (m *bitmapGlyphMask) RGBA64At(x, y int) color.RGBA64 {
	a := uint16(m.AlphaAt(x, y).A) * 0x101
	return color.RGBA64{R: a, G: a, B: a, A: a}
}

func (f *renderFace) Close() error {
	return f.f.Close()
}

func (f *renderFace) Glyph(dot fixed.Point26_6, r rune) (dr image.Rectangle, mask image.Image, maskp image.Point, advance fixed.Int26_6, ok bool) {
	dr, mask, maskp, advance, ok = f.f.Glyph(dot, r)
	if !ok && r != '?' {
		dr, mask, maskp, advance, ok = f.f.Glyph(dot, '?')
	}
	if bitmap, isBitmap := mask.(*noxfont.Bitmap); isBitmap {
		f.mask.Bitmap = bitmap
		mask = &f.mask
	}
	if ok {
		advance += fixed.I(f.r.text.extraGlyphAdvance)
	}
	return
}

func (f *renderFace) GlyphBounds(r rune) (bounds fixed.Rectangle26_6, advance fixed.Int26_6, ok bool) {
	bounds, advance, ok = f.f.GlyphBounds(r)
	if ok {
		advance += fixed.I(f.r.text.extraGlyphAdvance)
	}
	return
}

func (f *renderFace) GlyphAdvance(r rune) (advance fixed.Int26_6, ok bool) {
	advance, ok = f.f.GlyphAdvance(r)
	if ok {
		advance += fixed.I(f.r.text.extraGlyphAdvance)
	}
	return
}

func (f *renderFace) Kern(r0, r1 rune) fixed.Int26_6 {
	return f.f.Kern(r0, r1)
}

func (f *renderFace) Metrics() font.Metrics {
	return f.f.Metrics()
}
