package gui

import (
	"image"
	"image/color"
	"strings"
	"unicode/utf16"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func NewWindowData() (*WindowData, func()) {
	d, free := alloc.New(WindowData{})
	d.SetHighlightColor(noxcolor.RGB5551Color(255, 255, 255))
	d.SetTextColor(noxcolor.RGB5551Color(200, 200, 200))
	d.SetEnabledColor(color.Transparent)
	d.SetDisabledColor(color.Transparent)
	d.SetSelectedColor(color.Transparent)
	d.SetBackgroundColor(color.Transparent)
	return d, free
}

type WindowData struct {
	// PE32 +0x00 (Window +0x24). 0046AE10 updates highlight (0x2).
	// 004A7F50 uses 0x4 for pressed buttons and 004A93C0 uses it for radio selection.
	StateFlags   uint32
	group        int32                 // 1, 4 (40)
	Style        StyleFlags            // 2, 8 (44)
	Status       StatusFlags           // 3, 12 (48)
	Window       *Window               // 4, 16 (52)
	BgColorVal   uint32                // 5, 20 (56)
	BgImageHnd   noxrender.ImageHandle // 6, 24 (60)
	EnColorVal   uint32                // 7, 28 (64)
	EnImageHnd   noxrender.ImageHandle // 8, 32 (68)
	HlColorVal   uint32                // 9, 36 (72)
	HlImageHnd   noxrender.ImageHandle // 10, 40 (76)
	DisColorVal  uint32                // 11, 44 (80)
	DisImageHnd  noxrender.ImageHandle // 12, 48 (84)
	SelColorVal  uint32                // 13, 52 (88)
	SelImageHnd  noxrender.ImageHandle // 14, 56 (92)
	ImgPtVal     image.Point           // 15, 60 (96)
	TextColorVal uint32                // 17, 68 (104)
	text         [64]uint16            // PE32 +0x48 (Window +0x6C), inline UTF-16 caption.
	FontPtr      unsafe.Pointer        // 50, 200 (236)
	tooltip      [64]uint16            // PE32 +0xCC (Window +0xF0), inline UTF-16 tooltip.
}

func (d *WindowData) C() unsafe.Pointer {
	return unsafe.Pointer(d)
}

func (d *WindowData) SetStateFlags(mask uint32, set bool) {
	if set {
		d.StateFlags |= mask
	} else {
		d.StateFlags &^= mask
	}
}

func (d *WindowData) Group() int {
	return int(d.group)
}

func (d *WindowData) SetGroup(v int) {
	d.group = int32(v)
}

func (d *WindowData) Text() string {
	n := alloc.StrLenS(d.text[:])
	return string(utf16.Decode(d.text[:n]))
}

func (d *WindowData) Tooltip() string {
	n := alloc.StrLenS(d.tooltip[:])
	return string(utf16.Decode(d.tooltip[:n]))
}

func (d *WindowData) TooltipUTF16() *uint16 { return &d.tooltip[0] }

func (d *WindowData) SetText(s string) {
	alloc.StrCopyZero16(d.text[:], s)
}

// setControlCaption_4A9261 handles 0x4001 for buttons, checkboxes, and radio buttons.
// GAME.EXE PE32 file offsets 0x0A9261, 0x0A92D1, and 0x0A9446.
func (d *WindowData) setControlCaption_4A9261(event *StaticTextSetText) {
	var length int
	if event.fromNative {
		limit := len(d.text) - 1
		length = copy(d.text[:limit], alloc.String16UnitsN(event.cstr, limit))
	} else {
		text, _, _ := strings.Cut(event.Str, "\x00")
		length = alloc.StrCopyZero16(d.text[:], text)
	}
	clear(d.text[length:])
}

func (d *WindowData) TextUTF16() *uint16 { return &d.text[0] }

func (d *WindowData) SetTextUTF16(text *uint16) {
	alloc.StrCopyZero16P(d.text[:], text)
}

func (d *WindowData) SetTooltip(sm *strman.StringManager, text string) {
	text, _, _ = strings.Cut(text, "\x00")
	d.setTooltipUnits_46B000(sm, utf16.Encode([]rune(text)))
}

func (d *WindowData) SetTooltipUTF16(sm *strman.StringManager, text *uint16) {
	d.setTooltipUnits_46B000(sm, alloc.String16UnitsN(text, len(d.tooltip)))
}

// setTooltipUnits_46B000 substitutes the localized fallback for captions
// that exceed the inline field. GAME.EXE PE32 file offset 0x06B000.
func (d *WindowData) setTooltipUnits_46B000(sm *strman.StringManager, text []uint16) {
	if len(text) >= len(d.tooltip) && sm != nil {
		fallback, _, _ := strings.Cut(sm.GetStringInFile("TooltipTooLong", "gamewin.c"), "\x00")
		text = utf16.Encode([]rune(fallback))
	}
	length := copy(d.tooltip[:len(d.tooltip)-1], text)
	d.tooltip[length] = 0
}

func (d *WindowData) BackgroundColor() noxcolor.Color16 {
	return noxcolor.RGBA5551(d.BgColorVal >> 16)
}

func (d *WindowData) SetBackgroundColor(cl color.Color) {
	d.BgColorVal = noxcolor.ToRGBA5551Color(cl).Color32()
}

func (d *WindowData) EnabledColor() noxcolor.Color16 {
	return noxcolor.RGBA5551(d.EnColorVal >> 16)
}

func (d *WindowData) SetEnabledColor(cl color.Color) {
	d.EnColorVal = noxcolor.ToRGBA5551Color(cl).Color32()
}

func (d *WindowData) DisabledColor() noxcolor.Color16 {
	return noxcolor.RGBA5551(d.DisColorVal >> 16)
}

func (d *WindowData) SetDisabledColor(cl color.Color) {
	d.DisColorVal = noxcolor.ToRGBA5551Color(cl).Color32()
}

func (d *WindowData) HighlightColor() noxcolor.Color16 {
	return noxcolor.RGBA5551(d.HlColorVal >> 16)
}

func (d *WindowData) SetHighlightColor(cl color.Color) {
	d.HlColorVal = noxcolor.ToRGBA5551Color(cl).Color32()
}

func (d *WindowData) SelectedColor() noxcolor.Color16 {
	return noxcolor.RGBA5551(d.SelColorVal >> 16)
}

func (d *WindowData) SetSelectedColor(cl color.Color) {
	d.SelColorVal = noxcolor.ToRGBA5551Color(cl).Color32()
}

func (d *WindowData) TextColor() noxcolor.Color16 {
	return noxcolor.RGBA5551(d.TextColorVal >> 16)
}

func (d *WindowData) SetTextColor(cl color.Color) {
	d.TextColorVal = noxcolor.ToRGBA5551Color(cl).Color32()
}

func (d *WindowData) BackgroundImage() *noxrender.Image {
	return d.gui().r.Bag.AsImage(d.BgImageHnd)
}

func (d *WindowData) SetBackgroundImage(p *noxrender.Image) {
	d.BgImageHnd = p.C()
}

func (d *WindowData) EnabledImage() *noxrender.Image {
	return d.gui().r.Bag.AsImage(d.EnImageHnd)
}

func (d *WindowData) SetEnabledImage(p *noxrender.Image) {
	d.EnImageHnd = p.C()
}

func (d *WindowData) DisabledImage() *noxrender.Image {
	return d.gui().r.Bag.AsImage(d.DisImageHnd)
}

// SetDisabledImage writes the image reference stored by GAME.EXE 0046AE80.
func (d *WindowData) SetDisabledImage(p *noxrender.Image) {
	d.DisImageHnd = p.C()
}

func (d *WindowData) HighlightImage() *noxrender.Image {
	return d.gui().r.Bag.AsImage(d.HlImageHnd)
}

func (d *WindowData) SetHighlightImage(p *noxrender.Image) {
	d.HlImageHnd = p.C()
}

func (d *WindowData) SelectedImage() *noxrender.Image {
	return d.gui().r.Bag.AsImage(d.SelImageHnd)
}

func (d *WindowData) SetSelectedImage(p *noxrender.Image) {
	d.SelImageHnd = p.C()
}

func (d *WindowData) FontC() unsafe.Pointer {
	return d.FontPtr
}

func (d *WindowData) SetFont(font unsafe.Pointer) {
	d.FontPtr = font
}

func (d *WindowData) ImagePoint() image.Point {
	return d.ImgPtVal
}

func (d *WindowData) SetImagePoint(p image.Point) {
	d.ImgPtVal = p
}

func (d *WindowData) SetDefaults(def StyleDefaults) {
	d.SetEnabledColor(def.EnabledColor)
	d.SetHighlightColor(def.HighlightColor)
	d.SetDisabledColor(def.DisabledColor)
	d.SetBackgroundColor(def.BackgroundColor)
	d.SetSelectedColor(def.SelectedColor)
	d.SetTextColor(def.TextColor)
}

func (d *WindowData) Font() font.Face {
	return d.gui().r.Fonts.AsFont(d.FontPtr)
}

type Borders struct {
	CornerUL        *noxrender.Image
	CornerUR        *noxrender.Image
	CornerLL        *noxrender.Image
	CornerLR        *noxrender.Image
	Horizontal      *noxrender.Image
	HorizontalShort *noxrender.Image
	Vertical        *noxrender.Image
	VerticalShort   *noxrender.Image
}
