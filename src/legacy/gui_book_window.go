package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

type bookWidgetCallbacks struct {
	event, draw, tooltip unsafe.Pointer
}

var bookWindowABI struct {
	list, tab, previous, next, icon, reward bookWidgetCallbacks
}

func setBookWindowCallbacks(win *gui.Window, abi bookWidgetCallbacks, event gui.WindowFunc, draw gui.WindowDrawFunc, tooltip gui.WindowTooltipFunc) {
	if win == nil {
		return
	}
	if abi.event != nil || abi.draw != nil || abi.tooltip != nil {
		win.SetInputProcC(abi.event)
		win.SetDrawC(abi.draw)
		win.SetTooltipFunc(abi.tooltip)
		return
	}
	win.SetAllFuncs(event, draw, nil)
	win.SetTooltip(tooltip)
}

func Nox_xxx_bookInit_45B9D0() int {
	state, windows, details := clientBookStateStorage, bookWindowStorage, bookDetailStorage
	state.playerWord = worldOwnerStorage.localClientPlayerWord_853BB0
	for i, name := range [...]string{"ArrowNW", "ArrowN", "ArrowNE", "ArrowW", "ArrowE", "ArrowSW", "ArrowS", "ArrowSE"} {
		windows.arrows[i] = Nox_xxx_gLoadImg(name).C()
		if windows.arrows[i] == nil {
			return 0
		}
	}
	windows.background = Nox_xxx_gLoadImg("BookOfKnowledge").C()
	if windows.background == nil {
		return 0
	}
	windows.guideTabLit = Nox_xxx_gLoadImg("GuideTabLit").C()
	if windows.guideTabLit == nil {
		return 0
	}
	windows.spellTabLit = Nox_xxx_gLoadImg("SpellTabLit").C()
	if windows.spellTabLit == nil {
		return 0
	}
	details.forward = Nox_xxx_gLoadAnim("BookPageForward")
	if details.forward == nil {
		return 0
	}
	setBookPageAnimation(details.forward, false)
	details.backward = Nox_xxx_gLoadAnim("BookPageBackward")
	if details.backward == nil {
		return 0
	}
	setBookPageAnimation(details.backward, false)

	g := GetClient().Cli().GUI
	root := g.NewWindowRaw(nil, 1196, 5, int(clientDisplayStorageNative.height)-323, 285, 168, nil)
	root.AnchorToCanvas(gui.CanvasStart, gui.CanvasEnd)
	windows.list = root
	root.AddCleanup(func() {
		if windows.list == root {
			windows.list = nil
			details.leftArrow, details.rightArrow, details.pageIcon = nil, nil, nil
		}
	})
	setBookWindowCallbacks(root, bookWindowABI.list, bookListEvent, drawBookList_45BD40, nil)
	root.Hide()
	guide := g.NewWindowRaw(root, 8, 257, 15, 27, 40, nil)
	if guide == nil {
		return 0
	}
	setBookWindowCallbacks(guide, bookWindowABI.tab, bookTabEvent, drawBookTab, bookTabHover)
	guide.SetID(1320)
	spells := g.NewWindowRaw(root, 8, 253, 61, 27, 40, nil)
	if spells == nil {
		return 0
	}
	setBookWindowCallbacks(spells, bookWindowABI.tab, bookTabEvent, drawBookTab, bookTabHover)
	spells.SetID(1310)
	details.leftArrow = g.NewWindowRaw(root, 136, 24, 138, 20, 20, nil)
	setBookWindowCallbacks(details.leftArrow, bookWindowABI.previous, bookPreviousEvent, nil, nil)
	windowFieldImage(details.leftArrow, unsafe.Pointer(Nox_xxx_gLoadImg("ArrowW").C()), 1)
	details.rightArrow = g.NewWindowRaw(root, 136, 233, 138, 20, 20, nil)
	setBookWindowCallbacks(details.rightArrow, bookWindowABI.next, bookNextEvent, nil, nil)
	windowFieldImage(details.rightArrow, unsafe.Pointer(Nox_xxx_gLoadImg("ArrowE").C()), 1)
	details.pageIcon = g.NewWindowRaw(root, 8, 63, 19, 30, 30, nil)
	setBookWindowCallbacks(details.pageIcon, bookWindowABI.icon, bookPageIconEvent, drawBookPageIcon, nil)
	details.pageIcon.Hide()
	reward := g.NewWindowRaw(nil, 40, 0, 0, 30, 30, nil)
	storeGUIWindowReference(&details.reward, reward)
	setBookWindowCallbacks(reward, bookWindowABI.reward, nil, drawBookReward, nil)
	reward.Hide()
	state.pageMode, state.guideMode, state.showDetailPage, state.listPage = 0, 0, 1, 0
	return 1
}

func bookListEvent(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	pos, _ := event.EventArgsC()
	return gui.RawEventResp(handleBookList(win, uint32(event.EventCode()), uint32(pos)))
}

func bookPreviousEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleBookPreviousPage(event.EventCode()))
}

func bookNextEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleBookNextPage(event.EventCode()))
}

func bookPageIconEvent(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	pos, _ := event.EventArgsC()
	return gui.RawEventResp(handleBookPageIcon(win, event.EventCode(), uint32(pos)))
}

func bookTabEvent(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleBookTab(uint32(win.ID()), uint32(event.EventCode())))
}

func bookTabHover(win *gui.Window, _ *gui.WindowData, _ uintptr) {
	bookTabTooltip(uint32(win.ID()))
}

func drawBookTab(*gui.Window, *gui.WindowData) int { return 1 }
