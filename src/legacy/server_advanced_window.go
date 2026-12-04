package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var advancedServerWindow, advancedServerTab *gui.Window
var advancedServerTabIndex uint32
var advancedServerProcC, advancedServerClickC unsafe.Pointer

func openAdvancedServerOptions(settings *server.Settings2) int {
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
		root.SetInputProc(func(*gui.Window, gui.WindowEvent) gui.WindowEventResp { return gui.RawEventResp(1) })
	}
	GetClient().Cli().GUI.Focus(root)
	return initializeAdvancedServerOptions(settings)
}

func initializeAdvancedServerOptions(settings *server.Settings2) int {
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
	return openAdvancedServerTab()
}

func openAdvancedServerTab() int {
	root := advancedServerWindow
	if root == nil {
		return 0
	}
	var tab *gui.Window
	switch advancedServerTabIndex {
	case 0:
		tab = openServerRuleList(root, (*byte)(activeGameSettingsRecord_4165B0()))
	case 1:
		tab = openServerSpellFilter(root)
	case 2:
		tab = openServerObjectFilters(root, 0x1000000)
	case 3:
		tab = openServerObjectFilters(root, 0x2000000)
	default:
		return 0
	}
	advancedServerTab = tab
	if tab != nil {
		GetClient().Cli().GUI.Focus(tab)
	}
	return 0
}

func advancedServerOptionsEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() != 16391 {
		return gui.RawEventResp(1)
	}
	first, _ := event.EventArgsC()
	return gui.RawEventResp(handleAdvancedServerOptionsEvent(event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(first))))
}

func handleAdvancedServerOptionsEvent(event int, control *gui.Window) int {
	if event != 16391 || control == nil {
		return 1
	}
	id := control.ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch {
	case id == 10148:
		if settings := (*server.Settings2)(activeGameSettingsRecord_4165B0()); settings != nil {
			settings.AllowedSpellMask = *memmap.PtrT[server.Settings3](0x5D4594, serverSpellFilterMaskOffset_6D3984)
			settings.AllowedWeaponMask = *memmap.PtrT[[4]byte](0x5D4594, serverWeaponFilterMaskOffset_6D3960)
			settings.AllowedArmorMask = memmap.Uint32(0x5D4594, serverArmorFilterMaskOffset_6D3964)
		}
		closeAdvancedServerOptions()
	case id >= 10164 && id <= 10167:
		if tab := advancedServerTab; tab != nil {
			destroyClientWindow(tab)
			advancedServerTab = nil
		}
		advancedServerTabIndex = uint32((id - 10163) % 4)
		openAdvancedServerTab()
	}
	return 1
}

func closeAdvancedServerOptions() int {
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

func refreshOpenAdvancedServerOptions(settings *server.Settings2) int32 {
	if advancedServerWindow == nil {
		return 0
	}
	return refreshAdvancedServerOptions(settings)
}

func refreshAdvancedServerOptions(settings *server.Settings2) int32 {
	if settings == nil {
		return 0
	}
	applyServerFilterSettings(settings)
	switch advancedServerTabIndex {
	case 1:
		return refreshServerSpellFilter454120()
	case 2, 3:
		return refreshServerObjectFilter453750()
	default:
		return 0
	}
}
