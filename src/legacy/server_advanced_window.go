package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var advancedServerWindow, advancedServerTab *gui.Window
var advancedServerTabIndex uint32
var advancedServerProcC, advancedServerClickC unsafe.Pointer

func openAdvancedServerOptions(settings *server.GameSettingsRecord) int {
	if advancedServerWindow != nil || settings == nil {
		return 0
	}
	initializer := advancedServerOptionsEvent
	if advancedServerProcC != nil {
		initializer = gui.WrapFuncC(advancedServerProcC)
	}
	root := Nox_new_window_from_file("advanced.wnd", initializer)
	advancedServerWindow = root
	if root == nil {
		return 0
	}
	if advancedServerProcC != nil {
		root.SetMessageProcC(advancedServerProcC)
	}
	root.AddCleanup(func() {
		if advancedServerWindow == root {
			advancedServerWindow, advancedServerTab = nil, nil
		}
	})
	root.SetParent(nil)
	root.StackPush()
	root.ShowModal()
	if advancedServerClickC != nil {
		root.SetInputProcC(advancedServerClickC)
	} else {
		root.SetInputProc(consumeAdvancedServerTabInput_4BDDA0)
	}
	GetClient().Cli().GUI.Focus(root)
	return initializeAdvancedServerOptions_4BDC70(settings)
}

func consumeAdvancedServerTabInput_4BDDA0(*gui.Window, gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(1)
}

func initializeAdvancedServerOptions_4BDC70(settings *server.GameSettingsRecord) int {
	root := advancedServerWindow
	if root == nil || settings == nil {
		return 0
	}
	if noxflags.HasGame(noxflags.GameHost) {
		setOptionRadio(root.ChildByID(10167), true)
		advancedServerTabIndex = 0
	} else {
		setOptionRadio(root.ChildByID(10164), true)
		root.ChildByID(10167).SetEnabled(false)
		advancedServerTabIndex = 1
	}
	applyServerFilterSettings(settings)
	return openAdvancedServerTab_4BDD10()
}

func openAdvancedServerTab_4BDD10() int {
	if advancedServerWindow == nil {
		return 0
	}
	switch advancedServerTabIndex {
	case 0:
		settings := (*byte)(activeGameSettingsRecord_4165B0())
		advancedServerTab = openServerRuleList_4CEBA0(advancedServerWindow, settings)
	case 1:
		advancedServerTab = openServerSpellFilter_453850(advancedServerWindow)
	case 2:
		advancedServerTab = openServerObjectFilters_4530C0(advancedServerWindow, 0x1000000)
	case 3:
		advancedServerTab = openServerObjectFilters_4530C0(advancedServerWindow, 0x2000000)
	}
	// GAME.EXE 004BDD37 and 004BDD84 pass the current tab even when it is nil.
	GetClient().Cli().GUI.Focus(advancedServerTab)
	return 0
}

func advancedServerOptionsEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() != gui.EventControlActivated {
		return gui.RawEventResp(1)
	}
	first, _ := event.EventArgsC()
	return gui.RawEventResp(handleAdvancedServerOptionsEvent_4BDDB0(event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(first))))
}

func handleAdvancedServerOptionsEvent_4BDDB0(event int, control *gui.Window) int {
	if event != gui.EventControlActivated {
		return 1
	}
	// The native ID lookup treats a nil control as an unmatched ID.
	id := control.ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch {
	case id == 10148:
		if settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0()); settings != nil {
			settings.AllowedSpellMask = *serverSpellAllowanceMask_453F90()
			settings.AllowedWeaponMask = *serverWeaponAllowanceMask_453600()
			settings.AllowedArmorMask = *serverArmorFilterMask_6D3964()
		}
		closeAdvancedServerOptions_4BDF30()
	case id >= 10164 && id <= 10167:
		if tab := advancedServerTab; tab != nil {
			destroyClientWindow(tab)
			advancedServerTab = nil
		}
		advancedServerTabIndex = uint32((id - 10163) % 4)
		openAdvancedServerTab_4BDD10()
	}
	return 1
}

func closeAdvancedServerOptions_4BDF30() int {
	root := advancedServerWindow
	if root == nil {
		return 0
	}
	root.StackPop()
	destroyClientWindow(root)
	advancedServerWindow, advancedServerTab = nil, nil
	GetClient().Cli().GUI.Focus(nil)
	return 0
}

func refreshOpenAdvancedServerOptions_4BDF70(settings *server.GameSettingsRecord) int32 {
	if advancedServerWindow == nil {
		return 0
	}
	return refreshAdvancedServerOptions_4BDF90(settings)
}

func refreshAdvancedServerOptions_4BDF90(settings *server.GameSettingsRecord) int32 {
	if settings == nil {
		return 0
	}
	applyServerFilterSettings(settings)
	switch advancedServerTabIndex {
	case 1:
		return refreshServerSpellFilter_454120()
	case 2, 3:
		return refreshServerObjectFilter_453750()
	default:
		return 0
	}
}
