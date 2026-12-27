package opennox

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func nox_new_window_from_file(name string, fnc gui.WindowFunc) *gui.Window {
	if isDedicatedServer {
		panic("server should not load GUI")
	}
	win := newWindowFromFile(noxClient.GUI, name, fnc)
	if win != nil {
		guiParseHook(name, win)
	}
	return win
}

func newWindowFromFile(g *gui.GUI, name string, fnc gui.WindowFunc) *gui.Window {
	guiLog.Debug("load", "name", name)
	path := filepath.Join("window", name)

	f, err := ifs.Open(path)
	if err != nil {
		guiLog.Error("cannot load file", "path", path, "err", err)
		return nil
	}
	defer f.Close()

	return newWindowFromReader(g, f, fnc)
}

func newWindowFromString(g *gui.GUI, src string, fnc gui.WindowFunc) *gui.Window {
	return newWindowFromReader(g, strings.NewReader(src), fnc)
}

func newWindowFromReader(g *gui.GUI, r io.Reader, fnc gui.WindowFunc) *gui.Window {
	return newGUIParser(g, strMan, r).ParseRoot(fnc)
}

func newGUIParser(g *gui.GUI, sm *strman.StringManager, r io.Reader) *guiParser {
	br := bufio.NewReader(r)
	p := &guiParser{
		g:  g,
		sm: sm,
		br: br,
	}
	p.resetDefaults()
	return p
}

type guiParser struct {
	g        *gui.GUI
	sm       *strman.StringManager
	br       *bufio.Reader
	parents  []*gui.Window
	defaults struct {
		font unsafe.Pointer
		gui.StyleDefaults
	}
	// GAME.EXE 004A10A0 (PE32 0x0A10A0) reuses one DATA record per
	// widget type. Constructors copy the options into their own storage.
	widgetOptions struct {
		radioButton gui.RadioButtonData   // Original address 00713268.
		slider      gui.SliderData        // Original address 00713270.
		scrollBox   gui.ScrollListBoxData // Original address 007136A0.
		entryField  gui.EntryFieldData    // Original address 00713280.
		staticText  gui.StaticTextData    // Original address 00713808.
	}
}

func (p *guiParser) peekParentWindow_4A14F0() *gui.Window {
	n := len(p.parents)
	if n == 0 {
		return nil
	}
	return p.parents[n-1]
}

func (p *guiParser) popParentWindow_4A18A0() *gui.Window {
	n := len(p.parents)
	if n == 0 {
		return nil
	}
	cur := p.parents[n-1]
	p.parents = p.parents[:n-1]
	return cur
}

func (p *guiParser) pushParentWindow_4A18C0(win *gui.Window) {
	p.parents = append(p.parents, win)
}

func (p *guiParser) resetDefaults() {
	p.defaults.font = nil
	p.defaults.SetColors(color.Black)
}

func (p *guiParser) ParseRoot(fnc gui.WindowFunc) *gui.Window {
	for {
		tok := p.nextWord()
		if tok == "" {
			break
		}
		ok := true
		switch tok {
		case "ENABLEDCOLOR":
			p.defaults.EnabledColor, ok = p.parseColorField()
		case "DISABLEDCOLOR":
			p.defaults.DisabledColor, ok = p.parseColorField()
		case "BACKGROUNDCOLOR":
			p.defaults.BackgroundColor, ok = p.parseColorField()
		case "HILITECOLOR":
			p.defaults.HighlightColor, ok = p.parseColorField()
		case "SELECTEDCOLOR":
			p.defaults.SelectedColor, ok = p.parseColorField()
		case "TEXTCOLOR":
			p.defaults.TextColor, ok = p.parseColorField()
		case "FONT":
			p.defaults.font, ok = p.parseFontField()
		case "WINDOW":
			return p.parseWindowRoot(fnc)
		}
		if !ok {
			break
		}
	}
	return nil
}

func (p *guiParser) parseFontField() (unsafe.Pointer, bool) {
	p.skipToken() // skip '='
	tok, _ := p.nextToken()
	fnt := noxClient.r.Fonts.FontPtrByName(tok)
	return fnt, fnt != nil
}

func (p *guiParser) skipToken() {
	var s string
	fmt.Fscan(p.br, &s)
}

func (p *guiParser) nextWord() string {
	var v string
	fmt.Fscan(p.br, &v)
	return v
}

func (p *guiParser) nextToken() (string, error) {
	return gui.ReadNextToken(p.br)
}

func (p *guiParser) parseColorField() (color.Color, bool) {
	p.skipToken() // skip '='
	tok, err := p.nextToken()
	if err != nil {
		return color.Black, false
	}
	return gui.ParseColorTransp(tok)
}

func (p *guiParser) parseWindowRoot(fnc gui.WindowFunc) *gui.Window {
	draw, drawFree := gui.NewWindowData()
	defer drawFree()

	draw.StateFlags = 0
	draw.SetDefaults(p.defaults.StyleDefaults)
	font := p.defaults.font
	if font == nil {
		if menuShellActive_69B5B0 != 0 {
			font = noxClient.r.Fonts.FontPtrByName(noxfont.LargeName)
		} else {
			font = noxClient.r.Fonts.FontPtrByName(noxfont.DefaultName)
		}
	}
	draw.SetFont(font)

	tok, _ := p.nextToken()

	var id uint
	id, tok = gui.ParseNextUintField(tok)

	var px, py int
	px, tok = gui.ParseNextIntField(tok)
	py, tok = gui.ParseNextIntField(tok)

	var w, h int
	w, tok = gui.ParseNextIntField(tok)
	h, tok = gui.ParseNextIntField(tok)

	var typ string
	typ, tok = gui.ParseNextField(tok)

	var win *gui.Window
	var data gui.WidgetData
	var text gui.TextSources
	for {
		field := p.nextWord()
		// hooks for different custom fields
		found := false
		for _, pfnc := range parseWindowFuncs {
			if field == pfnc.name {
				p.skipToken() // skip '='
				sdata, _ := p.nextToken()
				if !pfnc.fnc(p, draw, sdata) {
					return nil
				}
				found = true
				break
			}
		}
		if found {
			continue
		}
		// check the builtin fields
		switch field {
		case "TEXT":
			p.skipToken() // skip '='
			key, _ := p.nextToken()
			text.Caption = p.textSource(key)
			draw.SetText(text.Caption())
		case "TOOLTIP":
			p.skipToken() // skip '='
			key, _ := p.nextToken()
			text.Tooltip = p.textSource(key)
			draw.SetTooltip(p.sm, text.Tooltip())
		case "DATA":
			p.skipToken() // skip '='
			sdata, _ := p.nextToken()
			d, ok := p.parseWidgetDataField_4A10A0(typ, sdata, &text)
			if !ok {
				return nil
			}
			data = d
		case "END", "":
			if win != nil {
				return win
			}
			return p.createWindowFromParsedDefinition_4A1440(typ, id, draw.Status, px, py, w, h, draw, data, text, fnc)
		case "CHILD":
			win = p.createWindowFromParsedDefinition_4A1440(typ, id, draw.Status, px, py, w, h, draw, data, text, fnc)
			if win == nil {
				return nil
			}
			if !p.parseNestedWindowDefinitions_4A1780(win) {
				return nil
			}
		default:
			// skip?
			if _, err := p.nextToken(); err != nil {
				return nil
			}
		}
	}
}

func (p *guiParser) parseNestedWindowDefinitions_4A1780(win *gui.Window) bool {
	p.pushParentWindow_4A18C0(win)
	for {
		tok := p.nextWord()
		if tok == "" || tok == "END" {
			break
		}
		ok := true
		switch tok {
		case "ENABLEDCOLOR":
			p.defaults.EnabledColor, ok = p.parseColorField()
		case "DISABLEDCOLOR":
			p.defaults.DisabledColor, ok = p.parseColorField()
		case "BACKGROUNDCOLOR":
			p.defaults.BackgroundColor, ok = p.parseColorField()
		case "HILITECOLOR":
			p.defaults.HighlightColor, ok = p.parseColorField()
		case "SELECTEDCOLOR":
			p.defaults.SelectedColor, ok = p.parseColorField()
		case "TEXTCOLOR":
			p.defaults.TextColor, ok = p.parseColorField()
		case "WINDOW":
			if p.parseWindowRoot(nil) == nil {
				return false
			}
		}
		if !ok {
			return false
		}
	}
	return p.popParentWindow_4A18A0() == win
}

func (p *guiParser) textSource(key string) func() string {
	sm := p.sm
	return func() string { return sm.GetStringInFile(strman.ID(key), "psscript.c") }
}

func (p *guiParser) parseWidgetDataField_4A10A0(typ string, buf string, text *gui.TextSources) (gui.WidgetData, bool) {
	var (
		s string
		v uint
	)
	switch typ {
	case "VERTSLIDER", "HORZSLIDER":
		d := &p.widgetOptions.slider
		*d = gui.SliderData{}
		v, buf = gui.ParseNextUintField(buf)
		d.Min = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.Max = uint32(v)
		d.PixelsPerValueBits = 0
		d.Value = 0
		return d, true
	case "SCROLLLISTBOX":
		d := &p.widgetOptions.scrollBox
		*d = gui.ScrollListBoxData{}
		v, buf = gui.ParseNextUintField(buf)
		d.Capacity = uint16(v)
		v, buf = gui.ParseNextUintField(buf)
		d.LineHeight = uint16(v)
		v, buf = gui.ParseNextUintField(buf)
		d.KeepInsertedLineVisible = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.OverwriteWhenFull = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.OwnsScrollbar = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.MultiSelect = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.RequireSelection = uint32(v)
		return d, true
	case "ENTRYFIELD":
		d := &p.widgetOptions.entryField
		*d = gui.EntryFieldData{}
		v, buf = gui.ParseNextUintField(buf)
		d.TextCapacity = uint16(v)
		s, buf = gui.ParseNextField(buf)
		if s != "" {
			v, _ := strconv.Atoi(s)
			d.MaxWidth = int16(v)
		} else {
			d.MaxWidth = -1
		}
		s, buf = gui.ParseNextField(buf)
		if s != "" {
			v, _ := strconv.Atoi(s)
			d.MaskText = uint32(bool2int(v != 0))
		} else {
			d.MaskText = 0
		}
		s, buf = gui.ParseNextField(buf)
		if s != "" {
			v, _ := strconv.Atoi(s)
			d.DigitsOnly = uint32(bool2int(v == 1))
			d.AlphanumericOnly = uint32(bool2int(v == 2))
			d.DirectKeyInput = uint32(bool2int(v == 3))
		} else {
			d.DigitsOnly = 0
			d.AlphanumericOnly = 0
			d.DirectKeyInput = 0
		}
		return d, true
	case "STATICTEXT":
		d := &p.widgetOptions.staticText
		*d = gui.StaticTextData{}
		v, buf = gui.ParseNextUintField(buf)
		d.Center = uint32(bool2int(v != 0))
		v, buf = gui.ParseNextUintField(buf)
		d.Glow = uint32(bool2int(v != 0))
		s, buf = gui.ParseNextField(buf)
		text.StaticText = p.textSource(s)
		d.Text = alloc.InternCString16(text.StaticText())
		return d, true
	case "RADIOBUTTON":
		d := &p.widgetOptions.radioButton
		*d = gui.RadioButtonData{}
		v, _ = gui.ParseNextUintField(buf)
		d.CenterLabel = uint32(v)
		// GAME.EXE 004A13A5 (PE32 0x0A13A5) also normalizes the
		// separate static text record at 0071380C.
		if p.widgetOptions.staticText.Center != 0 {
			p.widgetOptions.staticText.Center = 1
		}
		return d, true
	}
	return nil, true
}

func (p *guiParser) createWindowFromParsedDefinition_4A1440(typ string, id uint, status gui.StatusFlags, px, py, w, h int, drawData *gui.WindowData, data gui.WidgetData, text gui.TextSources, fnc gui.WindowFunc) *gui.Window {
	parent := p.peekParentWindow_4A14F0()
	if typ == "USER" {
		win := p.g.NewUserWindow(parent, id, status, px, py, w, h, drawData, fnc)
		win.TrackTextSources(p.sm, text)
		return win
	}
	win := createWidgetByDefinitionType_4A1510(p.g, typ, parent, status, px, py, w, h, drawData, data)
	win.SetID(id)
	win.TrackTextSources(p.sm, text)
	if parent != nil {
		parent.DispatchWindowMessage(gui.WindowNewChild{ID: id})
	}
	return win
}

var guiWinStatuses = []string{
	"ACTIVE", "TOGGLE", "DRAGABLE", "ENABLED", "HIDDEN", "ABOVE", "BELOW", "IMAGE",
	"TABSTOP", "NOINPUT", "NOFOCUS", "DESTROYED", "BORDER", "SMOOTH_TEXT", "ONE_LINE", "NO_FLUSH",
}

var guiWinStyles = []string{
	"PUSHBUTTON", "RADIOBUTTON", "CHECKBOX", "VERTSLIDER", "HORZSLIDER", "SCROLLLISTBOX", "FADELISTBOX",
	"ENTRYFIELD", "MOUSETRACK", "ANIMATED", "TABSTOP", "STATICTEXT", "PROGRESSBAR",
}

type guiWindowParseFunc func(*guiParser, *gui.WindowData, string) bool

var parseWindowFuncs = []struct {
	name string
	fnc  guiWindowParseFunc
}{
	{"STATUS", func(_ *guiParser, draw *gui.WindowData, buf string) bool {
		draw.Status = gui.StatusFlags(guiFlagsFromNames(buf, guiWinStatuses))
		return true
	}},
	{"STYLE", func(_ *guiParser, draw *gui.WindowData, buf string) bool {
		draw.Style = gui.StyleFlags(guiFlagsFromNames(buf, guiWinStyles))
		return true
	}},
	{"GROUP", func(_ *guiParser, draw *gui.WindowData, buf string) bool {
		v, _ := gui.ParseNextIntField(buf)
		draw.SetGroup(v)
		return true
	}},
	{"BACKGROUNDCOLOR", makeColorParseFunc((*gui.WindowData).SetBackgroundColor)},
	{"BACKGROUNDIMAGE", makeImageParseFunc((*gui.WindowData).SetBackgroundImage)},
	{"ENABLEDCOLOR", makeColorParseFunc((*gui.WindowData).SetEnabledColor)},
	{"ENABLEDIMAGE", makeImageParseFunc((*gui.WindowData).SetEnabledImage)},
	{"DISABLEDCOLOR", makeColorParseFunc((*gui.WindowData).SetDisabledColor)},
	{"DISABLEDIMAGE", makeImageParseFunc((*gui.WindowData).SetDisabledImage)},
	{"HILITECOLOR", makeColorParseFunc((*gui.WindowData).SetHighlightColor)},
	{"HILITEIMAGE", makeImageParseFunc((*gui.WindowData).SetHighlightImage)},
	{"SELECTEDCOLOR", makeColorParseFunc((*gui.WindowData).SetSelectedColor)},
	{"SELECTEDIMAGE", makeImageParseFunc((*gui.WindowData).SetSelectedImage)},
	{"IMAGEOFFSET", func(_ *guiParser, draw *gui.WindowData, buf string) bool {
		var px, py int
		px, buf = gui.ParseNextIntField(buf)
		py, buf = gui.ParseNextIntField(buf)
		draw.SetImagePoint(image.Point{X: px, Y: py})
		return true
	}},
	{"TEXTCOLOR", makeColorParseFunc((*gui.WindowData).SetTextColor)},
	{"FONT", func(_ *guiParser, draw *gui.WindowData, buf string) bool {
		fnt := noxClient.r.Fonts.FontPtrByName(buf)
		if fnt == nil {
			return false
		}
		draw.SetFont(fnt)
		return true
	}},
}

// GAME.EXE 004A0A00 and 004A0A30 call 00423930 with the STATUS and STYLE tables.
func guiFlagsFromNames(input string, flagNames []string) int {
	input = strings.TrimSpace(input)
	if input == "NULL" {
		return 0
	}
	flags := 0
	for _, token := range strings.Split(input, "+") {
		name := strings.TrimSpace(token)
		for index, flagName := range flagNames {
			if name == flagName {
				flags |= 1 << index
				break
			}
		}
	}
	return flags
}

func makeColorParseFunc(field func(*gui.WindowData, color.Color)) guiWindowParseFunc {
	return func(_ *guiParser, draw *gui.WindowData, buf string) bool {
		cl, _ := gui.ParseColorTransp(buf)
		field(draw, cl)
		return true
	}
}

func makeImageParseFunc(field func(*gui.WindowData, *noxrender.Image)) guiWindowParseFunc {
	return func(_ *guiParser, draw *gui.WindowData, buf string) bool {
		s, _ := gui.ParseNextField(buf)
		var val *noxrender.Image
		if s != "NULL" {
			val = loadNamedImage_42F970(s)
		}
		field(draw, val)
		return true
	}
}
