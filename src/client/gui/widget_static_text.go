package gui

import (
	"image"
	"image/color"
	"runtime"
	"strings"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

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
	Glow   uint32  // PE32 +0x08, draw the text glow when nonzero.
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

func StaticTextDrawNoImage(win *Window, draw *WindowData) int { // nox_xxx_wndStaticDrawNoImage_488D00
	r := win.GUI().Render()
	fnt := draw.Font()

	wdata := (*StaticTextData)(win.WidgetData)
	highlight := draw.EnabledColor()
	wpos := win.GlobalPos()
	wsz := win.Size()
	x, y := wpos.X, wpos.Y
	w, h := wsz.X, wsz.Y
	if win.GetFlags().Has(StatusSmoothText) {
		r.SetTextSmooting(true)
		defer r.SetTextSmooting(false)
	}
	borderColor := draw.EnabledColor()
	var bgColor color.Color
	if win.GetFlags().Has(StatusEnabled) {
		if draw.StateFlags&0x2 != 0 {
			borderColor = draw.HighlightColor()
		}
		bgColor = draw.BackgroundColor()
	} else {
		bgColor = draw.DisabledColor()
	}
	if draw.StateFlags&0x4 != 0 {
		highlight = draw.SelectedColor()
	}
	if _, _, _, alpha := bgColor.RGBA(); alpha != 0 {
		r.DrawRectFilledOpaque(x+1, y+1, w-2, h-2, bgColor)
	}
	if _, _, _, alpha := borderColor.RGBA(); alpha != 0 {
		r.DrawBorder(x, y, w, h, borderColor)
	}
	text := alloc.GoString16(wdata.Text)
	if text == "" {
		return 1
	}
	if _, _, _, alpha := draw.TextColor().RGBA(); alpha != 0 {
		r.Data().SetTextColor(draw.TextColor())
		sz := r.GetStringSizeWrapped(fnt, text, w)
		cy := y + (h-sz.Y)/2
		if wdata.Center != 0 {
			if sz.Y > r.FontHeight(fnt) {
				dy := fnt.Metrics().CapHeight.Round()
				for i, line := range r.SplitStringWrapped(fnt, text, w) {
					if strings.TrimSpace(line) == "" {
						continue
					}
					sz := r.GetStringSizeWrapped(fnt, line, w)
					lx := x + (w-sz.X)/2
					ly := cy + dy*i
					if wdata.Glow != 0 {
						r.Data().SetTextColor(highlight)
						r.DrawStringWrapped(fnt, line, image.Rect(lx-1, ly-1, lx-1+w, ly-1))
						r.DrawStringWrapped(fnt, line, image.Rect(lx+1, ly-1, lx+1+w, ly-1))
						r.DrawStringWrapped(fnt, line, image.Rect(lx-1, ly+1, lx-1+w, ly+1))
						r.DrawStringWrapped(fnt, line, image.Rect(lx+1, ly+1, lx+1+w, ly+1))
						r.Data().SetTextColor(draw.TextColor())
						r.DrawStringWrapped(fnt, line, image.Rect(lx, ly, lx+w, ly))
					} else {
						r.DrawStringWrapped(fnt, line, image.Rect(lx, ly, lx+w, ly))
					}
				}
			} else {
				x += (w - sz.X) / 2
				if wdata.Glow != 0 {
					r.Data().SetTextColor(highlight)
					r.DrawStringWrapped(fnt, text, image.Rect(x-1, cy-1, x-1+w, cy-1))
					r.DrawStringWrapped(fnt, text, image.Rect(x+1, cy-1, x+1+w, cy-1))
					r.DrawStringWrapped(fnt, text, image.Rect(x-1, cy+1, x-1+w, cy+1))
					r.DrawStringWrapped(fnt, text, image.Rect(x+1, cy+1, x+1+w, cy+1))
					r.Data().SetTextColor(draw.TextColor())
					r.DrawStringWrapped(fnt, text, image.Rect(x, cy, x+w, cy))
				} else {
					r.DrawStringWrapped(fnt, text, image.Rect(x, cy, x+w, cy))
				}
			}
		} else if wdata.Glow != 0 {
			r.Data().SetTextColor(highlight)
			r.DrawStringWrapped(fnt, text, image.Rect(x+1, cy-1, x+1+w, cy-1))
			r.DrawStringWrapped(fnt, text, image.Rect(x+3, cy-1, x+3+w, cy-1))
			r.DrawStringWrapped(fnt, text, image.Rect(x+1, cy+1, x+1+w, cy+1))
			r.DrawStringWrapped(fnt, text, image.Rect(x+3, cy+1, x+3+w, cy+1))
			r.Data().SetTextColor(draw.TextColor())
			r.DrawStringWrapped(fnt, text, image.Rect(x+2, cy, x+2+w, cy))
		} else {
			r.DrawStringWrapped(fnt, text, image.Rect(x+2, cy, x+2+w, cy))
		}
	}
	return 1
}

func StaticDrawWithImage(win *Window, draw *WindowData) int {
	r := win.GUI().Render()

	data := (*StaticTextData)(win.WidgetData)

	wpos := win.GlobalPos()
	wsz := win.Size()
	fnt := draw.Font()
	fh := r.FontHeight(fnt)
	if win.GetFlags().Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	if bg := draw.BackgroundImage(); bg != nil {
		r.DrawImage16(bg, wpos.Add(draw.ImagePoint()))
	}
	var img *noxrender.Image
	if win.GetFlags().Has(StatusEnabled) {
		img = draw.EnabledImage()
	} else {
		img = draw.DisabledImage()
	}
	if img != nil {
		r.DrawImage16(img, wpos.Add(draw.ImagePoint()))
	}
	if str := alloc.GoString16(data.Text); str != "" {
		r.Data().SetTextColor(draw.TextColor())
		y0 := wpos.Y + wsz.Y/2 - fh/2
		if data.Center != 0 {
			tsz := r.GetStringSizeWrapped(fnt, str, 0)
			x0 := wpos.X + (wsz.X-tsz.X)/2
			rect := image.Rect(x0, y0, x0+wsz.X, y0)
			r.DrawStringWrapped(fnt, str, rect)
		} else {
			x0 := wpos.X + 2
			rect := image.Rect(x0, y0, x0+wsz.X, y0)
			r.DrawStringWrapped(fnt, str, rect)
		}
	}
	r.SetTextSmooting(false)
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
