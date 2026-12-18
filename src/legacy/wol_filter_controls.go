package legacy

import (
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Resolution controls in filter.wnd.
const (
	wolFilterLimitResolutionID = 10015
	wolFilterBelow800x600ID    = 10016
	wolFilterBelow1024x768ID   = 10017
)

var wolFilterWindow, wolFilterOptions *gui.Window
var wolFilterSetIndex int32
var wolFilterProcC unsafe.Pointer

func wolFilterEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	code := event.EventCode()
	var control *gui.Window
	if code == 0x4007 {
		sender, _ := event.EventArgsC()
		control = AsWindowP(alloc.PointerFromNativeWord(sender))
	}
	return gui.RawEventResp(handleWOLFilterEvent(code, control))
}

func setWOLResolutionChoicesEnabled(parent *gui.Window, enabled bool) {
	for id := int32(wolFilterBelow800x600ID); id <= wolFilterBelow1024x768ID; id++ {
		legacyWindowChildByID(parent, id).SetEnabled(enabled)
	}
}

func wolFilterSelected(win *gui.Window) uint32 {
	return win.DrawData().StateFlags >> 2 & 1
}

func HideWOLFilter() int32 {
	win := wolFilterWindow
	if win == nil {
		return -2
	}
	if *wolServerFilterMode(wolFilterSetIndex) == 2 {
		filter := wolServerFilterRecord(wolFilterSetIndex)
		child := func(id int32) *gui.Window { return legacyWindowChildByID(win, id) }
		filter.CheckLatency = wolFilterSelected(child(10028))
		pingText := child(10031).DispatchWindowMessage(gui.AsWindowEvent(gui.EventEntryGetData, 0, 0))
		var text *uint16
		if pingText != nil {
			text = (*uint16)(alloc.PointerFromNativeWord(pingText.EventRespC()))
		}
		latency, _, _ := scanLegacyLongWidth(text, 10, legacyLongPrefixes{}, nativeLongBits)
		filter.MaxLatency = uint32(latency)
		filter.ExcludeClosed = wolFilterSelected(child(10029))
		filter.ExcludePrivate = wolFilterSelected(child(10030))
		filter.ResolutionFilterSelection = 0
		if wolFilterSelected(child(wolFilterLimitResolutionID)) != 0 {
			displayMode := 2 - wolFilterSelected(child(wolFilterBelow800x600ID))
			filter.ResolutionFilterSelection = uint32(server.ServerLimitMaxRes) | displayMode
		}
		filter.MatchRules = wolFilterSelected(child(10014))
		filter.MatchVersion = wolFilterSelected(child(10018))
	}
	win.Hide()
	return 0
}

func NewWOLFilter(parent *gui.Window, internet bool) *gui.Window {
	initialize := wolFilterEvent
	if wolFilterProcC != nil {
		initialize = gui.WrapFuncC(wolFilterProcC)
	}
	win := Nox_new_window_from_file("filter.wnd", initialize)
	wolFilterWindow = win
	if win == nil {
		return nil
	}
	// GAME.EXE 00489BCE reads the LAN or Internet record when opening this window.
	wolFilterSetIndex = int32(bool2int(internet))
	child := func(id int32) *gui.Window { return legacyWindowChildByID(win, id) }
	options := child(10012)
	wolFilterOptions = options
	filter := wolServerFilterRecord(wolFilterSetIndex)
	win.SetParent(parent)
	options.SetParent(win)
	if wolFilterProcC != nil {
		win.SetMessageProcC(wolFilterProcC)
		options.SetMessageProcC(wolFilterProcC)
	} else {
		options.SetMessageProc(wolFilterEvent)
	}
	if filter.CheckLatency != 0 {
		child(10028).DrawData().StateFlags |= 4
	}
	text, free := alloc.CString16(strconv.FormatInt(int64(int32(filter.MaxLatency)), 10))
	child(10031).DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventEntrySetText, unsafe.Pointer(text), ^uintptr(0)))
	free()
	for _, field := range []struct {
		value uint32
		id    int32
	}{
		{filter.ExcludeClosed, 10029},
		{filter.ExcludePrivate, 10030},
		{filter.ResolutionFilterSelection, wolFilterLimitResolutionID},
	} {
		if field.value != 0 {
			child(field.id).DrawData().StateFlags |= 4
		}
	}
	radio := int32(wolFilterBelow800x600ID)
	if filter.ResolutionFilterSelection&2 != 0 {
		radio = wolFilterBelow1024x768ID
	}
	selected := child(radio)
	selected.DrawData().StateFlags |= 4
	for _, field := range []struct {
		value uint32
		id    int32
	}{
		{filter.MatchRules, 10014},
		{filter.MatchVersion, 10018},
	} {
		if field.value != 0 {
			selected = child(field.id)
			selected.DrawData().StateFlags |= 4
		}
	}
	switch *wolServerFilterMode(wolFilterSetIndex) {
	case 0:
		selected = child(10024)
		options.Hide()
	case 1:
		selected = child(10025)
		options.Hide()
	case 2:
		selected = child(10026)
		showWOLFilterOptions()
	}
	selected.DrawData().StateFlags |= 4
	return win
}

func showWOLFilterOptions() {
	options := wolFilterOptions
	options.Show()
	ping := legacyWindowChildByID(options, 10031)
	ping.SetEnabled(wolFilterSelected(legacyWindowChildByID(options, 10028)) != 0)
	setWOLResolutionChoicesEnabled(options, wolFilterSelected(legacyWindowChildByID(options, wolFilterLimitResolutionID)) != 0)
}

func handleWOLFilterEvent(event int, control *gui.Window) int {
	if event == 23 {
		return 1
	}
	if event != 16391 {
		return 0
	}
	id := control.ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	root, options := wolFilterWindow, wolFilterOptions
	switch id {
	case wolFilterLimitResolutionID:
		setWOLResolutionChoicesEnabled(root, wolFilterSelected(control) == 0)
	case 10024, 10025:
		*wolServerFilterMode(wolFilterSetIndex) = uint32(id - 10024)
		options.Hide()
	case 10026:
		*wolServerFilterMode(wolFilterSetIndex) = 2
		showWOLFilterOptions()
	case 10028:
		ping := legacyWindowChildByID(root, 10031)
		ping.SetEnabled(wolFilterSelected(control) == 0)
	}
	return 0
}

func DestroyWOLFilter() int32 {
	win := wolFilterWindow
	if win == nil {
		return 0
	}
	HideWOLFilter()
	win.Capture(false)
	ret := destroyClientWindow(win)
	wolFilterWindow, wolFilterOptions = nil, nil
	return ret
}
