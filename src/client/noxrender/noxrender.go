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
	Color          RGB    // 6, 24
	field9         uint32 // 9, 36
	Color32        uint32 // 10, 40
	field11        uint32 // 11, 44
}

type RenderData struct {
	useClip                  int32           // 0, 0
	imageClipBounds          image.Rectangle // PE32 offset 4. Half-open bounds for sprites and text.
	primitiveClipBounds      image.Rectangle // PE32 offset 20. Inclusive bounds for raster primitives.
	renderBounds             image.Rectangle // PE32 offset 36. Surface bounds used to limit clip rectangles.
	useAlpha                 uint32          // 13, 52
	multiplyColor            uint32          // PE32 offset 56.
	field_15                 uint32          // 15, 60
	colorMultiplierIsWhite   uint32          // PE32 offset 64.
	colorize                 uint32          // PE32 offset 68.
	field_18                 uint32          // 18, 72
	field_19                 uint32          // 19, 76
	field_20                 uint32          // 20, 80
	field_21                 uint32          // 21, 84
	field_22                 uint32          // 22, 88
	field_23                 uint32          // 23, 92
	colorMult                RGB             // 24, 96
	field_27                 uint32          // 27, 108
	field_28                 uint32          // 28, 112
	field_29                 uint32          // 29, 116
	field_30                 uint32          // 30, 120
	field_31                 uint32          // 31, 124
	field_32                 uint32          // 32, 128
	field_33                 uint32          // 33, 132
	field_34                 uint32          // 34, 136
	field_35                 uint32          // 35, 140
	field_36                 uint32          // 36, 144
	field_37                 uint32          // 37, 148
	field_38                 uint32          // 38, 152
	field_39                 uint32          // 39, 156
	field_40                 uint32          // 40, 160
	field_41                 uint32          // 41, 164
	field_42                 uint32          // 42, 168
	field_43                 uint32          // 43, 172
	color44                  RGB             // 44, 176
	field_47                 uint32          // 47, 188
	field_48                 uint32          // 48, 192
	field_49                 uint32          // 49, 196
	field_50                 uint32          // 50, 200
	field_51                 uint32          // 51, 204
	field_52                 uint32          // 52, 208
	field_53                 uint32          // 53, 212
	particleColor            RGB             // PE32 offset 216.
	field_57                 uint32          // 57, 228
	selColor                 uint32          // 58, 232
	textColor                uint32          // 59, 236
	color1                   uint32          // 60, 240
	color2                   uint32          // 61, 244
	lightColor               RGB             // 62, 248
	field_65                 uint32          // 65, 260
	materials                [16]RenderMat   // 66, 264
	ColorMultiplierIntensity uint32          // PE32 offset 1032. Original 00433CD0 writes the full word.
	alpha                    uint32          // 259, 1036
	alphaLanesLow            uint32          // PE32 offset 1040.
	alphaLanesHigh           uint32          // PE32 offset 1044.
	particleRadius           uint32          // PE32 offset 1048.
	field_263                uint32          // 263, 1052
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
	red, green, blue := uint32(r)*0x10001, uint32(g)*0x10001, uint32(b)*0x10001
	m.redLanesLow, m.redLanesHigh = red, red
	m.greenLanesLow, m.greenLanesHigh = green, green
	m.blueLanesLow, m.blueLanesHigh = blue, blue
	return int32(blue)
}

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

func (p *RenderData) Reset() {
	p.useAlpha = 0
	p.multiplyColor = 0
	p.colorize = 0
	p.colorMult = RGB{}
	p.color44 = RGB{}
	p.particleColor = RGB{}
	p.selColor = 0
	p.textColor = 0
	p.color1 = 0
	p.color2 = 0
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

func (p *RenderData) Field15() int {
	return int(p.field_15)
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

func (p *RenderData) SetColorMultiplication_4345F0(v int) { // sub_4345F0
	p.multiplyColor = uint32(v)
}

func (p *RenderData) SetColorization_434600(v int) { // nox_xxx_draw_434600
	p.colorize = uint32(v)
}

func (p *RenderData) SetColorInt44(c RGB) {
	p.color44 = c
}

func (p *RenderData) ParticleColor() RGB {
	return p.particleColor
}

func (p *RenderData) SetParticleColor_433F10(color RGB) { // nox_draw_set54RGB_433F10
	p.particleColor = color
}

func (p *RenderData) BgColor() color.Color {
	return noxcolor.RGBA5551(p.selColor)
}

func (p *RenderData) SetSelectColor(a1 uint32) {
	p.selColor = a1
}

func (p *RenderData) TextColor() color.Color {
	return noxcolor.RGBA5551(p.textColor)
}

func (p *RenderData) SetTextColor(a1 color.Color) { // nox_xxx_drawSetTextColor_434390
	p.textColor = noxcolor.ToRGBA5551Color(a1).Color32()
}

func (p *RenderData) Color() color.Color {
	return noxcolor.RGBA5551(p.color1)
}

func (p *RenderData) Color2() color.Color {
	return noxcolor.RGBA5551(p.color2)
}

func (p *RenderData) SetColor(a1 color.Color) { // nox_xxx_drawSetColor_4343E0
	p.color1 = noxcolor.ToRGBA5551Color(a1).Color32()
}

func (p *RenderData) SetColor2(a1 color.Color) { // nox_client_drawSetColor_434460
	p.color2 = noxcolor.ToRGBA5551Color(a1).Color32()
}

func (p *RenderData) SetLightColor(c RGB) {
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
	cl16 := noxcolor.ToRGBA5551Color(cl)
	m := p.material(ind)
	cl32 := cl16.Color32()
	if cl16.Color32() == m.Color32 {
		return
	}
	m.Color32 = cl32
	c := SplitColor16(uint16(cl16))
	m.Color = RGB{R: int(c.R), G: int(c.G), B: int(c.B)}
}

func (p *RenderData) ColorMultA() Color16 {
	return Color16{
		R: uint16(p.colorMult.R),
		G: uint16(p.colorMult.G),
		B: uint16(p.colorMult.B),
	}
}

func (p *RenderData) SetColorMultA(c Color16) {
	p.colorMult = RGB{R: int(c.R), G: int(c.G), B: int(c.B)}
}

func (p *RenderData) ColorMultOp(op int) Color16 {
	m := p.material(op)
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
	interlacingY               int
	interlacing                bool

	HookImageDrawXxx func(pos image.Point, sz image.Point)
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

func (r *NoxRender) SetSpriteBottomCrop_47D370(rows int) {
	if rows < 0 {
		rows = 0
	}
	r.spriteBottomCrop_973F50 = uint32(rows)
}

func (r *NoxRender) SetInterlacing(enable bool, y int) {
	r.interlacing = enable
	r.interlacingY = y & 0x1
}

func (r *NoxRender) ResetCroppedSpriteBottom_973F48() {
	r.croppedSpriteBottom_973F48 = 0
}

func (r *NoxRender) CroppedSpriteBottom_973F48() int {
	return r.croppedSpriteBottom_973F48
}
