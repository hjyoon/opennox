package opennox

import (
	"image/color"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func createWidgetByDefinitionType_4A1510(g *gui.GUI, typ string, parent *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData, data gui.WidgetData) *gui.Window {
	draw.Window = parent
	switch typ {
	case "PUSHBUTTON":
		draw.Style |= gui.StylePushButton
		return gui.NewButtonRaw(g, parent, status, px, py, w, h, draw)
	case "RADIOBUTTON":
		tdata, _ := data.(*gui.RadioButtonData)
		draw.Style |= gui.StyleRadioButton
		return newRadioButton(g, parent, status, px, py, w, h, draw, tdata)
	case "CHECKBOX":
		draw.Style |= gui.StyleCheckBox
		return gui.NewCheckBoxRaw(g, parent, status, px, py, w, h, draw)
	case "VERTSLIDER":
		tdata, _ := data.(*gui.SliderData)
		draw.Style |= gui.StyleVertSlider
		return gui.NewSliderRaw(g, parent, status, px, py, w, h, draw, tdata)
	case "HORZSLIDER":
		tdata, _ := data.(*gui.SliderData)
		draw.Style |= gui.StyleHorizSlider
		return gui.NewSliderRaw(g, parent, status, px, py, w, h, draw, tdata)
	case "SCROLLLISTBOX":
		tdata, _ := data.(*gui.ScrollListBoxData)
		draw.Style |= gui.StyleScrollListBox
		return gui.NewScrollListBoxRaw(g, parent, status, px, py, w, h, draw, tdata, gui.ScrollListBoxAssets{
			LoadImage: loadNamedImage_42F970,
			UpText:    noxClient.Strings().GetStringInFile("WindowDir:Up", "listbox.c"),
			DownText:  noxClient.Strings().GetStringInFile("WindowDir:Down", "listbox.c"),
		})
	case "ENTRYFIELD":
		tdata, _ := data.(*gui.EntryFieldData)
		draw.Style |= gui.StyleEntryField
		return legacy.Nox_gui_newEntryField_488500(parent, status, px, py, w, h, draw, tdata)
	case "STATICTEXT":
		tdata, _ := data.(*gui.StaticTextData)
		draw.Style |= gui.StyleStaticText
		return g.NewStaticTextRaw(parent, status, px, py, w, h, draw, tdata)
	case "PROGRESSBAR":
		draw.Style |= gui.StyleProgressBar
		return legacy.Nox_gui_newProgressBar_4CAF10(parent, status, px, py, w, h, draw)
	}
	return nil
}

func NewHorizontalSlider(par *gui.Window, id uint, px, py, w, h int, min, max int) *gui.Window {
	draw, dfree := gui.NewWindowData()
	defer dfree()
	*draw = *par.DrawData()

	draw.Window = par
	draw.Style |= gui.StyleHorizSlider
	draw.SetHighlightColor(color.Transparent)
	draw.SetDisabledColor(color.Transparent)
	draw.SetEnabledColor(noxcolor.RGB5551Color(230, 165, 65))
	draw.SetSelectedColor(noxcolor.RGB5551Color(230, 165, 65))
	status := gui.StatusEnabled | gui.StatusNoFocus

	data, dataFree := alloc.New(gui.SliderData{})
	defer dataFree()
	data.Min = uint32(min)
	data.Max = uint32(max)
	data.PixelsPerValueBits = 0
	data.Value = 0
	win := legacy.Nox_gui_newSlider_4B4EE0(par, status, px, py, w, h, draw, data)
	win.SetID(id)
	if par != nil {
		par.DispatchWindowMessage(gui.WindowNewChild{ID: id})
	}
	return win
}

func NewCheckBox(g *gui.GUI, par *gui.Window, id uint, px, py, w, h int, text string) *gui.Window {
	return gui.NewCheckBoxImg(g, par, id, px, py, w, h, text, loadNamedImage_42F970("UICheckBox"), loadNamedImage_42F970("UICheckBoxLit"), loadNamedImage_42F970("UICheckBox"))
}

func NewRadioButton(g *gui.GUI, par *gui.Window, id uint, px, py, w, h int, group int, text string) *gui.Window {
	draw, dfree := gui.NewWindowData()
	defer dfree()

	*draw = *par.DrawData()

	draw.Window = par
	draw.Style = gui.StyleRadioButton | gui.StyleMouseTrack
	draw.SetTextColor(noxcolor.RGB5551Color(240, 180, 42))
	draw.SetText(text)
	draw.SetBackgroundImage(loadNamedImage_42F970("UIRadio"))
	draw.SetSelectedImage(loadNamedImage_42F970("UIRadioLit"))
	draw.SetDisabledImage(loadNamedImage_42F970("UIRadio"))
	draw.SetEnabledImage(nil)
	draw.SetHighlightImage(nil)
	draw.SetGroup(group)
	status := gui.StatusEnabled | gui.StatusToggle | gui.StatusImage | gui.StatusSmoothText | gui.StatusNoFocus

	rdata, rfree := alloc.New(gui.RadioButtonData{})
	defer rfree()

	win := newRadioButton(g, par, status, px, py, w, h, draw, rdata)
	win.SetID(id)
	if par != nil {
		par.DispatchWindowMessage(gui.WindowNewChild{ID: id})
	}
	return win
}

func newRadioButton(g *gui.GUI, parent *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData, data *gui.RadioButtonData) *gui.Window {
	if !draw.Style.IsRadioButton() {
		return nil
	}
	win := g.NewWindowRaw(parent, status, px, py, w, h, gui.RadioButtonProcPre)
	if win == nil {
		return nil
	}
	gui.RadioButtonInit(win)
	if draw.Window == nil {
		draw.Window = win
	}
	d, _ := alloc.New(gui.RadioButtonData{})
	if data != nil {
		d.CenterLabel = data.CenterLabel
	}
	win.WidgetData = unsafe.Pointer(d)
	win.CopyDrawData(draw)
	return win
}
