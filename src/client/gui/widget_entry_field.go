package gui

import (
	"image"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type EntryFieldData struct {
	Text       [512]uint16
	Field_1024 uint32
	Field_1028 uint32
	Field_1032 uint32
	Field_1036 uint32
	Field_1040 uint16
	Field_1042 int16
	Field_1044 uint32
	Field_1048 uint32
	Field_1052 uint32
}

func (d *EntryFieldData) CWidgetData() unsafe.Pointer {
	return unsafe.Pointer(d)
}

// NewEntryFieldRaw is the native-width replacement for
// nox_gui_newEntryField_488500. The original PE32 constructor passes both the
// WindowData and Window pointers through C int values, which truncates them on
// every 64-bit target.
func NewEntryFieldRaw(g *GUI, parent *Window, status StatusFlags, px, py, w, h int, draw *WindowData, opts *EntryFieldData) *Window {
	if g == nil || draw == nil || opts == nil || !draw.Style.IsEntryField() {
		return nil
	}
	win := g.NewWindowRaw(parent, status, px, py, w, h, EntryFieldProcPre)
	if win == nil {
		return nil
	}
	win.SetAllFuncs(EntryFieldProc, EntryFieldDraw, nil)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)

	d, _ := newGUIData(g, EntryFieldData{})
	*d = *opts
	clear(d.Text[:])
	if d.Field_1040 == 0 || d.Field_1040 > 256 {
		d.Field_1040 = 256
	}
	d.Field_1048 = 0
	d.Field_1052 = 0
	win.WidgetData = unsafe.Pointer(d)
	return win
}

func entryFieldData(win *Window) *EntryFieldData {
	if win == nil || win.WidgetData == nil {
		return nil
	}
	return (*EntryFieldData)(win.WidgetData)
}

func EntryFieldValue(win *Window) string {
	if d := entryFieldData(win); d != nil {
		return alloc.GoString16S(d.Text[:])
	}
	return ""
}

func SetEntryFieldValue(win *Window, text string) {
	entryFieldSetText(entryFieldData(win), text)
}

func entryFieldLen(d *EntryFieldData) int {
	if d == nil {
		return 0
	}
	return int(uint16(d.Field_1052))
}

func entryFieldSetLen(d *EntryFieldData, n int) {
	d.Field_1052 = d.Field_1052&0xffff0000 | uint32(uint16(n))
}

func entryFieldSetText(d *EntryFieldData, text string) {
	if d == nil {
		return
	}
	clear(d.Text[:])
	units := utf16.Encode([]rune(text))
	limit := min(int(d.Field_1040)-1, 255)
	if limit < 0 {
		limit = 0
	}
	n := min(len(units), limit)
	copy(d.Text[:n], units[:n])
	entryFieldSetLen(d, n)
}

func entryFieldAppend(d *EntryFieldData, ch uint16) bool {
	if d.Field_1028 != 0 && !unicode.IsDigit(rune(ch)) {
		return false
	}
	if d.Field_1032 != 0 && !unicode.IsLetter(rune(ch)) && !unicode.IsDigit(rune(ch)) {
		return false
	}
	n := entryFieldLen(d)
	limit := min(int(d.Field_1040)-1, 255)
	if n >= limit {
		return false
	}
	d.Text[n] = ch
	n++
	d.Text[n] = 0
	entryFieldSetLen(d, n)
	return true
}

// EntryFieldOnChar accepts SDL/IME text input for the currently focused edit
// control without relying on the original 32-bit global Window pointer.
func EntryFieldOnChar(win *Window, ch uint16) bool {
	d := entryFieldData(win)
	if d == nil || !win.DrawData().Style.IsEntryField() {
		return false
	}
	switch ch {
	case '\n', '\r':
		d.Field_1044 = 0
	case 7, '\b', '\t', 11, 12:
	default:
		d.Field_1044 = 1
		entryFieldAppend(d, ch)
	}
	return true
}

func entryFieldNotify(win *Window, code int, a1, a2 uintptr) {
	if parent := win.DrawData().Window; parent != nil {
		parent.Func94(AsWindowEvent(code, a1, a2))
	}
}

// EntryFieldProcPre handles control messages for an entry field without
// narrowing pointer-valued responses to the original PE32 int ABI.
func EntryFieldProcPre(win *Window, ev WindowEvent) WindowEventResp {
	d := entryFieldData(win)
	switch ev := ev.(type) {
	case WindowDestroy:
		if win.WidgetData != nil {
			alloc.FreePtr(win.WidgetData)
			win.WidgetData = nil
		}
		return RawEventResp(0)
	case WindowFocus:
		win.DrawData().Field0Set(0x2, bool(ev))
		if win.GUI().inp != nil {
			win.GUI().inp.SetTextInput(bool(ev))
		}
		a1, _ := ev.EventArgsC()
		entryFieldNotify(win, 0x4003, a1, uintptr(win.ID()))
		return RawEventResp(1)
	}
	if d == nil {
		return RawEventResp(0)
	}
	a1, _ := ev.EventArgsC()
	switch ev.EventCode() {
	case 0x401D:
		return RawEventResp(uintptr(win.WidgetData))
	case 0x401E:
		entryFieldSetText(d, alloc.GoString16((*uint16)(windowEventArg1Pointer(ev, a1))))
	}
	return RawEventResp(0)
}

// EntryFieldProc handles pointer-width-safe edit control input. It is exported
// so legacy dialog and console callbacks can delegate to it without re-entering
// the PE32 callback.
func EntryFieldProc(win *Window, ev WindowEvent) WindowEventResp {
	d := entryFieldData(win)
	if d == nil {
		return RawEventResp(0)
	}
	switch ev := ev.(type) {
	case *WindowMouseState:
		switch ev.State {
		case input.NOX_MOUSE_LEFT_DOWN:
			// Keep the release on the entry when its parent handles mouse events.
			flags := win.GetFlags()
			if flags.IsEnabled() && flags.HasNone(StatusNoFocus|StatusNoInput|StatusHidden) {
				return RawEventResp(1)
			}
			return RawEventResp(0)
		case input.NOX_MOUSE_LEFT_UP:
			win.DrawData().Field0Set(0x2, true)
			win.Focus()
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_PRESSED:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				entryFieldNotify(win, EventControlHeld, uintptr(unsafe.Pointer(win)), 0)
			}
			return RawEventResp(1)
		}
	case *WindowMouseEnterLeave:
		switch ev.Event {
		case EventMouseEnter:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				win.DrawData().Field0Set(0x2, true)
				entryFieldNotify(win, EventControlMouseEnter, uintptr(unsafe.Pointer(win)), 0)
				win.Focus()
			}
			return RawEventResp(1)
		case EventMouseLeave:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				win.DrawData().Field0Set(0x2, false)
				entryFieldNotify(win, EventControlMouseLeave, uintptr(unsafe.Pointer(win)), 0)
			}
			return RawEventResp(1)
		}
	case WindowKeyPress:
		switch ev.Key {
		case keybind.KeyEsc,
			keybind.KeyF1, keybind.KeyF2, keybind.KeyF3, keybind.KeyF4, keybind.KeyF5, keybind.KeyF6,
			keybind.KeyF7, keybind.KeyF8, keybind.KeyF9, keybind.KeyF10, keybind.KeyF11, keybind.KeyF12,
			keybind.KeyHome, keybind.KeyPgUp, keybind.KeyEnd, keybind.KeyPgDn:
			return RawEventResp(0)
		case keybind.KeyCaps:
			// Keep the input handler's Caps Lock state while the key bubbles.
			if inp := win.GUI().inp; ev.Pressed && inp != nil {
				inp.KeyToWChar(ev.Key)
			}
			return RawEventResp(0)
		}
		if !ev.Pressed {
			return RawEventResp(1)
		}
		if ev.Key == keybind.KeyEnter || ev.Key == keybind.KeyKpEnter {
			if inp := win.GUI().inp; inp != nil && inp.GetTextEditBuf() != "" {
				return RawEventResp(1)
			}
			// SDL sends committed text separately and never sends WM_CHAR's
			// CR for Return. Complete that character latch before notifying
			// the owner, while a composing IME retains its confirming Return.
			EntryFieldOnChar(win, '\r')
			entryFieldNotify(win, 0x401F, uintptr(unsafe.Pointer(win)), 0)
			return RawEventResp(1)
		}
		switch ev.Key {
		case keybind.KeyTab, keybind.KeyLeft, keybind.KeyRight, keybind.KeyUp, keybind.KeyDown:
			return RawEventResp(1)
		}
		if win.GUI().inp == nil {
			return RawEventResp(1)
		}
		ch := win.GUI().inp.KeyToWChar(ev.Key)
		if ch == 0 {
			return RawEventResp(1)
		}
		n := entryFieldLen(d)
		if ch == '\b' {
			if n > 0 {
				n--
				d.Text[n] = 0
				entryFieldSetLen(d, n)
			}
			return RawEventResp(1)
		}
		// Korean and Chinese fields receive committed characters through
		// EntryFieldOnChar. SDL also sends the underlying key event, so that
		// event must not append a second character or leak an IME scan code.
		if lang := win.GUI().inp.Language(); lang == 6 || lang == 8 {
			return RawEventResp(1)
		}
		entryFieldAppend(d, ch)
		return RawEventResp(1)
	}
	return RawEventResp(0)
}

// EntryFieldDraw renders both image-backed and color-backed entry fields using
// the native Window and WindowData layouts.
func EntryFieldDraw(win *Window, draw *WindowData) int {
	g := win.GUI()
	r := g.Render()
	if r == nil {
		return 1
	}
	d := entryFieldData(win)
	if d == nil {
		return 1
	}
	pos, sz := win.GlobalPos(), win.Size()
	flags := win.GetFlags()
	if flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
		defer r.SetTextSmooting(false)
	}
	font := draw.Font()
	fh := r.FontHeight(font)
	x, y, width := pos.X, pos.Y+(sz.Y-fh)/2, sz.X
	imageBacked := flags.Has(StatusImage)
	if imageBacked {
		img := draw.BackgroundImage()
		if !flags.IsEnabled() {
			img = draw.DisabledImage()
		}
		if img != nil {
			r.DrawImage16(img, pos.Add(draw.ImagePoint()))
		}
	} else {
		y = pos.Y + sz.Y/2 - fh/2
	}

	textColor := draw.TextColor()
	r.Data().SetTextColor(textColor)
	if label := draw.Text(); label != "" {
		bounds := image.Rect(pos.X+2, y, pos.X+sz.X, y+fh)
		if !imageBacked {
			bounds.Max = image.Pt(pos.X+2+sz.X, y)
		}
		r.DrawStringWrapped(font, label, bounds)
		labelSpace := r.GetStringSizeWrapped(font, label, 0).X + 6
		x += labelSpace
		width -= labelSpace
	}

	if !imageBacked {
		// GAME.EXE (0x488160) gives the caption its own space and aligns a
		// width-limited edit box to the right edge of the control.
		if maxWidth := int(d.Field_1042); maxWidth > 0 && width > maxWidth {
			x = pos.X + sz.X - maxWidth
			width = maxWidth
		}
		if width <= 0 || sz.Y <= 0 {
			return 1
		}
		bg, border := draw.BackgroundColor(), draw.EnabledColor()
		if !flags.IsEnabled() {
			bg = draw.DisabledColor()
		} else if draw.Field0&0x2 != 0 {
			border = draw.HighlightColor()
		}
		if _, _, _, a := bg.RGBA(); a != 0 && width > 2 && sz.Y > 2 {
			r.DrawRectFilledOpaque(x+1, pos.Y+1, width-2, sz.Y-2, bg)
		}
		if _, _, _, a := border.RGBA(); a != 0 {
			r.DrawBorder(x, pos.Y, width, sz.Y, border)
		}
	}

	x += 5
	text := alloc.GoString16(&d.Text[0])
	focused := g.Focused() == win
	var composition string
	if focused && g.inp != nil && (g.inp.Language() == 6 || g.inp.Language() == 8) {
		composition = g.inp.GetTextEditBuf()
	}
	if d.Field_1024 != 0 {
		text = strings.Repeat("*", utf8.RuneCountInString(text))
		composition = strings.Repeat("*", utf8.RuneCountInString(composition))
	}
	trimWidth := width - 5
	if !imageBacked && flags.Has(StatusOneLine) && width >= 10 {
		trimWidth = width
	}
	textWidth := r.GetStringSizeWrapped(font, text, 0).X
	compositionWidth := r.GetStringSizeWrapped(font, composition, 0).X
	for text != "" && textWidth+compositionWidth+10 > trimWidth {
		_, n := utf8.DecodeRuneInString(text)
		text = text[n:]
		textWidth = r.GetStringSizeWrapped(font, text, 0).X
	}
	for composition != "" && compositionWidth+10 > trimWidth {
		_, n := utf8.DecodeRuneInString(composition)
		composition = composition[n:]
		compositionWidth = r.GetStringSizeWrapped(font, composition, 0).X
	}
	bounds := image.Rect(x, y, pos.X+sz.X-2, y+fh)
	r.DrawStringWrapped(font, text, bounds)
	if composition != "" {
		// GAME.EXE draws the IME preview in purple after the committed text.
		bounds.Min.X += textWidth
		r.Data().SetTextColor(noxcolor.RGB5551Color(192, 0, 192))
		r.DrawStringWrapped(font, composition, bounds)
		r.Data().SetTextColor(textColor)
	}
	if focused {
		cx := x + textWidth + compositionWidth
		r.DrawRectFilledOpaque(cx, y, 2, fh, textColor)
	}
	return 1
}
