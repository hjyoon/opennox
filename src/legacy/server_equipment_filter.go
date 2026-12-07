package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const serverObjectFilterStrings = `C:\NoxPost\src\client\Gui\ServOpts\objlst.c`

var serverObjectFilterProcC, serverObjectFilterDrawC unsafe.Pointer

func openServerObjectFilters(parent *gui.Window, classMask int32) *gui.Window {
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
		root.SetDraw(drawServerFilter)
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
	ownedServerWindowEvent(list, 16399, 0, 0)
	var title [66]uint16
	domain, mask, count := titleWeapon415960, uint32(0), 0
	switch classMask {
	case 0x1000000:
		legacyWords.serverEquipmentFilterArmorSelected_6D3968 = 0
		copyLegacyWide(&title[0], loadLocalizedString("Weapons", serverObjectFilterStrings))
		mask, count = 4, 25
	case 0x2000000:
		legacyWords.serverEquipmentFilterArmorSelected_6D3968 = 1
		copyLegacyWide(&title[0], loadLocalizedString("servopts.wnd:Armor", serverObjectFilterStrings))
		domain, mask, count = titleArmor415960, 1, 26
	}
	var rows uint32
	for range count {
		if name := titleFromMask415960(domain, mask); name != nil {
			ownedServerWindowText(list, 16397, name, ^uintptr(0))
			rows++
		}
		mask *= 2
	}
	ownedServerWindowText(list, gui.EventStaticTextSetText, unsafe.Pointer(&title[0]), 0)
	ownedServerWindowText(list, gui.EventListSetScrollUpButton, root.ChildByID(1513).C(), 0)
	ownedServerWindowText(list, gui.EventListSetScrollDownButton, root.ChildByID(1514).C(), 0)
	*memmap.PtrUint32(0x5D4594, serverEquipmentFilterRowCountsOffset_6D3974+4*uintptr(legacyWords.serverEquipmentFilterArmorSelected_6D3968)) = rows
	refreshServerObjectFilter453750()
	if !noxflags.HasGame(noxflags.GameHost) || noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) {
		enableServerOptionRange(root, 1515, 1533, false)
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

func drawServerFilter(win *gui.Window, draw *gui.WindowData) int {
	if win == nil || draw == nil {
		return 0
	}
	return drawServerTabBackground(win, draw, true)
}

func serverObjectFilterEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if code := event.EventCode(); code == 0x4000 || code == 16391 {
		first, _ := event.EventArgsC()
		handleServerObjectFilter(code, AsWindowP(alloc.PointerFromNativeWord(first)))
	}
	return gui.RawEventResp(0)
}

func handleServerObjectFilter(event int, control *gui.Window) {
	root, list := serverWindows.objectFilter, serverWindows.objectList
	if root == nil || list == nil || control == nil {
		return
	}
	id := control.ID()
	if event == 0x4000 {
		if control == root.ChildByID(1513) || control == root.ChildByID(1514) {
			ownedServerWindowText(list, 0x4000, control.C(), 0)
			refreshServerObjectFilter453750()
		}
		return
	}
	if event != 16391 {
		return
	}
	switch id {
	case 1513, 1514:
		ownedServerWindowText(list, 0x4000, control.C(), 0)
		refreshServerObjectFilter453750()
		return
	case 1515, 1516:
		offset := uintptr(serverWeaponFilterMaskOffset_6D3960)
		if legacyWords.serverEquipmentFilterArmorSelected_6D3968 != 0 {
			offset = serverArmorFilterMaskOffset_6D3964
		}
		*memmap.PtrUint32(0x5D4594, offset) = 0
		if id == 1515 {
			*memmap.PtrUint32(0x5D4594, offset) = 0xffffffff
		}
		refreshServerObjectFilter453750()
		SetServerOptionsDirty_459D50(1)
	default:
		if id >= 1520 && id <= 1533 {
			toggleServerObjectFilter(list, control, int(id-1520))
		}
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
}

func toggleServerObjectFilter(list, control *gui.Window, row int) {
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	index := g2ServerFirstVisible(data) + row
	if data == nil || data.Items == nil || index < 0 || index >= int(data.ItemCount) {
		return
	}
	text := &g2ServerItems(data)[index].Text[0]
	if *text == 0 {
		return
	}
	armor := legacyWords.serverEquipmentFilterArmorSelected_6D3968 != 0
	domain := titleWeapon415960
	if armor {
		domain = titleArmor415960
	}
	flag := int32(titleToMask415960(domain, unsafe.Pointer(text)))
	if flag == 0 {
		return
	}
	enabled := control.DrawData().StateFlags&4 == 0
	if armor {
		mask := memmap.PtrUint32(0x5D4594, serverArmorFilterMaskOffset_6D3964)
		if enabled {
			*mask |= uint32(flag)
		} else {
			*mask &^= uint32(flag)
		}
	} else {
		offset := uintptr(serverWeaponFilterMaskOffset_6D3960)
		for flag > 255 {
			flag >>= 8
			offset++
		}
		mask := memmap.PtrUint8(0x5D4594, offset)
		if enabled {
			*mask |= byte(flag)
		} else {
			*mask &^= byte(flag)
		}
	}
	SetServerOptionsDirty_459D50(1)
}
