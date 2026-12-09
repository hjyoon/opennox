package gui

import (
	"image"
	"runtime"
	"slices"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func init() {
	RegisterWindowPointerEvent(&StaticTextSetText{}, func(textAddress unsafe.Pointer, legacyValue uintptr) WindowEvent {
		text := (*uint16)(textAddress)
		return &StaticTextSetText{
			Str:        alloc.GoString16(text),
			Val:        int(legacyValue),
			cstr:       text,
			fromNative: true,
		}
	})
	RegisterWindowEvent(StaticTextGetText{}, func(_, _ uintptr) WindowEvent {
		return StaticTextGetText{}
	})
}

const (
	eventStaticTextPref    = 0x4000
	EventStaticTextSetText = eventStaticTextPref + 1 // 0x4001
	eventStaticTextGetText = eventStaticTextPref + 2 // 0x4002
)

type StaticTextData struct {
	Text   *uint16 // PE32 +0x00, borrowed UTF-16 buffer.
	Center uint32  // PE32 +0x04, center the text horizontally when nonzero.
	Glow   uint32  // PE32 +0x08, draw the plain label glow when nonzero.
}

func (d *StaticTextData) CWidgetData() unsafe.Pointer {
	return unsafe.Pointer(d)
}

func (d *StaticTextData) setText(text *uint16, pin *runtime.Pinner) {
	if d.Text == text {
		return
	}
	d.Text = nil
	pin.Unpin()
	if text != nil {
		pin.Pin(text)
		d.Text = text
	}
}

func (g *GUI) NewStaticText(par *Window, id uint, px, py, w, h int, center, glow bool, text string) *Window {
	draw, dfree := NewWindowData()
	defer dfree()
	*draw = *par.DrawData()

	draw.Window = par
	draw.Style |= StyleStaticText
	status := StatusSmoothText | StatusNoFocus

	iglow := 0
	if glow {
		iglow = 1
	}
	icenter := 0
	if center {
		icenter = 1
	}
	win := g.NewStaticTextRaw(par, status, px, py, w, h, draw, &StaticTextData{
		Text:   alloc.InternCString16(text),
		Center: uint32(icenter),
		Glow:   uint32(iglow),
	})
	win.SetID(id)
	if par != nil {
		par.DispatchWindowMessage(WindowNewChild{ID: id})
	}
	return win
}

// NewStaticTextRaw copies the original static text widget record.
// GAME.EXE 00489300, PE32 file offset 0x089300.
func (g *GUI) NewStaticTextRaw(parent *Window, status StatusFlags, x, y, width, height int, draw *WindowData, data *StaticTextData) *Window {
	draw.Style &^= StyleTabStop
	if !draw.Style.Has(StyleStaticText) {
		return nil
	}
	var textPin runtime.Pinner
	var release func()
	win := g.NewWindowRaw(parent, status, x, y, width, height, func(win *Window, e WindowEvent) WindowEventResp {
		return handleStaticTextMessage_489390(win, e, &textPin, release)
	})
	if win == nil {
		return nil
	}
	// GAME.EXE 004893E0, PE32 file offset 0x0893E0.
	drawStaticText := StaticTextDrawNoImage
	if win.GetFlags().Has(StatusImage) {
		drawStaticText = StaticDrawWithImage
	}
	win.SetAllFuncs(handleStaticTextInput_489420, drawStaticText, nil)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)
	stored, free := newGUIData(g, StaticTextData{})
	stored.Center, stored.Glow = data.Center, data.Glow
	stored.setText(data.Text, &textPin)
	win.WidgetData = unsafe.Pointer(stored)
	release = func() {
		if free == nil {
			return
		}
		if win.WidgetData == unsafe.Pointer(stored) {
			win.WidgetData = nil
		}
		free()
		free = nil
		textPin.Unpin()
	}
	win.AddCleanup(release)
	return win
}

// handleStaticTextMessage_489390 manages the borrowed text buffer.
// GAME.EXE PE32 file offset 0x089390.
func handleStaticTextMessage_489390(win *Window, e WindowEvent, textPin *runtime.Pinner, release func()) WindowEventResp {
	data := (*StaticTextData)(win.WidgetData)
	switch e.EventCode() {
	case (WindowDestroy{}).EventCode():
		if release != nil {
			release()
		}
	case EventStaticTextSetText:
		if data == nil {
			return nil
		}
		var text *uint16
		if set, ok := e.(*StaticTextSetText); ok {
			// A Go caller can explicitly clear a dynamic label with an empty string.
			if !set.fromNative && set.Str == "" {
				data.setText(nil, textPin)
				return nil
			}
			text = set.cStr()
		} else {
			word, _ := e.EventArgsC()
			text = (*uint16)(windowEventArg1Pointer(e, word))
		}
		if text != nil {
			data.setText(text, textPin)
		}
	case eventStaticTextGetText:
		if data != nil {
			return windowPointerResp{address: unsafe.Pointer(data.Text)}
		}
	}
	return nil
}

// handleStaticTextInput_489420 acknowledges navigation key transitions.
// GAME.EXE PE32 file offset 0x089420.
func handleStaticTextInput_489420(_ *Window, e WindowEvent) WindowEventResp {
	if e.EventCode() != EventKeyPress {
		return nil
	}
	keyWord, _ := e.EventArgsC()
	switch uint32(keyWord) {
	case uint32(keybind.KeyTab), uint32(keybind.KeyRight), uint32(keybind.KeyDown),
		uint32(keybind.KeyUp), uint32(keybind.KeyLeft):
		return RawEventResp(1)
	}
	return nil
}

// StaticTextDrawNoImage draws a plain static text frame and its label.
// GAME.EXE 00488D00, PE32 file offset 0x088D00.
func StaticTextDrawNoImage(win *Window, draw *WindowData) int {
	return drawStaticTextNoImage(win, draw, false)
}

func DrawStaticTextWithTextOutline(win *Window, draw *WindowData) int {
	return drawStaticTextNoImage(win, draw, true)
}

func drawStaticTextNoImage(win *Window, draw *WindowData, textOutline bool) int {
	r := win.GUI().Render()
	defer r.SetTextSmooting(false)
	if win.GetFlags().Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	pos, size := win.GlobalPos(), win.Size()
	background, border := draw.BgColorVal, draw.EnColorVal
	if !win.GetFlags().Has(StatusEnabled) {
		background = draw.DisColorVal
	} else if draw.StateFlags&0x2 != 0 {
		border = draw.HlColorVal
	}
	if background != noxcolor.Transparent32RGBA5551 {
		fill := noxcolor.RGBA5551(background)
		r.Data().SetColor2(fill)
		r.DrawRectFilledOpaque(pos.X+1, pos.Y+1, size.X-2, size.Y-2, fill)
	}
	if border != noxcolor.Transparent32RGBA5551 {
		outline := noxcolor.RGBA5551(border)
		r.Data().SetColor2(outline)
		r.DrawBorder(pos.X, pos.Y, size.X, size.Y, outline)
	}
	data := (*StaticTextData)(win.WidgetData)
	if data.Text == nil || draw.TextColorVal == noxcolor.Transparent32RGBA5551 {
		return 1
	}
	face := draw.Font()
	textColor := noxcolor.RGBA5551(draw.TextColorVal)
	glowColor := noxcolor.RGBA5551(draw.EnColorVal)
	if draw.StateFlags&0x4 != 0 {
		glowColor = noxcolor.RGBA5551(draw.SelColorVal)
	}
	if textOutline {
		glowColor = noxcolor.RGB5551Color(0, 0, 0)
	}
	glow := data.Glow != 0 || textOutline
	r.Data().SetTextColor(textColor)
	// 00488E11 passes the borrowed WCHAR buffer directly to the renderer.
	text := alloc.String16Units(data.Text)
	textSize := r.GetStringSizeWrappedUTF16(face, text, size.X, noxrender.TextPlain)
	// 00488E39 subtracts the truncated half of the text height.
	pos.Y += size.Y/2 - textSize.Y/2
	if data.Center == 0 {
		pos.X += 2
	} else {
		fontHeight := r.FontHeight(face)
		if textSize.Y > fontHeight {
			for {
				end := staticTextCenteredLineEnd_488F87(r, face, text, size.X, fontHeight)
				line := text[:end]
				lineSize := r.GetStringSizeWrappedUTF16(face, line, size.X, noxrender.TextPlain)
				linePos := pos.Add(image.Pt((size.X-lineSize.X)/2, 0))
				drawStaticTextLabel(r, face, line, linePos, size.X, textColor, glowColor, glow)
				if end == len(text) {
					break
				}
				pos.Y += lineSize.Y + 1 // 004891B8 advances past the measured line.
				text = text[end+1:]
			}
			return 1
		}
		pos.X += (size.X - textSize.X) / 2
	}
	drawStaticTextLabel(r, face, text, pos, size.X, textColor, glowColor, glow)
	return 1
}

// staticTextCenteredLineEnd_488F87 tests prefixes up to a space or a newline.
// GAME.EXE PE32 file offset 0x088F87.
// The original temporary line address and byte capacity are at 006F7B24 and 006F7B28.
func staticTextCenteredLineEnd_488F87(r *noxrender.NoxRender, face font.Face, text []uint16, width, fontHeight int) int {
	previousEnd := 0
	for start := 0; ; {
		end := len(text)
		if boundary := slices.IndexFunc(text[start:], func(unit uint16) bool {
			return unit == ' ' || unit == '\n'
		}); boundary >= 0 {
			end = start + boundary
		}
		if r.GetStringSizeWrappedUTF16(face, text[:end], width, noxrender.TextPlain).Y > fontHeight {
			if previousEnd != 0 {
				return previousEnd
			}
			return end
		}
		if end == len(text) || text[end] == '\n' {
			return end
		}
		previousEnd, start = end, end+1
	}
}

// The plain draw paths at 00488E84, 004890D8 and 004891E8 paint the same glow.
func drawStaticTextLabel(r *noxrender.NoxRender, face font.Face, text []uint16, pos image.Point, width int, textColor, glowColor noxcolor.Color16, glow bool) {
	rect := image.Rectangle{Min: pos, Max: pos.Add(image.Pt(width, 0))}
	if glow {
		r.Data().SetTextColor(glowColor)
		for _, offset := range [...]image.Point{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			r.DrawStringWrappedUTF16(face, text, rect.Add(offset), noxrender.TextPlain)
		}
		r.Data().SetTextColor(textColor)
	}
	r.DrawStringWrappedUTF16(face, text, rect, noxrender.TextPlain)
}

// StaticDrawWithImage draws the background, state overlay, and text.
// GAME.EXE 00489550, PE32 file offset 0x089550.
func StaticDrawWithImage(win *Window, draw *WindowData) int {
	r := win.GUI().Render()
	defer r.SetTextSmooting(false)
	if win.GetFlags().Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	pos, size := win.GlobalPos(), win.Size()
	// The image handles come from the draw argument, and the offsets belong to the window.
	spritePos := pos.Add(win.DrawData().ImagePoint())
	sprites := r.GetBag()
	if bg := sprites.AsImage(draw.BgImageHnd); bg != nil {
		r.DrawImage16(bg, spritePos)
	}
	overlay := draw.EnImageHnd
	if !win.GetFlags().Has(StatusEnabled) {
		overlay = draw.DisImageHnd
	}
	if img := sprites.AsImage(overlay); img != nil {
		r.DrawImage16(img, spritePos)
	}
	data := (*StaticTextData)(win.WidgetData)
	if data.Text != nil {
		face := draw.Font()
		// The image draw at 0048960F also keeps the borrowed WCHAR buffer.
		text := alloc.String16Units(data.Text)
		r.Data().SetTextColor(noxcolor.RGBA5551(draw.TextColorVal))
		pos.Y += size.Y/2 - r.FontHeight(face)/2
		if data.Center != 0 {
			textWidth := r.GetStringSizeWrappedUTF16(face, text, 0, noxrender.TextPlain).X
			pos.X += (size.X - textWidth) / 2
		} else {
			pos.X += 2
		}
		r.DrawStringWrappedUTF16(face, text, image.Rectangle{Min: pos, Max: pos.Add(image.Pt(size.X, 0))}, noxrender.TextPlain)
	}
	return 1
}

var _ WindowEvent = &StaticTextSetText{}

type StaticTextSetText struct {
	Str        string
	Val        int
	cstr       *uint16
	fromNative bool
}

func (*StaticTextSetText) EventCode() int { return EventStaticTextSetText }
func (ev *StaticTextSetText) cStr() *uint16 {
	if ev.cstr == nil && !ev.fromNative {
		ev.cstr = alloc.InternCString16(ev.Str)
	}
	return ev.cstr
}
func (ev *StaticTextSetText) EventArgsC() (uintptr, uintptr) {
	return uintptr(unsafe.Pointer(ev.cStr())), uintptr(ev.Val)
}

var _ WindowEvent = StaticTextGetText{}

type StaticTextGetText struct{}

func (StaticTextGetText) EventCode() int { return eventStaticTextGetText }
func (StaticTextGetText) EventArgsC() (uintptr, uintptr) {
	return 0, 0
}
