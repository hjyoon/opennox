package opennox

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"log/slog"
	"strings"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/version"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	guiCon = &guiConsole{c: noxConsole, translucent: true}
)

func init() {
	consoleMux.Add(guiCon)
	log.AddHandler(guiCon)
	guiCon.c.Register(&console.Command{
		Token: "clear", HelpID: "clearhelp",
		Flags: console.ClientServer,
		Func:  guiCon.consoleClearScrollback_4435C0,
	})
	guiCon.c.Register(&console.Command{
		Token: "lock", HelpID: "lockhelp",
		Flags: console.ClientServer,
		Func:  guiCon.cmdLock,
	})
	guiCon.c.Register(&console.Command{
		Token: "unlock", HelpID: "unlockhelp",
		Flags: console.ClientServer,
		Func:  guiCon.cmdUnlock,
	})
	legacy.GetConsole = func() *console.Console {
		return noxConsole
	}
}

func guiConsoleVisible_451410() int {
	return bool2int(!guiCon.root.GetFlags().Has(gui.StatusHidden))
}

func hideGUIConsole_4512B0() int {
	return bool2int(guiCon.Hide())
}

var _ log.Handler = (*guiConsole)(nil)

type guiConsole struct {
	c           *console.Console
	password    string
	root        *gui.Window
	scrollbox   *gui.Window
	input       *gui.Window
	translucent bool
	wantsPass   bool
	enabled     bool
}

func (c *guiConsole) Enable(v bool) {
	c.enabled = v
}

func (c *guiConsole) Enabled(ctx context.Context, level slog.Level) bool {
	cur := slog.LevelWarn
	if noxflags.HasEngine(noxflags.EngineLogToConsole) {
		cur = slog.LevelDebug
	}
	return c.enabled && level >= cur
}

func (c *guiConsole) Handle(ctx context.Context, r slog.Record) error {
	if !c.Enabled(ctx, r.Level) {
		return nil
	}
	const logFlags = log.PrintSys
	var buf strings.Builder
	if err := log.PrintRecord(&buf, logFlags, r); err != nil {
		return err
	}
	cl := console.ColorLightYellow
	switch r.Level {
	case slog.LevelDebug:
		cl = console.ColorDarkGrey
	case slog.LevelInfo:
		cl = console.ColorLightGrey
	case slog.LevelWarn:
		cl = console.ColorYellow
	case slog.LevelError:
		cl = console.ColorRed
	}
	c.Print(cl, buf.String())
	return nil
}

func (c *guiConsole) Print(cl console.Color, str string) {
	if c.enabled && c.scrollbox != nil {
		c.scrollbox.DispatchWindowMessage(&WindowListAddText{Text: str, ColorIndex: int(cl)})
	}
}

func (c *guiConsole) Printf(cl console.Color, format string, args ...interface{}) {
	str := fmt.Sprintf(format, args...)
	c.Print(cl, str)
}

func (c *guiConsole) PrintOrError(cl console.Color, str string) {
	if str != "" {
		c.Print(cl, str)
		return
	}
	str = c.c.Strings().GetStringInFile("InternalError", "guicon.c")
	if str != "" {
		c.Print(cl, str)
	}
}

func (c *guiConsole) Clear() {
	c.scrollbox.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
}

const (
	consoleInputHeight                    = 20
	consolePasswordResetTextOffset_69FE64 = 0x69FE64 - 0x5D4594
	consoleCommandResetTextOffset_69FE68  = 0x69FE68 - 0x5D4594
	consoleWindowStringSource             = `C:\NoxPost\src\Client\Gui\guicon.c`
)

type consoleWindowDimensions struct {
	width  int32 // PE32 +0x00, set at 00450C9B.
	height int32 // PE32 +0x04, set at 00450CA1.
}

func consoleWindowDimensions_69FE3C() *consoleWindowDimensions {
	return memmap.PtrT[consoleWindowDimensions](0x5D4594, 0x69FE3C-0x5D4594)
}

// drawConsoleWindowBackground_450E90 is the original console root draw callback.
// GAME.EXE PE32 file offset 0x050E90.
func drawConsoleWindowBackground_450E90(r *NoxRender, win *gui.Window, draw *gui.WindowData, translucent bool) int {
	pos := win.GlobalPos()
	if win.GetFlags().Has(gui.StatusImage) {
		r.DrawImageAt(draw.BackgroundImage(), pos)
		return 1
	}
	background := draw.BgColorVal
	if background == noxcolor.Transparent32RGBA5551 {
		return 1
	}
	size := win.Size()
	if translucent {
		r.DrawRectFilledAlpha(pos.X, pos.Y, size.X, size.Y)
		return 1
	}
	r.Data().SetColor2Packed(background)
	r.DrawRectFilledOpaquePacked(pos.X, pos.Y, size.X, size.Y, background)
	return 1
}

func (c *guiConsole) Init(canvas image.Point) *gui.Window {
	const rootFlags = gui.StatusEnabled | gui.StatusHidden | gui.StatusAbove
	const listFlags = gui.StatusImage | gui.StatusNoFocus
	const entryFlags = gui.StatusActive | gui.StatusEnabled | gui.StatusOneLine
	dimensions := consoleWindowDimensions_69FE3C()
	dimensions.width, dimensions.height = int32(canvas.X)-1, int32(canvas.Y)/2
	c.root = noxClient.GUI.NewWindowRaw(nil, rootFlags, 0, 0, int(dimensions.width), int(dimensions.height), nil)
	c.root.SetAllFuncs(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return nil
	}, func(win *gui.Window, draw *gui.WindowData) int {
		return drawConsoleWindowBackground_450E90(noxClient.r, win, draw, c.translucent)
	}, nil)
	c.root.DrawData().SetBackgroundColor(color.Black)

	drawData, freeDraw := alloc.New(gui.WindowData{})
	defer freeDraw()

	drawData.SetHighlightColor(color.Transparent)
	drawData.SetSelectedColor(color.Transparent)
	drawData.SetBackgroundImage(nil)
	drawData.SetDisabledImage(nil)
	drawData.SetEnabledColor(nox_color_gray2)
	drawData.SetTextColor(nox_color_gray2)
	drawData.SetText(version.ClientVersion())

	drawData.Style = gui.StyleScrollListBox

	scrollData, freeScr := alloc.New(gui.ScrollListBoxData{})
	defer freeScr()
	scrollData.Capacity = 128
	scrollData.LineHeight = 10
	scrollData.KeepInsertedLineVisible = 1
	scrollData.OverwriteWhenFull = 1
	scrollData.OwnsScrollbar = 1
	scrollData.MultiSelect = 0
	c.scrollbox = legacy.Nox_gui_newScrollListBox_4A4310(c.root, listFlags, 0, 0, int(dimensions.width), int(dimensions.height)-consoleInputHeight, drawData, scrollData)
	gui.SetScrollListBoxTextMode(c.scrollbox)
	drawData.SetDisabledColor(nox_color_gray2)
	drawData.SetEnabledColor(nox_color_gray2)
	drawData.SetHighlightColor(nox_color_gray2)
	drawData.SetSelectedColor(nox_color_gray2)
	drawData.SetTextColor(nox_color_gray2)

	inpData, freeInp := alloc.New(gui.EntryFieldData{})
	defer freeInp()
	inpData.Text[0] = 0
	inpData.MaskText = 0
	inpData.DigitsOnly = 0
	inpData.AlphanumericOnly = 0
	inpData.DirectKeyInput = 0
	inpData.TextCapacity = 128
	inpData.MaxWidth = int16(dimensions.width) // GAME.EXE 00450DA5 reads the low WORD.

	drawData.SetText("")
	drawData.Style = gui.StyleEntryField
	c.input = legacy.Nox_gui_newEntryField_488500(c.root, entryFlags, 0, int(dimensions.height)-consoleInputHeight, int(dimensions.width), consoleInputHeight, drawData, inpData)
	c.input.SetInputProc(c.handleConsoleEntry_450F40)
	root, list, entry := c.root, c.scrollbox, c.input
	root.OnCanvasResize(func(_, canvas image.Point) {
		size := image.Pt(canvas.X-1, canvas.Y/2)
		dimensions.width, dimensions.height = int32(size.X), int32(size.Y)
		root.SetSize(size)
		list.SetSize(image.Pt(size.X, size.Y-consoleInputHeight))
		entry.SetPos(image.Pt(0, size.Y-consoleInputHeight))
		entry.SetSize(image.Pt(size.X, consoleInputHeight))
		(*gui.EntryFieldData)(entry.WidgetData).MaxWidth = int16(size.X)
	})
	c.wantsPass = false
	c.password = ""
	return c.root
}

func (c *guiConsole) Hide() bool {
	if c.root.GetFlags().IsHidden() {
		return false
	}
	if noxClient.GUI.Focused() == c.input {
		noxClient.GUI.Focus(nil)
	}
	c.root.Hide()
	c.root.Flags &= 0xFFFFFFF7
	c.input.Flags &= 0xFFFFFFF7
	c.scrollbox.Flags &= 0xFFFFFFF7
	c.input.DrawData().StateFlags &= 0xFFFFFFFB
	c.input.DrawData().StateFlags &= 0xFFFFFFFD
	noxClient.GUI.ViewportMarginsDirty_973F78 = 1
	return true
}

func (c *guiConsole) ReloadColors() { // GAME.EXE 00451100.
	gray := nox_color_gray2
	black := nox_color_black_2650656
	white := nox_color_white_2523948
	if c.root != nil {
		c.root.DrawData().SetBackgroundColor(black)
	}
	if c.scrollbox != nil {
		dd := c.scrollbox.DrawData()
		dd.SetBackgroundColor(color.Transparent)
		dd.SetDisabledColor(color.Transparent)
		dd.SetEnabledColor(gray)
		dd.SetHighlightColor(gray)
		dd.SetSelectedColor(color.Transparent)
		dd.SetTextColor(gray)

		list := (*gui.ScrollListBoxData)(c.scrollbox.WidgetData)
		if slider := legacy.AsWindowP(list.ScrollSlider); slider != nil {
			sliderDraw := slider.DrawData()
			sliderDraw.SetBackgroundColor(black)
			sliderDraw.SetDisabledColor(black)
			sliderDraw.SetEnabledColor(gray)
			sliderDraw.SetHighlightColor(black)
			sliderDraw.SetSelectedColor(gray)
			if thumb := slider.LastChild(); thumb != nil {
				thumbDraw := thumb.DrawData()
				thumbDraw.SetBackgroundColor(black)
				thumbDraw.SetDisabledColor(black)
				thumbDraw.SetEnabledColor(gray)
				thumbDraw.SetHighlightColor(black)
				thumbDraw.SetSelectedColor(black)
			}
		}
		if upButton := legacy.AsWindowP(list.ScrollUpButton); upButton != nil {
			buttonDraw := upButton.DrawData()
			buttonDraw.SetBackgroundColor(black)
			buttonDraw.SetDisabledColor(black)
			buttonDraw.SetEnabledColor(gray)
			buttonDraw.SetHighlightColor(white)
			buttonDraw.SetSelectedColor(gray)
			buttonDraw.SetTextColor(gray)
		}
		if downButton := legacy.AsWindowP(list.ScrollDownButton); downButton != nil {
			buttonDraw := downButton.DrawData()
			buttonDraw.SetBackgroundColor(black)
			buttonDraw.SetDisabledColor(black)
			buttonDraw.SetEnabledColor(gray)
			buttonDraw.SetHighlightColor(white)
			buttonDraw.SetSelectedColor(gray)
			buttonDraw.SetTextColor(gray)
		}
	}
	if c.input != nil {
		dd := c.input.DrawData()
		dd.SetBackgroundColor(black)
		dd.SetDisabledColor(gray)
		dd.SetEnabledColor(gray)
		dd.SetHighlightColor(gray)
		dd.SetSelectedColor(gray)
		dd.SetTextColor(gray)
	}
}

func (c *guiConsole) setConsoleLockPassword_450B20(password string) {
	if password != "" {
		c.password = password
	}
}

func (c *guiConsole) clearConsoleLockPassword_450B50() {
	c.password = ""
	c.wantsPass = false
}

func (c *guiConsole) Toggle() {
	if !c.root.GetFlags().Has(gui.StatusHidden) {
		c.Hide()
		return
	}
	if legacy.EscapeMenuVisible_446360() == 0 {
		c.root.ShowModal()
		c.root.Flags |= 8
		c.scrollbox.Flags |= 8
		c.input.Flags |= 8
		c.input.Flags |= 1
		noxClient.GUI.Focus(c.input)
		if c.password != "" {
			c.Clear()
			s := c.c.Strings().GetStringInFile("ENTERPASSWORD", consoleWindowStringSource)
			c.c.Print(console.ColorWhite, s)
			c.wantsPass = true
		}
	}
}

func (c *guiConsole) handleConsoleEntry_450F40(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	cl := noxClient
	switch ev := ev.(type) {
	case gui.WindowKeyPress:
		if cl.ctrl.hasDefBinding(keybind.EventToggleConsole, ev.Key) {
			if ev.Pressed {
				c.Toggle()
			}
			return gui.RawEventResp(1)
		}
		switch ev.Key {
		case keybind.KeyEsc:
			if ev.Pressed {
				legacy.Nox_xxx_consoleEsc_49B7A0()
			}
			return gui.RawEventResp(1)
		case keybind.KeyEnter, keybind.KeyKpEnter:
			if ev.Pressed {
				// SDL emits committed text separately from key events, and
				// unlike Windows WM_CHAR it does not emit CR for Return.
				// Keep a composing IME's first Return out of command dispatch;
				// otherwise complete the stock on-char latch before Enter.
				if cl.Inp != nil && cl.Inp.GetTextEditBuf() != "" {
					return gui.RawEventResp(1)
				}
				gui.EntryFieldOnChar(win, '\r')
				c.submitConsoleEntry_450FD0()
			}
			return gui.RawEventResp(1)
		}
	}
	return legacy.Nox_xxx_wndEditProc_487D70(win, ev)
}

// GAME.EXE 005684F0 folds ASCII letters when comparing strings in the C locale.
func consoleUnlockMatches_5684F0(entered, password string) bool {
	if len(entered) != len(password) {
		return false
	}
	for index := range len(entered) {
		inputByte, passwordByte := entered[index], password[index]
		if 'A' <= inputByte && inputByte <= 'Z' {
			inputByte += 'a' - 'A'
		}
		if 'A' <= passwordByte && passwordByte <= 'Z' {
			passwordByte += 'a' - 'A'
		}
		if inputByte != passwordByte {
			return false
		}
	}
	return true
}

func (c *guiConsole) submitConsoleEntry_450FD0() {
	entryState := (*gui.EntryFieldData)(c.input.WidgetData)
	if entryState.CharacterInputPending != 0 {
		return
	}
	entry := c.input.DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryGetData, 0, 0))
	text := eventRespStr(entry)
	resetTextOffset := uintptr(consoleCommandResetTextOffset_69FE68)
	if c.wantsPass && c.password != "" {
		resetTextOffset = consolePasswordResetTextOffset_69FE64
		if consoleUnlockMatches_5684F0(text, c.password) {
			c.wantsPass = false
			c.PrintOrError(console.ColorRed, strMan.GetStringInFile("ConsoleUnlocked", consoleWindowStringSource))
		} else {
			c.PrintOrError(console.ColorWhite, strMan.GetStringInFile("INVALIDPASSWORD", consoleWindowStringSource))
		}
	} else {
		c.Print(console.ColorWhite, "> "+text)
		if gui.EventRespPtr(entry) != nil {
			if noxflags.HasEngine(noxflags.EngineReplayWrite) {
				recordReplayConsoleCommand_4D33E0(text)
			}
			execConsoleCmd(context.Background(), text)
		}
	}
	resetText := memmap.PtrOff(0x5D4594, resetTextOffset)
	c.input.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventEntrySetText, resetText, 0))
}

func (c *guiConsole) consoleClearScrollback_4435C0(ctx context.Context, _ *console.Console, tokens []string) bool {
	if len(tokens) != 0 {
		return false
	}
	c.Clear()
	return true
}

func (c *guiConsole) cmdLock(ctx context.Context, _ *console.Console, tokens []string) bool {
	if len(tokens) != 1 {
		return false
	}
	c.setConsoleLockPassword_450B20(tokens[0])
	c.Clear()
	s := c.c.Strings().GetStringInFile("consolelocked", "C:\\NoxPost\\src\\Client\\System\\parsecmd.c")
	c.Print(console.ColorWhite, s)
	return true
}

func (c *guiConsole) cmdUnlock(ctx context.Context, _ *console.Console, tokens []string) bool {
	if len(tokens) != 0 {
		return false
	}
	c.clearConsoleLockPassword_450B50()
	s := c.c.Strings().GetStringInFile("consoleunlocked", "C:\\NoxPost\\src\\Client\\System\\parsecmd.c")
	c.Print(console.ColorWhite, s)
	return true
}
