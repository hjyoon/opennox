package noxrender

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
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
	Name    string
	File    string
	FileAlt string
	Size    int
	Font    font.Face
	Ptr     unsafe.Pointer
}

var noxFontFiles = []fontFile{
	{Name: noxfont.DefaultName, File: noxfont.DefaultFile, Size: 10},
	{Name: noxfont.LargeName, File: noxfont.LargeFile, FileAlt: noxfont.DefaultFile, Size: 16},
	{Name: noxfont.NumbersName, File: noxfont.NumbersFile, Size: 7},
	{Name: noxfont.SmallName, File: noxfont.SmallFile, Size: 9},
}

type RenderFonts struct {
	byName map[string]*fontFile
	byPtr  map[unsafe.Pointer]*fontFile
	def    font.Face
}

func (r *RenderFonts) Load(lang int) error {
	faces := make([]font.Face, len(noxFontFiles))
	for i := range noxFontFiles {
		f := &noxFontFiles[i]
		fname := f.File
		if (lang == 6 || lang == 8) && f.FileAlt != "" {
			fname = f.FileAlt
		}
		face, err := loadFont(datapath.Data(fname), f.Size)
		if err != nil {
			for _, loaded := range faces[:i] {
				loaded.Close()
			}
			return fmt.Errorf("cannot load font: %w", err)
		}
		faces[i] = face
	}

	previous := r.byPtr
	ptrs := make(map[*fontFile]unsafe.Pointer, len(previous))
	r.byName = make(map[string]*fontFile)
	r.byPtr = make(map[unsafe.Pointer]*fontFile)
	// Video reset frees the faces, but live GUI windows retain their opaque
	// FontPtr fields. Rebind those handles to the new faces instead of making
	// every existing window silently fall back to the default font.
	for ptr, f := range previous {
		if handles.IsValid(uintptr(ptr)) {
			r.byPtr[ptr] = f
			ptrs[f] = ptr
		}
	}
	for i := range noxFontFiles {
		f := &noxFontFiles[i]
		r.byName[f.Name] = f
		if f.Font != nil {
			f.Font.Close()
		}
		f.Font = faces[i]
		f.Ptr = ptrs[f]
		if f.Ptr == nil {
			f.Ptr = handles.NewPtr()
		}
		r.byPtr[f.Ptr] = f
	}
	r.def = r.FontByName(noxfont.DefaultName)
	return nil
}

func (r *RenderFonts) Free() {
	for i := range noxFontFiles {
		f := &noxFontFiles[i]
		if f.Font != nil {
			f.Font.Close()
			f.Font = nil
		}
		f.Ptr = nil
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
	return f.Font
}

func (r *RenderFonts) AsFont(ptr unsafe.Pointer) font.Face {
	if ptr == nil {
		return nil
	}
	fnt := r.byPtr[ptr]
	if fnt == nil {
		return nil
	}
	return fnt.Font
}

func (r *RenderFonts) FontPtrByName(name string) unsafe.Pointer {
	name = strings.ToLower(name)
	f := r.byName[name]
	if f == nil {
		Log.Printf("font not found: %q", name)
		return nil
	}
	return f.Ptr
}

func loadFont(path string, size int) (font.Face, error) {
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
			Size: float64(size), DPI: 72,
			Hinting: font.HintingNone,
		})
		if err != nil {
			return nil, err
		}
		return face, nil
	}
	f, err = ifs.Open(path + noxfont.Ext)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fnt, err := noxfont.Decode(f)
	if err != nil {
		return nil, err
	}
	return fnt, nil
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

func (r *NoxRender) DrawString(font font.Face, str string, pos image.Point) int { // nox_xxx_drawString_43F6E0
	if !r.p.ShouldDrawText() {
		return pos.X
	}
	font = r.fontOrDefault(font)
	if font == nil {
		return pos.X
	}
	r.text.lineOriginX = pos.X
	return r.drawStringLine(font, str, pos)
}

func (r *NoxRender) DrawStringStyle(font font.Face, str string, pos image.Point) int { // nox_xxx_drawStringStyle_43F7B0
	if !r.p.ShouldDrawText() {
		return pos.X
	}
	font = r.fontOrDefault(font)
	if font == nil {
		return pos.X
	}
	r.text.lineOriginX = pos.X
	if !r.text.useBold {
		return r.drawStringLine(font, str, pos)
	}
	r.text.extraGlyphAdvance = 1
	r.drawStringLine(font, str, pos)
	x := r.drawStringLine(font, str, pos.Add(image.Point{X: 1}))
	r.text.extraGlyphAdvance = 0
	return x
}

func (r *NoxRender) DrawStringHL(font font.Face, str string, pos image.Point) int { // nox_draw_drawStringHL_43F730
	if !r.p.ShouldDrawText() {
		return pos.X
	}
	font = r.fontOrDefault(font)
	if font == nil {
		return pos.X
	}
	r.text.lineOriginX = pos.X
	old := r.p.TextColor()
	r.p.SetTextColor(r.p.Color())
	r.drawStringLine(font, str, pos.Add(image.Point{X: 1, Y: 1}))
	r.p.SetTextColor(old)
	return r.drawStringLine(font, str, pos)
}

var lineBreakRemover = strings.NewReplacer("\n", "", "\r", "")

func (r *NoxRender) drawStringLine(font font.Face, str string, pos image.Point) int {
	return r.drawString(font, lineBreakRemover.Replace(str), pos)
}

// nextTextTabOffset follows the signed remainder in both GAME.EXE glyph
// renderers at PE32 file offsets 0x03FEC1 and 0x040391.
func nextTextTabOffset(offset, tabWidth int) int {
	if tabWidth == 0 {
		return offset
	}
	next := offset + tabWidth
	return next - next%tabWidth
}

func (r *NoxRender) drawString(fnt font.Face, s string, pos image.Point) int {
	if fnt == nil {
		return pos.X
	}
	if bitmapFont, ok := fnt.(*noxfont.Font); ok {
		return r.drawBitmapText_4407F0(bitmapFont, s, pos)
	}
	dy := fnt.Metrics().CapHeight.Round()
	r.text.face.f = fnt
	r.text.src.C = r.p.TextColor()
	r.text.dst.Image16 = *r.pix.SubImage(r.p.ImageClipBounds())
	r.text.Dot = fixed.P(pos.X, pos.Y+dy)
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
	if !r.p.ShouldDrawText() {
		return rect.Min.X
	}
	face = r.fontOrDefault(face)
	if face == nil || text == "" {
		return rect.Min.X
	}
	r.text.lineOriginX = rect.Min.X
	penX := rect.Min.X
	_, complete := r.layoutWrappedText_43F840(face, text, rect.Dx(), rect.Dy(), func(line string, lineY int) {
		penX = rect.Min.X
		if line != "" {
			penX = r.drawString(face, line, rect.Min.Add(image.Pt(0, lineY)))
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
	if !r.p.ShouldDrawText() {
		return rect.Min.X
	}
	old := r.p.TextColor()
	r.p.SetTextColor(r.p.Color())
	r.DrawStringWrapped(face, text, rect.Add(image.Pt(1, 1)))
	r.p.SetTextColor(old)
	return r.DrawStringWrapped(face, text, rect)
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
func (r *NoxRender) layoutWrappedText_43F840(face font.Face, text string, maxWidth, maxHeight int, drawLine func(string, int)) (image.Point, bool) {
	lineHeight := face.Metrics().CapHeight.Round()
	measureWidth, lineWidth, lineY := 0, 0, 0
	scanLineStart, drawStart, lastSpace, widthAtLastSpace := 0, 0, -1, 0
	var previous rune
	for scan := 0; scan < len(text); {
		char, charSize := utf8.DecodeRuneInString(text[scan:])
		if char == 0 {
			text = text[:scan]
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
					_, previousSize := utf8.DecodeLastRuneInString(text[:scan])
					drawEnd, next = scan-previousSize, scan
					measureWidth = max(measureWidth, lineWidth-advance)
				} else {
					measureWidth = max(measureWidth, lineWidth)
				}
			}
		}
		if drawEnd >= 0 {
			if drawLine != nil && drawStart <= drawEnd {
				drawLine(text[drawStart:drawEnd], lineY)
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
	if drawLine != nil && drawStart <= len(text) {
		drawLine(text[drawStart:], lineY)
	}
	return image.Pt(measureWidth, lineY+lineHeight), true
}

// DrawStringWrappedStyle applies the two original bold passes with the same bounds.
// GAME.EXE 0043FD80, PE32 file offset 0x03FD80.
func (r *NoxRender) DrawStringWrappedStyle(face font.Face, text string, rect image.Rectangle) int {
	if !r.p.ShouldDrawText() {
		return rect.Min.X
	}
	if !r.text.useBold {
		return r.DrawStringWrapped(face, text, rect)
	}
	r.text.extraGlyphAdvance = 1
	r.DrawStringWrapped(face, text, rect)
	x := r.DrawStringWrapped(face, text, rect.Add(image.Pt(1, 0)))
	r.text.extraGlyphAdvance = 0
	return x
}

func (r *NoxRender) SplitStringWrapped(face font.Face, text string, maxWidth int) []string {
	face = r.fontOrDefault(face)
	if face == nil || text == "" {
		return nil
	}
	var lines []string
	r.layoutWrappedText_43F840(face, text, maxWidth, 0, func(line string, _ int) {
		lines = append(lines, line)
	})
	if len(lines) != 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// GetStringSizeWrapped measures the original wrapped text bounds.
// GAME.EXE 0043F840, PE32 file offset 0x03F840.
func (r *NoxRender) GetStringSizeWrapped(face font.Face, text string, maxWidth int) image.Point {
	face = r.fontOrDefault(face)
	if face == nil {
		return image.Point{}
	}
	size, _ := r.layoutWrappedText_43F840(face, text, maxWidth, 0, nil)
	return size
}

// GetStringSizeWrappedStyle includes the extra glyph spacing for bold text.
// GAME.EXE 0043FA80, PE32 file offset 0x03FA80.
func (r *NoxRender) GetStringSizeWrappedStyle(face font.Face, text string, maxWidth int) image.Point {
	if !r.text.useBold {
		return r.GetStringSizeWrapped(face, text, maxWidth)
	}
	r.text.extraGlyphAdvance = 1
	size := r.GetStringSizeWrapped(face, text, maxWidth)
	r.text.extraGlyphAdvance = 0
	return size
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
