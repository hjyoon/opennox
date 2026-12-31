package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const serverGeneralStrings = `C:\NoxPost\src\client\Gui\ServOpts\general.c`

var (
	serverGeneralWindow *gui.Window // PE32 00714208. Read by 004AD840.

	networkServerGeneralFiles_5B15F4  = serverOptionWindowFiles{regular: "general.wnd", tall: "lgeneral.wnd"}
	internetServerGeneralFiles_5B161C = serverOptionWindowFiles{regular: "wgeneral.wnd", tall: "lwgenerl.wnd"}
	serverConnectionLabelKeys_5B15E4  = [...]string{"T1", "Cable", "ISDN", "Modem"}
)

func markServerGeneralChoice(root *gui.Window, id uint) {
	if control := root.ChildByID(id); control != nil {
		control.DrawData().StateFlags |= 4
	}
}

func refreshServerGeneral4AD840() int32 {
	root := serverGeneralWindow
	if root == nil {
		return 0
	}
	if autoRespawnRule_40A5F0() != 0 {
		if control := root.ChildByID(10301); control != nil {
			control.DrawData().StateFlags |= 4
			if noxflags.HasGame(noxflags.GameModeElimination) {
				control.SetEnabled(false)
			}
		}
	}
	if Get_nox_server_sendMotd_108752() != 0 {
		markServerGeneralChoice(root, 10302)
	}
	if MapCycleEnabled_4D0D70() != 0 {
		markServerGeneralChoice(root, 10304)
	}
	if ServerSettingFlagEnabled_409F40(ServerRuleItemRespawn) != 0 {
		markServerGeneralChoice(root, 10305)
	}
	if ServerSettingFlagEnabled_409F40(ServerRuleCamperAlarm) != 0 {
		markServerGeneralChoice(root, 10306)
	}
	if !usesInternetServerControls() {
		return 0
	}
	conn := ServerConnectionType_5D53A0()
	if conn < 1 || conn > len(serverConnectionLabelKeys_5B15E4) {
		return 0
	}
	kind, rate := root.ChildByID(10316), root.ChildByID(10312)
	if kind == nil || rate == nil {
		return 0
	}
	label := loadLocalizedString(serverConnectionLabelKeys_5B15E4[conn-1], serverGeneralStrings)
	if label == nil {
		return 0
	}
	g := GetClient().Cli().GUI
	if g.OwnsWindow(kind) {
		kind.DispatchWindowMessage(gui.AsWindowPointerEvent(16385, unsafe.Pointer(label), ^uintptr(0)))
	}
	if g.OwnsWindow(rate) {
		if result := rate.DispatchWindowMessage(gui.AsWindowEvent(16394, uintptr(int64(4-int32(ServerUpdateRate_40A6C0()))), 0)); result != nil {
			return int32(result.EventRespC())
		}
	}
	return 0
}

func RefreshServerGeneralOptions_4AD840() { refreshServerGeneral4AD840() }

func openServerGeneral(parent *gui.Window) *gui.Window {
	language := serverOptionWindowLanguage()
	if serverGeneralWindow != nil {
		return nil
	}
	internet := usesInternetServerControls()
	files := networkServerGeneralFiles_5B15F4
	if internet {
		files = internetServerGeneralFiles_5B161C
	}
	resource := files.forLanguage(language)
	if resource == "" {
		resource = files.regular
	}
	root := Nox_new_window_from_file(resource, serverGeneralEvent)
	serverGeneralWindow = root
	if root == nil {
		return nil
	}
	root.AddCleanup(func() {
		if serverGeneralWindow == root {
			serverGeneralWindow = nil
		}
	})
	root.SetParent(parent)
	root.SetDraw(drawServerGeneral_4AD570)
	if noxflags.HasGame(noxflags.GameModeCTF | noxflags.GameModeElimination) {
		root.ChildByID(10306).SetEnabled(false)
	}
	refreshServerGeneral4AD840()
	if internet {
		sizeServerGeneralConnectionList_4AD4B0()
		if owner := root.ChildByID(10310); owner != nil {
			owner.DrawData().Window = root
			owner.SetMessageProc(serverGeneralEvent)
		}
		if list := root.ChildByID(10317); list != nil {
			list.DrawData().Window = root
			for _, key := range serverConnectionLabelKeys_5B15E4 {
				if text := loadLocalizedString(key, serverGeneralStrings); text != nil {
					serverOptionText(list, 16397, unsafe.Pointer(text), ^uintptr(0))
				}
			}
		}
	} else if advanced := root.ChildByID(10319); advanced != nil {
		advanced.SetHidden(true)
	}
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		root.ChildByID(10304).SetEnabled(false)
	}
	return serverGeneralWindow
}

// sizeServerGeneralConnectionList_4AD4B0 sizes the list from the four localized labels.
// GAME.EXE PE32 file offset 0x0AD4B0.
func sizeServerGeneralConnectionList_4AD4B0() int32 {
	root := serverGeneralWindow
	if root == nil {
		return 0
	}
	list, button := root.ChildByID(10317), root.ChildByID(10316)
	if list == nil || button == nil {
		return 0
	}
	render := GetClient().R2()
	font := render.GetFonts().AsFont(list.DrawData().FontC())
	height := len(serverConnectionLabelKeys_5B15E4)*(render.FontHeight(font)+1) + 2
	var widest int32
	for _, key := range serverConnectionLabelKeys_5B15E4 {
		if text := loadLocalizedString(key, serverGeneralStrings); text != nil {
			size := measureWrappedUTF16_43F840(render, font, alloc.String16Units(text), 0, noxrender.TextPlain)
			widest = max(widest, int32(size.X))
		}
	}
	right := list.End().X
	width := max(button.Size().X, int(widest)+7)
	list.SetSize(image.Pt(width, height))
	list.SetPos(image.Pt(right-width, list.Offs().Y))
	return int32(button.SizeVal.X)
}

func drawServerGeneral_4AD570(_ *gui.Window, _ *gui.WindowData) int {
	if serverGeneralWindow != nil && usesInternetServerControls() {
		list := serverGeneralWindow.ChildByID(10317)
		dismissServerOptionListOutside(list, GetClient().GetMousePos())
	}
	return 1
}

func serverGeneralEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	first, second := event.EventArgsC()
	var sender unsafe.Pointer
	if event.EventCode() == 16391 || event.EventCode() == 16400 {
		sender = alloc.PointerFromNativeWord(first)
	}
	return gui.RawEventResp(handleServerGeneral(event.EventCode(), sender, second))
}

func handleServerGeneral(event int, pointer unsafe.Pointer, arg uintptr) int {
	if event == 16393 {
		setServerUpdateRate_40A6D0(4 - int32(arg))
		return 0
	}
	sender := AsWindowP(pointer)
	if event == 0x4007 {
		// 004AD6E1 reads the ID before the sound callback. An absent
		// sender still plays the click and matches no control.
		id := sender.ID()
		Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		switch id {
		case 10301:
			setAutoRespawnRule_40A5E0(int32(bool2int(autoRespawnRule_40A5F0() == 0)))
		case 10302:
			legacyWords.nox_server_sendMotd_108752 ^= 1
		case 10304:
			setMapCycleEnabled_4D0D90(int32(bool2int(MapCycleEnabled_4D0D70() == 0)))
		case 10305:
			toggleServerRuleFlags_409EF0(ServerRuleItemRespawn)
		case 10306:
			toggleServerRuleFlags_409EF0(ServerRuleCamperAlarm)
			if ServerSettingFlagEnabled_409F40(ServerRuleCamperAlarm) == 0 {
				GetServer().S().ResetAllPlayerCamping_4D7EA0()
			}
		case 10316:
			if list := serverOptionChild(serverGeneralWindow, 10317); list != nil {
				list.SetHidden(false)
				list.ShowModal()
				list.Capture(true)
			}
		case 10319:
			openServerPerformanceOptions_4BDFD0()
		}
		return 0
	}
	if event != 16400 || sender == nil || serverGeneralWindow == nil || sender.ID() != 10317 {
		return 0
	}
	data := (*gui.ScrollListBoxData)(sender.WidgetData)
	selected := int32(serverOptionEvent(sender, 16404, 0, 0))
	if data == nil || selected < 0 || selected >= int32(data.ItemCount) {
		return 0
	}
	kind, rate := serverGeneralWindow.ChildByID(10316), serverGeneralWindow.ChildByID(10312)
	if kind == nil || rate == nil {
		return 0
	}
	text := serverOptionEvent(sender, 16406, arg, 0)
	if text == 0 {
		return 0
	}
	serverOptionEvent(kind, 16385, text, ^uintptr(0))
	applyServerConnectionType(int(selected + 1))
	serverOptionEvent(rate, 16394, uintptr(4-int32(ServerUpdateRate_40A6C0())), 0)
	sender.SetHidden(true)
	sender.Capture(false)
	return 0
}
