package gui

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// TextSources resolves the localized text already assigned to a window.
type TextSources struct {
	Caption    func() string
	StaticText func() string
	Tooltip    func() string
}

type localizedText struct {
	resolve func() string
	last    string
}

type windowLocalizedText struct {
	caption localizedText
	static  localizedText
	tooltip localizedText
	strings *strman.StringManager
}

// TrackTextSources remembers the sources of labels loaded from window resources.
func (win *Window) TrackTextSources(sm *strman.StringManager, sources TextSources) {
	if win.isNilOrDead() {
		return
	}
	loc := &win.ext().localized
	if sources.Caption != nil {
		loc.caption = localizedText{resolve: sources.Caption, last: win.DrawData().Text()}
	}
	if sources.StaticText != nil {
		loc.static = localizedText{resolve: sources.StaticText, last: win.staticText()}
	}
	if sources.Tooltip != nil {
		loc.tooltip = localizedText{resolve: sources.Tooltip, last: win.DrawData().Tooltip()}
		loc.strings = sm
	}
}

// SetLocalizedText sets a widget label and keeps its source for language changes.
func (win *Window) SetLocalizedText(resolve func() string) {
	if win.isNilOrDead() {
		return
	}
	if win.DrawData().Style.Has(StyleStaticText) {
		win.setStaticText(resolve())
		win.TrackTextSources(nil, TextSources{StaticText: resolve})
	} else {
		win.DrawData().SetText(resolve())
		win.TrackTextSources(nil, TextSources{Caption: resolve})
	}
}

// SetLocalizedCaption assigns a resolved inline caption and keeps its source
// for language changes.
func (win *Window) SetLocalizedCaption(text string, resolve func() string) {
	if win.isNilOrDead() {
		return
	}
	win.DrawData().SetText(text)
	win.TrackTextSources(nil, TextSources{Caption: resolve})
}

func (win *Window) staticText() string {
	if !win.DrawData().Style.Has(StyleStaticText) || win.WidgetData == nil {
		return ""
	}
	return alloc.GoString16((*StaticTextData)(win.WidgetData).Text)
}

func (win *Window) setStaticText(text string) {
	win.DispatchWindowMessage(&StaticTextSetText{Str: text, Val: -1})
}

func (t *localizedText) refresh(read func() string, write func(string)) {
	if t.resolve == nil {
		return
	}
	if read() != t.last {
		// A runtime value has replaced the resource label.
		*t = localizedText{}
		return
	}
	write(t.resolve())
	t.last = read()
}

// RefreshLocalizedText updates resource labels on visible and hidden windows.
func (g *GUI) RefreshLocalizedText() {
	for win := g.head; win != nil; win = win.Next() {
		win.refreshLocalizedText()
	}
}

func (win *Window) refreshLocalizedText() {
	if win.isNilOrDead() {
		return
	}
	loc := &win.ext().localized
	draw := win.DrawData()
	loc.caption.refresh(draw.Text, draw.SetText)
	loc.static.refresh(win.staticText, win.setStaticText)
	loc.tooltip.refresh(draw.Tooltip, func(text string) { draw.SetTooltip(loc.strings, text) })
	for child := win.LastChild(); child != nil; child = child.Prev() {
		child.refreshLocalizedText()
	}
}
