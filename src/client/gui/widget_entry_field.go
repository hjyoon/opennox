package gui

import (
	"image"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type EntryFieldData struct {
	Text                  [512]uint16 // PE32 +0x000. Committed text starts at +0x000 and IME composition at +0x200 (00488C94).
	MaskText              uint32      // PE32 +0x400. GAME.EXE 00488320 selects masked rendering.
	DigitsOnly            uint32      // PE32 +0x404. GAME.EXE 00487F2D selects the digit filter.
	AlphanumericOnly      uint32      // PE32 +0x408. GAME.EXE 00487F3F selects the alphanumeric filter.
	DirectKeyInput        uint32      // PE32 +0x40C. GAME.EXE 00487E91 selects the direct key path.
	TextCapacity          uint16      // PE32 +0x410. GAME.EXE 00487F60 reads a signed capacity that includes the terminator.
	MaxWidth              int16       // PE32 +0x412. GAME.EXE 0048828B reads the signed width limit in pixels.
	CharacterInputPending uint32      // PE32 +0x414. GAME.EXE 00487DD0 checks the character latch before Return.
	IMEListPointerPE32    uint32      // PE32 +0x418. GAME.EXE 004886B7 stores the IME candidate window.
	TextLengths           uint32      // PE32 +0x41C. Committed UTF-16 length in the low word, composition length in the high word.
}

const entryFieldTextBlockUnits = 256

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
	if int16(d.TextCapacity) > entryFieldTextBlockUnits {
		d.TextCapacity = entryFieldTextBlockUnits
	}
	d.CharacterInputPending = 0
	d.IMEListPointerPE32 = 0
	d.TextLengths = 0
	win.WidgetData = unsafe.Pointer(d)
	return win
}

func entryFieldData(win *Window) *EntryFieldData {
	if win == nil || win.WidgetData == nil {
		return nil
	}
	return (*EntryFieldData)(win.WidgetData)
}

// EntryFieldIMEPreview returns the live Korean or Chinese composition when
// the focused field takes its preview from the input handler.
func EntryFieldIMEPreview(win *Window) (text string, usesPreview bool) {
	if win == nil {
		return "", false
	}
	g := win.GUI()
	if g.Focused() != win || g.inp == nil {
		return "", false
	}
	language := g.inp.Language()
	if language != 6 && language != 8 {
		return "", false
	}
	return g.inp.GetTextEditBuf(), true
}

// EntryFieldTextBuffer returns the committed block exposed by event 0x401D.
func EntryFieldTextBuffer(win *Window) []uint16 {
	if win.isNilOrDead() {
		return nil
	}
	if d := entryFieldData(win); d != nil {
		return d.Text[:entryFieldTextBlockUnits:entryFieldTextBlockUnits]
	}
	return nil
}

func EntryFieldValue(win *Window) string {
	return alloc.GoString16S(EntryFieldTextBuffer(win))
}

func SetEntryFieldValue(win *Window, text string) {
	entryFieldSetText(entryFieldData(win), text)
}

// ReplaceEntryFieldText_4887EC handles the native 0x401E buffer replacement.
// GAME.EXE PE32 file offset 0x0887EC.
func ReplaceEntryFieldText_4887EC(win *Window, text *uint16) {
	data := entryFieldData(win)
	if data == nil {
		return
	}
	replaceEntryFieldText(data, alloc.String16UnitsN(text, entryFieldTextBlockUnits-1))
}

// ReplaceEntryFieldTextUTF16 applies the 0x401E replacement to UTF-16 code units.
func ReplaceEntryFieldTextUTF16(win *Window, text []uint16) {
	if win.isNilOrDead() {
		return
	}
	if data := entryFieldData(win); data != nil {
		length := min(alloc.StrLenS(text), entryFieldTextBlockUnits-1)
		replaceEntryFieldText(data, text[:length])
	}
}

func replaceEntryFieldText(data *EntryFieldData, units []uint16) {
	committed := data.Text[:entryFieldTextBlockUnits]
	count := copy(committed, units)
	clear(committed[count:])
	entryFieldSetLen(data, count)
	entryFieldClearComposition(data)
}

func entryFieldLen(d *EntryFieldData) int {
	if d == nil {
		return 0
	}
	return int(uint16(d.TextLengths))
}

func entryFieldSetLen(d *EntryFieldData, n int) {
	d.TextLengths = d.TextLengths&0xffff0000 | uint32(uint16(n))
}

func entryFieldClearComposition(d *EntryFieldData) {
	d.Text[entryFieldTextBlockUnits] = 0
	d.TextLengths &= 0xffff
}

func entryFieldTypedLimit(d *EntryFieldData) int {
	return max(0, min(int(int16(d.TextCapacity))-1, entryFieldTextBlockUnits-1))
}

func entryFieldSetText(d *EntryFieldData, text string) {
	if d == nil {
		return
	}
	clear(d.Text[:])
	units := utf16.Encode([]rune(text))
	n := min(alloc.StrLenS(units), entryFieldTypedLimit(d))
	copy(d.Text[:n], units[:n])
	d.TextLengths = uint32(n)
}

func entryFieldAppend(d *EntryFieldData, ch uint16, unicodeInput bool) {
	if d.DigitsOnly != 0 || d.AlphanumericOnly != 0 {
		// GAME.EXE uses the C locale classification table for values below
		// 256 and platform Unicode classification for wider code units.
		digit := ch >= '0' && ch <= '9'
		letter := (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
		if unicodeInput || ch > 0xff {
			digit = unicode.IsDigit(rune(ch))
			letter = unicode.IsLetter(rune(ch))
		}
		if !digit && (d.DigitsOnly != 0 || !letter) {
			return
		}
	}
	n := entryFieldLen(d)
	if n >= entryFieldTypedLimit(d) {
		return
	}
	d.Text[n] = ch
	n++
	d.Text[n] = 0
	entryFieldSetLen(d, n)
}

// EntryFieldOnChar accepts SDL/IME text input for the currently focused edit
// control without relying on the original 32-bit global Window pointer.
// GAME.EXE PE32 file offset 0x088BD0.
func EntryFieldOnChar(win *Window, ch uint16) bool {
	d := entryFieldData(win)
	if d == nil || !win.DrawData().Style.IsEntryField() {
		return false
	}
	d.CharacterInputPending = 1
	switch ch {
	case '\n', '\r':
		d.CharacterInputPending = 0
	case 7, '\b', '\t', 11, 12:
	default:
		entryFieldAppend(d, ch, true)
		// SDL sends the committed text after the platform clears its preedit.
		entryFieldClearComposition(d)
	}
	return true
}

func entryFieldNotify(win *Window, code int, eventDataWord, eventValueWord uintptr) {
	if parent := win.DrawData().Window; parent != nil {
		parent.DispatchWindowMessage(AsWindowEvent(code, eventDataWord, eventValueWord))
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
		focused := ev.Focused()
		win.DrawData().SetStateFlags(0x6, focused)
		if !focused && d != nil {
			entryFieldClearComposition(d)
		}
		if win.GUI().inp != nil {
			win.GUI().inp.SetTextInput(focused)
		}
		return notifyControlFocus(win, ev)
	}
	if d == nil {
		return RawEventResp(0)
	}
	textWord, _ := ev.EventArgsC()
	switch ev.EventCode() {
	case EventEntryGetData:
		return windowPointerResp{address: win.WidgetData}
	case EventEntrySetText:
		ReplaceEntryFieldText_4887EC(win, (*uint16)(windowEventArg1Pointer(ev, textWord)))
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
			win.DrawData().SetStateFlags(0x2, true)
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
				win.DrawData().SetStateFlags(0x2, true)
				entryFieldNotify(win, EventControlMouseEnter, uintptr(unsafe.Pointer(win)), 0)
				win.Focus()
			}
			return RawEventResp(1)
		case EventMouseLeave:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				win.DrawData().SetStateFlags(0x2, false)
				entryFieldNotify(win, EventControlMouseLeave, uintptr(unsafe.Pointer(win)), 0)
			}
			return RawEventResp(1)
		}
	case WindowKeyPress:
		switch ev.Key {
		case keybind.KeyEsc, keybind.KeyCaps,
			keybind.KeyF1, keybind.KeyF2, keybind.KeyF3, keybind.KeyF4, keybind.KeyF5, keybind.KeyF6,
			keybind.KeyF7, keybind.KeyF8, keybind.KeyF9, keybind.KeyF10, keybind.KeyF11, keybind.KeyF12,
			keybind.KeyHome, keybind.KeyPgUp, keybind.KeyEnd, keybind.KeyPgDn:
			return RawEventResp(0)
		}
		if !ev.Pressed {
			return RawEventResp(1)
		}
		inp := win.GUI().inp
		switch ev.Key {
		case keybind.KeyEnter, keybind.KeyKpEnter:
			// GAME.EXE 00487DC5 commits only the original press word.
			if ev.pressWord() != KeyPressWord || inp != nil && inp.GetTextEditBuf() != "" {
				return RawEventResp(1)
			}
			// SDL sends committed text separately and never sends WM_CHAR's
			// CR for Return. Complete that character latch before notifying
			// the owner, while a composing IME retains its confirming Return.
			EntryFieldOnChar(win, '\r')
			entryFieldNotify(win, EventEntryCommit, uintptr(unsafe.Pointer(win)), 0)
			return RawEventResp(1)
		case keybind.KeyBackspace, keybind.KeyDel:
			if d.TextLengths>>16 != 0 || (inp != nil && inp.GetTextEditBuf() != "") {
				return RawEventResp(1)
			}
			if n := entryFieldLen(d); n > 0 {
				d.Text[n-1] = 0
				entryFieldSetLen(d, n-1)
			}
			return RawEventResp(1)
		case keybind.KeyTab, keybind.KeyLeft, keybind.KeyRight, keybind.KeyUp, keybind.KeyDown:
			return RawEventResp(1)
		}
		if inp == nil {
			return RawEventResp(1)
		}
		ch := inp.KeyToWChar(ev.Key)
		if ch == 0 {
			return RawEventResp(1)
		}
		// Korean and Chinese fields receive committed characters through
		// EntryFieldOnChar. SDL also sends the underlying key event, so that
		// event must not append a second character or leak an IME scan code.
		if lang := inp.Language(); lang == 6 || lang == 8 {
			return RawEventResp(1)
		}
		entryFieldAppend(d, ch, inp.AltAccentActive())
		return RawEventResp(1)
	}
	return RawEventResp(0)
}

// EntryFieldDraw renders the edit field and its caret from their native buffers.
// GAME.EXE PE32 file offsets 0x088160 and 0x088870.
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
	d.CharacterInputPending = 0
	pos, sz := win.GlobalPos(), win.Size()
	flags := win.GetFlags()
	if flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	defer r.SetTextSmooting(false)
	font := draw.Font()
	fh := r.FontHeight(font)
	x, y, width := pos.X, pos.Y+sz.Y/2-fh/2, sz.X
	renderData := r.Data()
	imageBacked := flags.Has(StatusImage)
	if imageBacked {
		img := draw.BackgroundImage()
		if !flags.IsEnabled() {
			img = draw.DisabledImage()
		}
		if img != nil {
			// GAME.EXE 00488923 passes the window origin to the sprite renderer.
			g.drawSpriteAt(img, pos)
		}
		renderData.SetTextColorPacked(draw.TextColorVal)
	}

	if caption := draw.text[:alloc.StrLenS(draw.text[:])]; len(caption) != 0 {
		if !imageBacked {
			renderData.SetTextColorPacked(draw.TextColorVal)
		}
		labelPos := image.Pt(pos.X+2, y)
		bounds := image.Rectangle{Min: labelPos, Max: labelPos.Add(image.Pt(sz.X, 0))}
		r.DrawStringWrappedUTF16(font, caption, bounds, noxrender.TextPlain)
		labelSpace := r.GetStringSizeWrappedUTF16(font, caption, 0, noxrender.TextPlain).X + 6
		x += labelSpace
		width -= labelSpace
	}

	if !imageBacked {
		// GAME.EXE (0x488160) gives the caption its own space and aligns a
		// width-limited edit box to the right edge of the control.
		if maxWidth := int(d.MaxWidth); maxWidth > 0 && width > maxWidth {
			x = pos.X + sz.X - maxWidth
			width = maxWidth
		}
		if width <= 0 || sz.Y <= 0 {
			return 1
		}
		bg, border := draw.BgColorVal, draw.EnColorVal
		if !flags.IsEnabled() {
			bg = draw.DisColorVal
		} else if draw.StateFlags&0x2 != 0 {
			border = draw.HlColorVal
		}
		if setControlPrimitiveColor(r, bg) {
			if width > 2 && sz.Y > 2 {
				r.DrawRectFilledOpaquePacked(x+1, pos.Y+1, width-2, sz.Y-2, bg)
			}
		}
		if setControlPrimitiveColor(r, border) {
			r.DrawBorderPacked(x, pos.Y, width, sz.Y, border)
		}
	}

	if draw.TextColorVal == noxcolor.Transparent32RGBA5551 {
		return 1
	}
	x += 5
	block := d.Text[:entryFieldTextBlockUnits]
	text := block[:alloc.StrLenS(block)]
	block = d.Text[entryFieldTextBlockUnits:]
	composition := block[:alloc.StrLenS(block)]
	if d.MaskText != 0 {
		var mask [2 * entryFieldTextBlockUnits]uint16
		for i := range len(text) + len(composition) {
			mask[i] = '*'
		}
		text, composition = mask[:len(text)], mask[len(text):len(text)+len(composition)]
	}
	focused := g.Focused() == win
	livePreview := false
	if value, usesPreview := EntryFieldIMEPreview(win); usesPreview {
		preview := []rune(value)
		livePreview = len(preview) != 0
		if d.MaskText != 0 {
			for i := range preview {
				preview[i] = '*'
			}
		}
		composition = utf16.Encode(preview)
	}
	textWidth := r.GetStringSizeWrappedUTF16(font, text, 0, noxrender.TextPlain).X
	compositionWidth := r.GetStringSizeWrappedUTF16(font, composition, 0, noxrender.TextPlain).X
	oneLine := flags.Has(StatusOneLine) && (imageBacked || width >= 10)
	trimWidth := width
	if livePreview && (imageBacked || !oneLine) {
		trimWidth -= 5
	}
	if (oneLine || livePreview) && textWidth+compositionWidth+10 > trimWidth {
		text, textWidth = r.TrimLeadingUTF16(font, text, trimWidth-compositionWidth-10)
	}
	if livePreview && compositionWidth+10 > trimWidth {
		composition, compositionWidth = r.TrimLeadingUTF16(font, composition, trimWidth-10)
	}
	textLimit := 0
	if imageBacked {
		textLimit = width
	}
	textPos := image.Pt(x, y)
	textBounds := image.Rectangle{Min: textPos, Max: textPos.Add(image.Pt(textLimit, 0))}
	renderData.SetTextColorPacked(draw.TextColorVal)
	r.DrawStringWrappedUTF16(font, text, textBounds, noxrender.TextPlain)
	renderData.SetTextColor(noxcolor.RGB5551Color(192, 0, 192))
	r.DrawStringWrappedUTF16(font, composition, textBounds.Add(image.Pt(textWidth, 0)), noxrender.TextPlain)
	if focused {
		showCaret := g.entryCaretDrawCount_6F7B14&8 != 0
		g.entryCaretDrawCount_6F7B14++
		if showCaret {
			caretColor := draw.TextColorVal
			renderData.SetColor2Packed(caretColor)
			r.DrawRectFilledOpaquePacked(x+textWidth+compositionWidth, y, 2, fh, caretColor)
		}
	}
	return 1
}
