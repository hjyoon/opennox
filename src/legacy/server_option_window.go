package legacy

import (
	"context"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var serverOptionProcC, serverOptionKeyC, serverOptionDrawC unsafe.Pointer
var serverOptionsAutoAssignTipC, serverOptionsTeamDamageTipC unsafe.Pointer

func Nox_xxx_guiServerOptsLoad_457500() { openServerOptionsWindow() }

func openServerOptionsWindow() int {
	if Nox_gui_xxx_check_446360() != 0 {
		return 1
	}
	if serverWindows.options != nil {
		Nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
		Nox_xxx_guiServerOptionsTryHide_4574D0()
		return 1
	}
	if noxflags.HasGame(noxflags.GameHost) {
		Sub_459D50(1)
		if legacyWords.dword_587000_129656 != 0 {
			intrusiveListClear425760(serverOptionsRules)
		}
	}
	render := GetClient().R2()
	language := int32(GetServer().S().Strings().Lang())
	if int32(render.FontHeight(render.GetFonts().AsFont(nil))) > 10 {
		language = 2
	}
	if language < 0 || language >= 9 {
		language = 0
	}
	resource := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, 129760+4*uintptr(language))))
	initializer := serverOptionEventCallback
	if serverOptionProcC != nil {
		initializer = gui.WrapFuncC(serverOptionProcC)
	}
	root := Nox_new_window_from_file(resource, initializer)
	if root != nil && serverOptionProcC != nil {
		root.SetFunc94C(serverOptionProcC)
	}
	serverWindows.options = root
	if root == nil {
		return 0
	}
	render.SetTabWidth(100)
	root.SetPos(image.Pt(int(int32(clientDisplayStorageNative.width)-int32(root.SizeVal.X)-10), 0))
	if serverOptionKeyC != nil {
		root.SetFunc93C(serverOptionKeyC)
	} else {
		root.SetFunc93(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			first, second := event.EventArgsC()
			return gui.RawEventResp(serverOptionWindowKey(event.EventCode(), first, second))
		})
	}
	if serverOptionDrawC != nil {
		root.SetDrawC(serverOptionDrawC)
	} else {
		root.SetDraw(drawServerOptionsFrame)
	}
	serverOptionsNameEntry = root.ChildByID(10101)
	children := &serverOptionChildren
	children.mapList = root.ChildByID(10114)
	children.mapPanel = root.ChildByID(10183)
	children.pane10197 = root.ChildByID(10197)
	children.pane10199 = root.ChildByID(10199)
	children.pane10150 = root.ChildByID(10150)
	children.lessonLimit = root.ChildByID(10134)
	children.timeLimit = root.ChildByID(10135)
	children.pane10153 = root.ChildByID(10153)
	installServerOptionTooltip(root.ChildByID(10331), serverOptionsAutoAssignTipC, "AutoAssignOnTT", "AutoAssignOffTT")
	installServerOptionTooltip(root.ChildByID(10333), serverOptionsTeamDamageTipC, "TeamDamageOnTT", "TeamDamageOffTT")

	panels := [...]*gui.Window{children.pane10150, children.playersTab, children.pane10153,
		children.mapPanel, children.pane10197, children.pane10199}
	for _, panel := range panels {
		if panel != nil {
			panel.DrawData().Window = root
		}
	}
	for _, panel := range panels {
		if panel == nil {
			continue
		}
		if serverOptionProcC != nil {
			panel.SetFunc94C(serverOptionProcC)
		} else {
			panel.SetFunc94(serverOptionEventCallback)
		}
	}
	*memmap.PtrPtr(0x5D4594, 1046352) = unsafe.Pointer(Nox_xxx_gLoadImg("UITabs1").C())
	serverOptionsTabImage2 = Nox_xxx_gLoadImg("UITabs2").C()
	serverOptionsTabImage3 = Nox_xxx_gLoadImg("UITabs3").C()
	slider, lit := Nox_xxx_gLoadImg("UISlider").C(), Nox_xxx_gLoadImg("UISliderLit").C()
	configureServerListScrollbar(children.mapPanel, children.mapList, 10182, 10180, 10181, slider, lit)

	root.ChildByID(10160).DrawData().Field0 |= 4
	settings := (*server.Settings2)(selectGameSettingsRecord_4165D0(0))
	if noxflags.HasGame(noxflags.GameHost) {
		refreshGameSettings_4161E0()
	}
	loadServerOptionModeStrings()
	refreshServerOptionControls(settings)
	sizeServerOptionModeList()
	if noxflags.HasGame(noxflags.GameHost) {
		copyGameSettingsRecord_4165F0(0, 1)
		selectGameSettingsRecord_4165D0(1)
	} else {
		team := root.ChildByID(10159)
		title := loadLocalizedString("servopts.wnd:teams", serverOptionsStringsFile)
		ownedServerWindowText(team, 16385, unsafe.Pointer(title), ^uintptr(0))
		tip := alloc.GoString16(loadLocalizedString("servopts.wnd:TeamTT", serverOptionsStringsFile))
		team.DrawData().SetTooltip(GetClient().Cli().Strings(), tip)
		root.ChildByID(10149).SetHidden(false)
		children.pane10199.SetHidden(true)
		hideServerOptionRange(root, 10145, 10146, true)
	}
	if legacyWords.dword_587000_129656 != 0 {
		if Sub_4D6F30() != 0 || *legacyQuestStateWord(1556160) != 0 {
			ExecConsoleCmd(context.Background(), "execrul OTQuest.rul")
		} else if noxflags.HasEngine(noxflags.EngineNoRendering) {
			ExecConsoleCmd(context.Background(), "execrul server.rul")
		}
	}
	legacyWords.dword_587000_129656 = 0
	return 1
}

func installServerOptionTooltip(win *gui.Window, callback unsafe.Pointer, active, inactive string) {
	if win == nil {
		return
	}
	if callback != nil {
		win.SetTooltipFunc(callback)
		return
	}
	win.SetTooltip(func(_ *gui.Window, draw *gui.WindowData, _ uintptr) {
		key := inactive
		if draw.Field0&4 != 0 {
			key = active
		}
		setCursorTooltipWide(loadLocalizedString(key, serverOptionsStringsFile))
	})
}
