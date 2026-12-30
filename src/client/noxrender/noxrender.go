package noxrender

import (
	"image"
	"image/color"
	"image/draw"
	"log/slog"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noximage"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var Log = log.New("render")

type RGB struct {
	R, G, B int
}

type Framer interface {
	Frame() uint32
}

func NewRenderData() (*RenderData, func()) {
	d, free := alloc.New(RenderData{})
	d.Reset()
	return d, free
}

// NewRenderDataHigh provides the same reset state with an explicit high
// foreign allocation for pointer-width fixtures.
func NewRenderDataHigh() (*RenderData, func()) {
	d, free := alloc.NewHigh(RenderData{})
	d.Reset()
	return d, free
}

type RenderMat struct {
	redLanesLow    uint32 // PE32 offset 0.
	redLanesHigh   uint32 // PE32 offset 4.
	greenLanesLow  uint32 // PE32 offset 8.
	greenLanesHigh uint32 // PE32 offset 12.
	blueLanesLow   uint32 // PE32 offset 16.
	blueLanesHigh  uint32 // PE32 offset 20.
	Color          RGB    // PE32 offset 24. Scalar color components.
	colorPadding   uint32 // PE32 offset 36.
	Color32        uint32 // PE32 offset 40. Packed RGB5551 material color.
	stridePadding  uint32 // PE32 offset 44. The original material stride is 48 bytes.
}

type RenderData struct {
	useClip                   int32           // PE32 offset 0.
	imageClipBounds           image.Rectangle // PE32 offset 4. Half-open bounds for sprites and text.
	primitiveClipBounds       image.Rectangle // PE32 offset 20. Inclusive bounds for raster primitives.
	renderBounds              image.Rectangle // PE32 offset 36. Surface bounds used to limit clip rectangles.
	useAlpha                  uint32          // PE32 offset 52.
	multiplyColor             uint32          // PE32 offset 56.
	cursorColorMultiplication uint32          // PE32 offset 60. Original threaded cursor flag, written at 0048B69A.
	colorMultiplierIsWhite    uint32          // PE32 offset 64.
	colorize                  uint32          // PE32 offset 68.
	multiplyRedLanesLow       uint32          // PE32 offset 72. Original 00433D74.
	multiplyRedLanesHigh      uint32          // PE32 offset 76. Original 00433D81.
	multiplyGreenLanesLow     uint32          // PE32 offset 80. Original 00433DB6.
	multiplyGreenLanesHigh    uint32          // PE32 offset 84. Original 00433DC3.
	multiplyBlueLanesLow      uint32          // PE32 offset 88. Original 00433DF9.
	multiplyBlueLanesHigh     uint32          // PE32 offset 92. Original 00433E05.
	spriteColorMultiplier     RGB             // PE32 offset 96. Scalar RGB written by 00433CD0.
	spriteColorPadding        uint32          // PE32 offset 108.
	cursorRedLanesLow         uint32          // PE32 offset 112. Original 0048B745.
	cursorRedLanesHigh        uint32          // PE32 offset 116. Original 0048B752.
	cursorGreenLanesLow       uint32          // PE32 offset 120. Original 0048B787.
	cursorGreenLanesHigh      uint32          // PE32 offset 124. Original 0048B794.
	cursorBlueLanesLow        uint32          // PE32 offset 128. Original 0048B7CA.
	cursorBlueLanesHigh       uint32          // PE32 offset 132. Original 0048B7D7.
	cursorRed                 uint32          // PE32 offset 136. Original 0048B6DC.
	cursorGreen               uint32          // PE32 offset 140. Original 0048B6EE.
	cursorBlue                uint32          // PE32 offset 144. Original 0048B6FA.
	cursorColorPadding        uint32          // PE32 offset 148.
	reservedColorWord_98      uint32          // PE32 offset 152.
	reservedColorWord_9C      uint32          // PE32 offset 156.
	reservedColorWord_A0      uint32          // PE32 offset 160.
	reservedColorWord_A4      uint32          // PE32 offset 164.
	reservedColorWord_A8      uint32          // PE32 offset 168.
	reservedColorWord_AC      uint32          // PE32 offset 172.
	secondaryRGB              RGB             // PE32 offset 176. Written by original 00433E80.
	secondaryRGBPadding       uint32          // PE32 offset 188.
	particleRedLanesLow       uint32          // PE32 offset 192. Original 00433F98.
	particleRedLanesHigh      uint32          // PE32 offset 196. Original 00433FA8.
	particleGreenLanesLow     uint32          // PE32 offset 200. Original 00433FE0.
	particleGreenLanesHigh    uint32          // PE32 offset 204. Original 00433FF0.
	particleBlueLanesLow      uint32          // PE32 offset 208. Original 00434029.
	particleBlueLanesHigh     uint32          // PE32 offset 212. Original 00434035.
	particleColor             RGB             // PE32 offset 216. Scalar RGB written by 00433F10.
	particleColorPadding      uint32          // PE32 offset 228.
	backgroundColor           uint32          // PE32 offset 232. Screen fill at 0044091B.
	textColor                 uint32          // PE32 offset 236.
	primitiveColor            uint32          // PE32 offset 240.
	secondaryPrimitiveColor   uint32          // PE32 offset 244.
	lightColor                RGB             // PE32 offset 248.
	lightColorPadding         uint32          // PE32 offset 260.
	materials                 [16]RenderMat   // PE32 offset 264. Original 004340CF indexes by the material stride.
	ColorMultiplierIntensity  uint32          // PE32 offset 1032. Original 00433CD0 writes the full word.
	alpha                     uint32          // PE32 offset 1036.
	alphaLanesLow             uint32          // PE32 offset 1040.
	alphaLanesHigh            uint32          // PE32 offset 1044.
	particleRadius            uint32          // PE32 offset 1048.
	stridePadding             uint32          // PE32 offset 1052. Original 00444983 copies all 1056 bytes.
}

func (p *RenderData) C() unsafe.Pointer {
	return unsafe.Pointer(p)
}

func (p *RenderData) material(ind int) *RenderMat {
	return &p.materials[ind]
}

func (p *RenderData) SetMaterialRGB(ind int, r, g, b int) {
	p.SetMaterialRGBWithExpansion(ind, r, g, b, false)
}

// SetMaterialRGBWithExpansion retains the optional four-lane channel values
// and the scalar result of the native material callback.
func (p *RenderData) SetMaterialRGBWithExpansion(ind int, r, g, b int, expand bool) int32 {
	if ind < 0 || ind >= 16 {
		return int32(ind)
	}
	r = r & 0xFF
	g = g & 0xFF
	b = b & 0xFF
	m := p.material(ind)
	m.Color = RGB{R: r, G: g, B: b}
	m.Color32 = noxcolor.RGB5551Color(byte(r), byte(g), byte(b)).Color32()
	if !expand {
		return 0
	}
	m.expandChannels()
	return int32(m.blueLanesLow)
}

func (m *RenderMat) expandChannels() {
	red := uint32(m.Color.R) * 0x10001
	green := uint32(m.Color.G) * 0x10001
	blue := uint32(m.Color.B) * 0x10001
	m.redLanesLow, m.redLanesHigh = red, red
	m.greenLanesLow, m.greenLanesHigh = green, green
	m.blueLanesLow, m.blueLanesHigh = blue, blue
}

// ClipFlag reads the original clipping word at GAME.EXE 0049F6E0.
func (p *RenderData) ClipFlag() int32 {
	return p.useClip
}

func (p *RenderData) SetClipFlag(value int32) {
	p.useClip = value
}

func (p *RenderData) Clip() bool {
	return p.useClip != 0
}

func (p *RenderData) SetClip(v bool) {
	if v {
		p.useClip = 1
	} else {
		p.useClip = 0
	}
}

func (p *RenderData) ImageClipBounds() image.Rectangle {
	return p.imageClipBounds
}

func (p *RenderData) SetImageClipBounds(r image.Rectangle) {
	p.imageClipBounds = r
}

func (p *RenderData) PrimitiveClipBounds() image.Rectangle {
	return p.primitiveClipBounds
}

func (p *RenderData) SetPrimitiveClipBounds(r image.Rectangle) {
	p.primitiveClipBounds = r
}

func (p *RenderData) RenderBounds() image.Rectangle {
	return p.renderBounds
}

func (p *RenderData) SetRenderBounds(r image.Rectangle) {
	p.renderBounds = r
}

// renderRectPE32 adds each origin and extent as a signed DWORD.
func renderRectPE32(origin, size image.Point) image.Rectangle {
	x, y := int32(origin.X), int32(origin.Y)
	return image.Rectangle{
		Min: image.Pt(int(x), int(y)),
		Max: image.Pt(int(x+int32(size.X)), int(y+int32(size.Y))),
	}
}

// SetRenderClipRect_49F6F0 intersects the requested rectangle with the render bounds.
// GAME.EXE leaves all clip state intact on an empty intersection.
func (p *RenderData) SetRenderClipRect_49F6F0(origin, size image.Point) bool {
	bounds := renderRectPE32(origin, size).Intersect(p.renderBounds)
	if bounds.Empty() {
		return false
	}
	p.imageClipBounds = bounds
	bounds.Max = bounds.Max.Sub(image.Pt(1, 1))
	p.primitiveClipBounds = bounds
	return true
}

func (p *RenderData) Reset() {
	p.useAlpha = 0
	p.multiplyColor = 0
	p.colorize = 0
	p.spriteColorMultiplier = RGB{}
	p.secondaryRGB = RGB{}
	p.particleColor = RGB{}
	p.backgroundColor = 0
	p.textColor = 0
	p.primitiveColor = 0
	p.secondaryPrimitiveColor = 0
	p.lightColor = RGB{R: 25, G: 25, B: 25}
	p.alpha = 0xFF
	p.alphaLanesLow = 0xFF00FF
	p.alphaLanesHigh = 0xFF00FF
	p.particleRadius = 0
}

func (p *RenderData) IsAlphaEnabled() bool {
	return p.useAlpha != 0
}

func (p *RenderData) SetAlphaEnabled(enabled bool) { // nox_client_drawEnableAlpha_434560
	if enabled {
		p.useAlpha = 1
	} else {
		p.useAlpha = 0
	}
}

func (p *RenderData) ColorMultiplicationEnabled() bool {
	return p.multiplyColor != 0
}

func (p *RenderData) CursorColorMultiplication() int {
	return int(p.cursorColorMultiplication)
}

func (p *RenderData) ColorMultiplierIsWhite() bool {
	return p.colorMultiplierIsWhite != 0
}

func (p *RenderData) SetColorMultiplierIsWhite(v bool) {
	if v {
		p.colorMultiplierIsWhite = 1
	} else {
		p.colorMultiplierIsWhite = 0
	}
}

func (p *RenderData) ColorizationEnabled() bool {
	return p.colorize != 0
}

func (p *RenderData) SetColorMultiplication_4345F0(mode int) {
	p.multiplyColor = uint32(mode)
}

func (p *RenderData) SetColorization_434600(mode int) {
	p.colorize = uint32(mode)
}

func (p *RenderData) SetSecondaryRGB_433E80(value RGB) {
	p.secondaryRGB = value
}

func (p *RenderData) ParticleColor() RGB {
	return p.particleColor
}

func (p *RenderData) SetParticleColor_433F10(color RGB) { // nox_draw_set54RGB_433F10
	p.particleColor = RGB{R: color.R & 0xff, G: color.G & 0xff, B: color.B & 0xff}
}

func (p *RenderData) BgColor() color.Color {
	return noxcolor.RGBA5551(p.backgroundColor)
}

func (p *RenderData) BackgroundColorPacked() uint32 {
	return p.backgroundColor
}

// SetBackgroundColorPacked sets the screen fill color at GAME.EXE 00434350.
func (p *RenderData) SetBackgroundColorPacked(word uint32) {
	p.backgroundColor = word
}

// SetSelectColor is the original Go name for the packed background setter.
func (p *RenderData) SetSelectColor(packed uint32) {
	p.SetBackgroundColorPacked(packed)
}

func (p *RenderData) TextColor() color.Color {
	return noxcolor.RGBA5551(p.textColor)
}

func (p *RenderData) TextColorPacked() uint32 {
	return p.textColor
}

func (p *RenderData) SetTextColor(value color.Color) {
	p.SetTextColorPacked(noxcolor.ToRGBA5551Color(value).Color32())
}

// SetTextColorPacked stores the original caption color word at 00434390.
func (p *RenderData) SetTextColorPacked(word uint32) {
	p.textColor = word
}

func (p *RenderData) Color() color.Color {
	return noxcolor.RGBA5551(p.primitiveColor)
}

func (p *RenderData) ColorPacked() uint32 {
	return p.primitiveColor
}

func (p *RenderData) Color2() color.Color {
	return noxcolor.RGBA5551(p.secondaryPrimitiveColor)
}

func (p *RenderData) Color2Packed() uint32 {
	return p.secondaryPrimitiveColor
}

func (p *RenderData) SetColor(value color.Color) {
	p.SetColorPacked(noxcolor.ToRGBA5551Color(value).Color32())
}

// SetColorPacked stores the original primary color word at 004343E0.
func (p *RenderData) SetColorPacked(word uint32) {
	p.primitiveColor = word
}

func (p *RenderData) SetColor2(value color.Color) {
	p.SetColor2Packed(noxcolor.ToRGBA5551Color(value).Color32())
}

// SetColor2Packed stores the original primitive color word at 00434460.
func (p *RenderData) SetColor2Packed(word uint32) {
	p.secondaryPrimitiveColor = word
}

func (p *RenderData) SetLightColor_434990(c RGB) {
	if p == nil {
		return
	}
	p.lightColor = c
}

func (p *RenderData) GetLightColor() RGB {
	return p.lightColor
}

func (p *RenderData) SetMaterial(ind int, cl color.Color) {
	if ind < 0 || ind >= 16 {
		return
	}
	p.SetMaterialPackedWithExpansion(ind, noxcolor.ToRGBA5551Color(cl).Color32(), false)
}

// SetMaterialPackedWithExpansion follows GAME.EXE 004341D0. The full word
// controls the cache hit. Only scalar RGB decoding uses the low 16 bits.
func (p *RenderData) SetMaterialPackedWithExpansion(ind int, packed uint32, expand bool) {
	if ind < 0 || ind >= 16 {
		return
	}
	m := p.material(ind)
	if packed == m.Color32 {
		return
	}
	c := SplitColor16(uint16(packed))
	m.Color = RGB{R: int(c.R), G: int(c.G), B: int(c.B)}
	m.Color32 = packed
	if expand {
		m.expandChannels()
	}
}

func (p *RenderData) MaterialPacked(index int) uint32 {
	return p.material(index).Color32
}

func (p *RenderData) SpriteColorMultiplier() Color16 {
	return Color16{
		R: uint16(p.spriteColorMultiplier.R),
		G: uint16(p.spriteColorMultiplier.G),
		B: uint16(p.spriteColorMultiplier.B),
	}
}

func (p *RenderData) SetSpriteColorMultiplier(value Color16) {
	p.spriteColorMultiplier = RGB{R: int(value.R), G: int(value.G), B: int(value.B)}
}

func (p *RenderData) MaterialRGB(index int) Color16 {
	m := p.material(index)
	return Color16{
		R: uint16(m.Color.R),
		G: uint16(m.Color.G),
		B: uint16(m.Color.B),
	}
}

func (p *RenderData) Alpha() byte {
	return byte(p.alpha)
}

func (p *RenderData) SetAlpha(alpha byte) { // nox_client_drawSetAlpha_434580
	if p.Alpha() != alpha {
		p.alpha = uint32(alpha)
		packedAlpha := uint64(alpha) | (uint64(alpha) << 16)
		packedAlpha &= 0xffffffff
		packedAlpha <<= 16
		packedAlpha = (packedAlpha & 0xffffffff00000000) | uint64(alpha) | (packedAlpha & 0xffffffff)
		packedAlpha <<= 16
		p.alphaLanesLow = uint32(alpha) | uint32(packedAlpha)
		p.alphaLanesHigh = uint32(packedAlpha >> 32)
	}
}

func (p *RenderData) SetParticleRadius_434080(radius int) {
	p.particleRadius = uint32(radius)
}

func (p *RenderData) ParticleRadius() uint32 {
	return p.particleRadius
}

func (p *RenderData) ShouldDrawText() bool {
	return !noxflags.HasEngine(noxflags.EngineNoTextRendering)
}

func NewRender(log *slog.Logger, f Framer) *NoxRender {
	r := &NoxRender{f: f}
	r.initText()
	r.initColorTablesRev()
	r.Part.initParticles()
	r.Bag.init(log)
	return r
}

type NoxRender struct {
	p     *RenderData
	f     Framer
	Bag   RenderSprites
	Fonts RenderFonts
	Part  renderParticles
	pix   *noximage.Image16

	colors struct {
		revTable []byte // map[Color16]byte
	}
	points []image.Point
	text   noxRenderText
	fade   noxRenderFade

	croppedSpriteBottom_973F48 int
	spriteBottomCrop_973F50    uint32
	interlacedRowParity_973F68 int
	interlacingEnabled_973F94  bool

	// OnImageDrawBounds receives sprite bounds after bottom cropping and before surface clipping.
	OnImageDrawBounds func(pos, size image.Point)
}

func (r *NoxRender) ColorIntensity(cr, cg, cb byte) byte {
	// Widen before shifting: the RGB555 table index needs all fifteen bits.
	v := ((uint16(cb) & 0xF8) >> 3) | ((uint16(cg) & 0xF8) << 2) | ((uint16(cr) & 0xF8) << 7)
	return r.colors.revTable[v]
}

func (r *NoxRender) PixBufferRect() image.Rectangle {
	return r.pix.Rect
}

func (r *NoxRender) PixBuffer() *noximage.Image16 {
	return r.pix
}

func (r *NoxRender) SetPixBuffer(pix *noximage.Image16) {
	r.pix = pix
}

func (r *NoxRender) Data() *RenderData {
	return r.p
}

func (r *NoxRender) SetData(p *RenderData) {
	r.p = p
}

func (r *NoxRender) Frame() uint32 {
	if r.f == nil {
		return 0
	}
	return r.f.Frame()
}

func (r *NoxRender) initColorTablesRev() {
	const max = 0x7FFF
	r.colors.revTable = make([]byte, max+3)
	for i := 0; i <= max; i++ {
		c := SplitColor16(uint16(i))
		r.colors.revTable[i] = byte((28*(c.B|7) + 150*(c.G|7) + 76*(c.R|7)) >> 8)
	}
}

func (r *NoxRender) CopyPixBuffer() *image.NRGBA {
	img := image.NewNRGBA(r.pix.Rect)
	draw.Draw(img, img.Rect, r.pix, r.pix.Rect.Min, draw.Src)
	return img
}

func (r *NoxRender) ClearScreen(cl color.Color) {
	fillPackedPixels(r.pix.Pix, noxcolor.ModelRGBA5551.Convert16(cl).Color16())
}

// ClearPackedScreen_440900 repeats the background DWORD from the start of each row.
// OpenNox fills the entire visible row on surfaces whose width is outside the
// original renderer's 16-pixel block sizes.
func (r *NoxRender) ClearPackedScreen_440900() {
	pix := r.pix
	word := r.Data().BackgroundColorPacked()
	width := pix.Rect.Dx()
	if pix.Stride == width && (width&1 == 0 || uint16(word) == uint16(word>>16)) {
		fillPackedPixelPairs(pix.Pix[:width*pix.Rect.Dy()], word)
		return
	}
	for y := pix.Rect.Min.Y; y < pix.Rect.Max.Y; y++ {
		fillPackedPixelPairs(pix.Row(y), word)
	}
}

func (r *NoxRender) SetSpriteBottomCrop_47D370(rows int) {
	r.spriteBottomCrop_973F50 = uint32(max(0, int32(rows)))
}

// SetInterlacing_47D400 records the row parity and enable flag from GAME.EXE 0047D400.
func (r *NoxRender) SetInterlacing_47D400(enabled bool, initialRow int) {
	r.interlacingEnabled_973F94 = enabled
	r.interlacedRowParity_973F68 = initialRow & 0x1
}

func (r *NoxRender) ResetCroppedSpriteBottom_973F48() {
	r.croppedSpriteBottom_973F48 = 0
}

func (r *NoxRender) CroppedSpriteBottom_973F48() int {
	return r.croppedSpriteBottom_973F48
}
