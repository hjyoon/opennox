package legacy

import (
	"image"
	"slices"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const gameHelpSource = `C:\NoxPost\src\client\Gui\chathelp.c`

var gameHelpProcC unsafe.Pointer

func showClientGameHelp() {
	language := int32(GetServer().S().Strings().Lang())
	render := GetClient().R2()
	if int32(render.FontHeight(render.GetFonts().AsFont(nil))) > 10 {
		language = 2
	}
	resource := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, 164512+4*uintptr(language))))
	initializer := gameHelpEvent
	if gameHelpProcC != nil {
		initializer = gui.WrapFuncC(gameHelpProcC)
	}
	win := Nox_new_window_from_file(resource, initializer)
	if win != nil && gameHelpProcC != nil {
		win.SetMessageProcC(gameHelpProcC)
	}
	storeGUIWindowReference(&gameSetupWindows.help, win)
	if win == nil {
		return
	}
	showClientSetupDialog(win)
	display := clientDisplayStorageNative
	size := win.SizeVal
	x, y := int32((int(display.width)-size.X)/2), int32((int(display.height)-size.Y)/2)
	win.SetPos(image.Pt(int(x), int(y)))

	host := noxflags.HasGame(noxflags.GameHost)
	child := win.ChildByID(4102)
	optionsKey := GetClient().GetCtrlEvent().BindingTitle_42E8E0(keybind.EventToggleServerMenu, 1)
	key := "Sanchlp.wnd:ClientHelp"
	if host {
		key = "Sanchlp.wnd:Help"
	}
	help := memmap.PtrT[[512]uint16](0x5D4594, 1304656)
	format := loadLocalizedString(key, gameHelpSource)
	formatWideStringArgs(help[:], format, alloc.InternCString16(optionsKey), nil)

	chatKey := GetClient().GetCtrlEvent().BindingTitle_42E8E0(keybind.EventChat, 1)
	chat := memmap.PtrT[[128]uint16](0x5D4594, 1304400)
	format = loadLocalizedString("cdecode.c:KeyToChat", gameHelpSource)
	formatWideStringArgs(chat[:], format, alloc.InternCString16(chatKey), nil)
	if n := slices.Index(help[:], 0); n+1 < len(help) {
		help[n] = ' '
		end := n + 1 + copy(help[n+1:len(help)-1], chat[:slices.Index(chat[:], 0)])
		help[end] = 0
	}
	ownedServerWindowText(child, 16385, unsafe.Pointer(&help[0]), 0)
	if host {
		if ServerOptionsOpen_459DA0() == 0 {
			openServerOptionsWindow_457500()
		}
		setServerOptionsHidden(true)
	}
	if noxflags.HasGame(noxflags.GameModeQuest) || *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 {
		closeClientGameHelp_49C7A0()
	}
}

func showClientSetupDialog(win *gui.Window) {
	win.SetParent(nil)
	win.ShowModal()
	win.StackPush()
	GetClient().Cli().GUI.Focus(win)
}

func gameHelpEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() != 16391 {
		return gui.RawEventResp(1)
	}
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleGameHelpEvent(event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func handleGameHelpEvent(event int, control *gui.Window) int {
	if event == 16391 {
		Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		if control.ID() == 4103 {
			closeClientGameHelp_49C7A0()
		}
	}
	return 1
}

func DismissClientGameHelp_49C7A0() { closeClientGameHelp_49C7A0() }

func closeClientGameHelp_49C7A0() int32 {
	win := gameSetupWindows.help
	if win == nil {
		return 0
	}
	checkbox := win.ChildByID(4104)
	Set_nox_server_sanctuaryHelp_54276(int(^checkbox.DrawData().StateFlags >> 2 & 1))
	win.StackPop()
	win.Capture(false)
	destroyClientWindow(win)
	gameSetupWindows.help = nil
	GetClient().Cli().GUI.Focus(nil)
	if noxflags.HasGame(noxflags.GameHost) {
		return setServerOptionsHidden(false)
	}
	return 0
}
