package legacy

import (
	"image"
	"slices"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	gameHelpTextID                = 4102
	gameHelpAcceptID              = 4103
	gameHelpSkipAgainID           = 4104
	gameHelpLinesOffset_712DE4    = 0x712DE4 - 0x5D4594
	gameHelpChatLineOffset_712CE4 = 0x712CE4 - 0x5D4594
	gameHelpSource                = `C:\NoxPost\src\client\Gui\chathelp.c`
	chatKeyHintString             = "cdecode.c:KeyToChat"
)

var gameHelpProcC unsafe.Pointer
var chatHelpWindowFiles_5AF2A0 = serverOptionWindowFiles{regular: "sanchlp.wnd", tall: "lsanchlp.wnd"}

func showClientGameHelp() {
	resource := chatHelpWindowFiles_5AF2A0.forLanguage(serverOptionWindowLanguage())
	if resource == "" {
		gameSetupWindows.help = nil
		return
	}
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
	// GAME.EXE 0049C5D3 and 0049C5E4 subtract at DWORD width before dividing.
	x, y := (display.width-int32(size.X))/2, (display.height-int32(size.Y))/2
	win.SetPos(image.Pt(int(x), int(y)))

	key := "Sanchlp.wnd:ClientHelp"
	if noxflags.HasGame(noxflags.GameHost) {
		key = "Sanchlp.wnd:Help"
	}
	child := win.ChildByID(gameHelpTextID)
	optionsKey := GetClient().GetCtrlEvent().BindingTitle_42E8E0(keybind.EventToggleServerMenu, 1)
	help := memmap.PtrT[[512]uint16](0x5D4594, gameHelpLinesOffset_712DE4)
	format := loadLocalizedString(key, gameHelpSource)
	formatWideStringArgs(help[:], format, alloc.InternCString16(optionsKey), nil)

	chatKey := GetClient().GetCtrlEvent().BindingTitle_42E8E0(keybind.EventChat, 1)
	chat := memmap.PtrT[[128]uint16](0x5D4594, gameHelpChatLineOffset_712CE4)
	format = loadLocalizedString(chatKeyHintString, gameHelpSource)
	formatWideStringArgs(chat[:], format, alloc.InternCString16(chatKey), nil)
	if n := slices.Index(help[:], 0); n+1 < len(help) {
		help[n] = ' '
		end := n + 1 + copy(help[n+1:len(help)-1], chat[:slices.Index(chat[:], 0)])
		help[end] = 0
	}
	ownedServerWindowText(child, gui.EventStaticTextSetText, unsafe.Pointer(&help[0]), 0)
	if noxflags.HasGame(noxflags.GameHost) {
		if ServerOptionsOpen_459DA0() == 0 {
			openServerOptionsWindow_457500()
		}
		setServerOptionsHidden_459D80(true)
	}
	if noxflags.HasGame(noxflags.GameModeQuest) || *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 {
		closeClientGameHelp_49C7A0()
	}
}

// ShowChatMapEntryMessages_43DF81 posts the two welcome notices after a local
// copy of a chat map loads. GAME.EXE PE32 file offset 0x03DF81.
func ShowChatMapEntryMessages_43DF81() {
	const source = `C:\NoxPost\src\Client\System\gameloop.c`
	printOriginalLocalizedCenterMessage_445490("cdecode.c:EnterChat", source)
	chatKey := GetClient().GetCtrlEvent().BindingTitle_42E8E0(keybind.EventChat, 1)
	format := GetServer().S().OriginalLocalizedText_40F1D0(chatKeyHintString, source)
	var hint [centerMessageTextCapacity]uint16
	FormatWideStringNotice_40202F(hint[:], format, utf16.Encode([]rune(chatKey)))
	printCenteredText445490(&hint[0])
}

func showClientSetupDialog(win *gui.Window) {
	win.SetParent(nil)
	win.ShowModal()
	win.StackPush()
	GetClient().Cli().GUI.Focus(win)
}

func gameHelpEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() != gui.EventControlActivated {
		return gui.RawEventResp(1)
	}
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleGameHelpEvent(event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func handleGameHelpEvent(event int, control *gui.Window) int {
	if event == gui.EventControlActivated {
		id := control.ID()
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundButtonPress, 100)
		if id == gameHelpAcceptID {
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
	checkbox := win.ChildByID(gameHelpSkipAgainID)
	Set_nox_server_sanctuaryHelp_54276(int(^checkbox.DrawData().StateFlags >> 2 & 1))
	win.StackPop()
	win.Capture(false)
	destroyClientWindow(win)
	gameSetupWindows.help = nil
	GetClient().Cli().GUI.Focus(nil)
	if noxflags.HasGame(noxflags.GameHost) {
		return setServerOptionsHidden_459D80(false)
	}
	return 0
}

func hasServerHelpWindow_49C810() bool { return gameSetupWindows.help != nil }
