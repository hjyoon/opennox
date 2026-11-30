package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const serverGeneralStrings = `C:\NoxPost\src\client\Gui\ServOpts\general.c`

var serverGeneralWindow *gui.Window
var serverGeneralProcC, serverGeneralDrawC unsafe.Pointer

func serverConnectionLabelWide(offset uintptr) *uint16 {
	key := (*byte)(*memmap.PtrPtr(0x587000, offset))
	if key == nil {
		return nil
	}
	return loadLocalizedString(alloc.GoString(key), serverGeneralStrings)
}

func markServerGeneralChoice(root *gui.Window, id uint) {
	if control := root.ChildByID(id); control != nil {
		control.DrawData().Field0 |= 4
	}
}

func refreshServerGeneral4AD840() int32 {
	root := serverGeneralWindow
	if root == nil {
		return 0
	}
	if Nox_server_doPlayersAutoRespawn_40A5F0() != 0 {
		if control := root.ChildByID(10301); control != nil {
			control.DrawData().Field0 |= 4
			if noxflags.HasGame(noxflags.GameModeElimination) {
				control.SetEnabled(false)
			}
		}
	}
	if Get_nox_server_sendMotd_108752() != 0 {
		markServerGeneralChoice(root, 10302)
	}
	if Sub_4D0D70() != 0 {
		markServerGeneralChoice(root, 10304)
	}
	if sub409F40Native(2) != 0 {
		markServerGeneralChoice(root, 10305)
	}
	if sub409F40Native(0x2000) != 0 {
		markServerGeneralChoice(root, 10306)
	}
	if serverNetworkMode != 1 {
		return 0
	}
	conn := Get_nox_server_connectionType_3596()
	if conn < 1 || conn > 4 {
		return 0
	}
	kind, rate := root.ChildByID(10316), root.ChildByID(10312)
	if kind == nil || rate == nil {
		return 0
	}
	label := serverConnectionLabelWide(uintptr(173536 + 4*conn))
	if label == nil {
		return 0
	}
	g := GetClient().Cli().GUI
	if g.OwnsWindow(kind) {
		kind.Func94(gui.AsWindowPointerEvent(16385, unsafe.Pointer(label), ^uintptr(0)))
	}
	if g.OwnsWindow(rate) {
		if result := rate.Func94(gui.AsWindowEvent(16394, uintptr(int64(4-headSettingsRate409470())), 0)); result != nil {
			return int32(result.EventRespC())
		}
	}
	return 0
}

func Sub_4AD840() { refreshServerGeneral4AD840() }

func openServerGeneral(parent *gui.Window) *gui.Window {
	language := int32(GetServer().S().Strings().Lang())
	render := GetClient().R2()
	if render.FontHeight(render.GetFonts().AsFont(nil)) > 10 {
		language = 2
	}
	if serverGeneralWindow != nil {
		return nil
	}
	table := int32(173556)
	if serverNetworkMode == 1 {
		table = 173596
	}
	resource := (*byte)(*memmap.PtrPtr(0x587000, uintptr(table+4*language)))
	if resource == nil {
		return nil
	}
	root := Nox_new_window_from_file(alloc.GoString(resource), serverGeneralEvent)
	serverGeneralWindow = root
	if root == nil {
		return nil
	}
	if serverGeneralProcC != nil {
		root.SetFunc94C(serverGeneralProcC)
	}
	root.AddCleanup(func() {
		if serverGeneralWindow == root {
			serverGeneralWindow = nil
		}
	})
	root.SetParent(parent)
	if serverGeneralDrawC != nil {
		root.SetDrawC(serverGeneralDrawC)
	} else {
		root.SetDraw(drawServerGeneral)
	}
	if noxflags.HasGame(noxflags.GameModeCTF | noxflags.GameModeElimination) {
		root.ChildByID(10306).SetEnabled(false)
	}
	refreshServerGeneral4AD840()
	if serverNetworkMode == 1 {
		sizeServerGeneralConnectionList()
		if owner := root.ChildByID(10310); owner != nil {
			owner.DrawData().Window = root
			if serverGeneralProcC != nil {
				owner.SetFunc94C(serverGeneralProcC)
			} else {
				owner.SetFunc94(serverGeneralEvent)
			}
		}
		if list := root.ChildByID(10317); list != nil {
			for offset := uintptr(173540); offset < 173556; offset += 4 {
				if text := serverConnectionLabelWide(offset); text != nil {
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

func sizeServerGeneralConnectionList() int32 {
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
	list.SizeVal.Y = int(4*(int32(render.FontHeight(font))+1) + 2)
	list.EndPos.Y = list.Off.Y + list.SizeVal.Y
	var widest int32
	for offset := uintptr(173540); offset < 173556; offset += 4 {
		if text := serverConnectionLabelWide(offset); text != nil {
			size := render.GetStringSizeWrapped(font, alloc.GoString16(text), 0)
			widest = max(widest, int32(size.X))
		}
	}
	list.SizeVal.X = max(button.SizeVal.X, int(widest)+7)
	list.Off.X = list.EndPos.X - list.SizeVal.X
	return int32(button.SizeVal.X)
}

func drawServerGeneral(_ *gui.Window, _ *gui.WindowData) int {
	if serverNetworkMode == 1 && serverGeneralWindow != nil {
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
		headSettingsRateUpdate409470(4 - int32(arg))
		return 0
	}
	sender := AsWindowP(pointer)
	if event == 16391 && sender != nil {
		Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		switch sender.ID() {
		case 10301:
			headSettingsSetRespawn409470(int32(bool2int(Nox_server_doPlayersAutoRespawn_40A5F0() == 0)))
		case 10302:
			legacyWords.nox_server_sendMotd_108752 ^= 1
		case 10304:
			setMapCycleEnabled(int32(bool2int(Sub_4D0D70() == 0)))
		case 10305:
			sub409EF0Native(2)
		case 10306:
			sub409EF0Native(0x2000)
			if sub409F40Native(0x2000) == 0 {
				GetServer().S().Sub_4D7EA0()
			}
		case 10316:
			if list := serverOptionChild(serverGeneralWindow, 10317); list != nil {
				list.SetHidden(false)
				list.ShowModal()
				list.Capture(true)
			}
		case 10319:
			openServerPerformance()
		}
		return 0
	}
	if event != 16400 || sender == nil || serverGeneralWindow == nil || sender.ID() != 10317 {
		return 0
	}
	data := (*gui.ScrollListBoxData)(sender.WidgetData)
	selected := int32(serverOptionEvent(sender, 16404, 0, 0))
	if data == nil || selected < 0 || selected >= int32(data.Field_11_0) {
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
	Set_nox_server_connectionType_3596(int(selected + 1))
	headSettingsRateUpdate409470(sub40A710Native(selected + 1))
	serverOptionEvent(rate, 16394, uintptr(4-headSettingsRate409470()), 0)
	sender.SetHidden(true)
	sender.Capture(false)
	return 0
}
