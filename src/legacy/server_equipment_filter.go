package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const serverObjectFilterStrings = `C:\NoxPost\src\client\Gui\ServOpts\objlst.c`

var serverObjectFilterProcC, serverObjectFilterDrawC unsafe.Pointer

func openServerObjectFilters_4530C0(parent *gui.Window, classMask int32) *gui.Window {
	initializer := serverObjectFilterEvent
	if serverObjectFilterProcC != nil {
		initializer = gui.WrapFuncC(serverObjectFilterProcC)
	}
	root := Nox_new_window_from_file("objlst.wnd", initializer)
	serverWindows.objectFilter = root
	if root == nil {
		return nil
	}
	if serverObjectFilterProcC != nil {
		root.SetMessageProcC(serverObjectFilterProcC)
	}
	root.AddCleanup(func() {
		if serverWindows.objectFilter == root {
			serverWindows.objectFilter, serverWindows.objectList = nil, nil
		}
	})
	if serverObjectFilterDrawC != nil {
		root.SetDrawC(serverObjectFilterDrawC)
	} else {
		root.SetDraw(drawServerTabBackground)
	}
	root.SetParent(parent)
	root.DrawData().Window = parent
	if parent == nil {
		root.DrawData().Window = root
	}
	list := root.ChildByID(1510)
	serverWindows.objectList = list
	if list == nil {
		destroyClientWindow(root)
		serverWindows.objectFilter, serverWindows.objectList = nil, nil
		return nil
	}
	layoutServerObjectFilters()
	ownedServerWindowEvent(list, gui.EventListClear, 0, 0)
	var title *uint16
	domain, mask, count := titleWeapon415960, uint32(0), 0
	switch classMask {
	case 0x1000000:
		legacyWords.serverEquipmentFilterArmorSelected_6D3968 = 0
		title = loadOriginalLocalizedString_40F1D0("Weapons", serverObjectFilterStrings)
		mask, count = 4, 25
	case 0x2000000:
		legacyWords.serverEquipmentFilterArmorSelected_6D3968 = 1
		title = loadOriginalLocalizedString_40F1D0("servopts.wnd:Armor", serverObjectFilterStrings)
		domain, mask, count = titleArmor415960, 1, 26
	default:
		title = alloc.InternCString16("")
	}
	var rows uint32
	for range count {
		if name := titleFromMask415960(domain, mask); name != nil {
			ownedServerWindowText(serverWindows.objectList, gui.EventListAddText, name, ^uintptr(0))
			rows++
		}
		mask *= 2
	}
	ownedServerWindowText(serverWindows.objectList, gui.EventStaticTextSetText, unsafe.Pointer(title), 0)
	up := serverOptionChild(serverWindows.objectFilter, 1513)
	ownedServerWindowText(serverWindows.objectList, gui.EventListSetScrollUpButton, up.C(), 0)
	// GAME.EXE 00453254 reloads the panel after wiring the up button.
	down := serverOptionChild(serverWindows.objectFilter, 1514)
	ownedServerWindowText(serverWindows.objectList, gui.EventListSetScrollDownButton, down.C(), 0)
	*memmap.PtrUint32(0x5D4594, serverEquipmentFilterRowCountsOffset_6D3974+4*uintptr(legacyWords.serverEquipmentFilterArmorSelected_6D3968)) = rows
	refreshServerObjectFilter453750()
	if !noxflags.HasGame(noxflags.GameHost) || noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) {
		enableServerOptionRange(serverWindows.objectFilter, 1515, 1533, false)
	}
	return serverWindows.objectFilter
}

func layoutServerObjectFilters() *gui.Window {
	list, root := serverWindows.objectList, serverWindows.objectFilter
	if list == nil || root == nil {
		return nil
	}
	return layoutServerFilterLists(root, list, nil, 1520)
}

func layoutServerFilterLists(root, list, second *gui.Window, firstID uint) *gui.Window {
	render := GetClient().R2()
	h := int32(render.FontHeight(render.GetFonts().AsFont(list.DrawData().FontC()))) + 1
	list.SetSize(image.Pt(int(int32(list.SizeVal.X)), int(15*h+2)))
	if second != nil {
		second.SetSize(image.Pt(int(int32(second.SizeVal.X)), int(15*h+2)))
	}
	y := list.Off.Y + int(h) + 2
	var last *gui.Window
	for id := firstID; id < firstID+14; id++ {
		last = root.ChildByID(id)
		if last != nil {
			last.Off.Y = y
		}
		y += int(h)
	}
	return last
}

func serverObjectFilterEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if code := event.EventCode(); code == gui.EventControlHeld || code == gui.EventControlActivated {
		first, _ := event.EventArgsC()
		handleServerObjectFilter_4533D0(code, AsWindowP(alloc.PointerFromNativeWord(first)))
	}
	return gui.RawEventResp(0)
}

func handleServerObjectFilter_4533D0(event int, control *gui.Window) {
	root, list := serverWindows.objectFilter, serverWindows.objectList
	if root == nil || list == nil || control == nil {
		return
	}
	id := control.ID()
	if event == gui.EventControlHeld {
		if control == root.ChildByID(1513) || control == root.ChildByID(1514) {
			ownedServerWindowText(list, gui.EventControlHeld, control.C(), 0)
			refreshServerObjectFilter453750()
		}
		return
	}
	if event != gui.EventControlActivated {
		return
	}
	switch id {
	case 1513, 1514:
		ownedServerWindowText(list, gui.EventControlHeld, control.C(), 0)
		refreshServerObjectFilter453750()
		return
	case 1515, 1516:
		var mask uint32
		if id == 1515 {
			mask = 0xffffffff
		}
		if legacyWords.serverEquipmentFilterArmorSelected_6D3968 != 0 {
			*serverArmorFilterMask_6D3964() = mask
		} else {
			*serverWeaponFilterMask_6D3960() = server.WeaponAllowanceMaskFromWord(mask)
		}
		refreshServerObjectFilter453750()
		SetServerOptionsDirty_459D50(1)
	default:
		if id >= 1520 && id <= 1533 {
			toggleServerObjectFilter_453476(list, control, int(id-1520))
		}
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
}

func toggleServerObjectFilter_453476(list, control *gui.Window, row int) {
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	index := g2ServerFirstVisible(data) + row
	if data == nil || data.Items == nil || index < 0 || index >= int(data.ItemCount) {
		return
	}
	text := serverOptionListRow(serverWindows.objectList, uintptr(index))
	if text == nil {
		return
	}
	domain := titleWeapon415960
	if legacyWords.serverEquipmentFilterArmorSelected_6D3968 != 0 {
		domain = titleArmor415960
	}
	flag := titleToMask415960(domain, unsafe.Pointer(text))
	enabled := control.DrawData().StateFlags&4 == 0
	// GAME.EXE 004534C2 reads the equipment kind again after the title lookup.
	if legacyWords.serverEquipmentFilterArmorSelected_6D3968 != 0 {
		mask := serverArmorFilterMask_6D3964()
		if enabled {
			*mask |= flag
		} else {
			*mask &^= flag
		}
	} else {
		serverWeaponFilterMask_6D3960().SetAllowed(flag, enabled)
	}
	SetServerOptionsDirty_459D50(1)
}
