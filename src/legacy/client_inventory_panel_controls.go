package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	inventoryImageInventory    = 18
	inventoryImageInventoryLit = 19
	inventoryImageDollLit      = 20
)

func inventoryPanelSlider(win *gui.Window) *gui.SliderData {
	if win == nil {
		return nil
	}
	return (*gui.SliderData)(win.WidgetData)
}

func handleInventoryPanelControl(event int, control *gui.Window, value uintptr) uintptr {
	scroll := inventoryWindowOwner.slider
	switch event {
	case 16393:
		if slider := inventoryPanelSlider(scroll); slider != nil {
			legacyWords.dword_5d4594_1062512 = legacyUint32(uintptr(slider.Max) - value)
		}
	case 16391:
		id := control.ID()
		switch id {
		case 9102, 9103:
			slider := inventoryPanelSlider(scroll)
			if slider == nil {
				return 0
			}
			value := int32(legacyWords.dword_5d4594_1062512)
			if id == 9102 {
				value = max(0, value-25) / 50 * 50
			} else {
				value += 50
				if value <= int32(slider.Max) {
					value -= value % 50
				} else {
					value = int32(slider.Max)
				}
			}
			legacyWords.dword_5d4594_1062512 = legacyUint32(value)
			syncInventoryPanelScroll(scroll, slider)
			Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		case 9105:
			height := max(0, memmap.Int32(0x5D4594, 1064848)-150)
			if inventoryOwner.mode == 5 {
				return 0
			}
			*memmap.PtrUint8(0x5D4594, 1049869) = 1
			legacyWords.dword_5d4594_1062516 = legacyWords.dword_5d4594_1062512
			legacyWords.dword_5d4594_1062512 = legacyWords.dword_5d4594_1062520
			changeInventoryScrollRange(scroll, uintptr(height))
			setInventoryPanelButton(inventoryWindowOwner.journal, inventoryImageHandles[inventoryImageInventory], inventoryImageHandles[inventoryImageInventoryLit], 9106)
		case 9106:
			*memmap.PtrUint8(0x5D4594, 1049869) = 0
			legacyWords.dword_5d4594_1062520 = legacyWords.dword_5d4594_1062512
			legacyWords.dword_5d4594_1062512 = legacyWords.dword_5d4594_1062516
			changeInventoryScrollRange(scroll, 850)
			setInventoryPanelButton(inventoryWindowOwner.journal, nil, inventoryImageHandles[inventoryImageJournalLit], 9105)
		case 9107:
			if inventoryOwner.mode != 5 {
				*memmap.PtrUint8(0x5D4594, 1049870) = 1
				setInventoryPanelButton(inventoryWindowOwner.stats, nil, inventoryImageHandles[inventoryImageDollLit], 9108)
				inventoryWindowOwner.weapon.Hide()
			}
		case 9108:
			if inventoryOwner.mode != 5 {
				*memmap.PtrUint8(0x5D4594, 1049870) = 0
				setInventoryPanelButton(inventoryWindowOwner.stats, inventoryImageHandles[inventoryImageStats], inventoryImageHandles[inventoryImageStatsLit], 9107)
				inventoryWindowOwner.weapon.Show()
			}
		case 9111:
			Sub_467C10()
		}
	}
	return 0
}

func changeInventoryScrollRange(win *gui.Window, height uintptr) {
	slider := inventoryPanelSlider(win)
	if slider == nil {
		return
	}
	win.Func94(gui.AsWindowEvent(16395, 0, height))
	syncInventoryPanelScroll(win, slider)
}

func syncInventoryPanelScroll(win *gui.Window, slider *gui.SliderData) {
	value := uint32(slider.Max) - uint32(legacyWords.dword_5d4594_1062512)
	win.Func94(gui.AsWindowEvent(16394, uintptr(value), 0))
}

func setInventoryPanelButton(win *gui.Window, image, selected noxrender.ImageHandle, id int32) {
	windowFieldImage(win, unsafe.Pointer(image), 1)
	windowFieldImage(win, unsafe.Pointer(selected), 3)
	win.SetID(uint(id))
}

func clientInventoryAdvanceAnimation() {
	state := memmap.PtrUint8(0x5D4594, 1049868)
	offset := int32(legacyWords.dword_587000_136184)
	switch *state {
	case 1:
		offset += 64
		if offset > 0 {
			offset = 0
			*state = 2
		}
		legacyWords.dword_587000_136184 = legacyUint32(offset)
	case 3:
		offset -= 32
		if offset > -225 {
			legacyWords.dword_587000_136184 = legacyUint32(offset)
			return
		}
		legacyWords.dword_587000_136184 = ^legacyUint32(224)
		*state = 0
		journal := memmap.PtrUint8(0x5D4594, 1049869)
		switch *journal {
		case 0:
			legacyWords.dword_5d4594_1062516 = legacyWords.dword_5d4594_1062512
		case 1:
			legacyWords.dword_5d4594_1062520 = legacyWords.dword_5d4594_1062512
		}
		*journal = 0
		legacyWords.dword_5d4594_1062512 = legacyWords.dword_5d4594_1062516
		changeInventoryScrollRange(inventoryWindowOwner.slider, 850)
		setInventoryPanelButton(inventoryWindowOwner.journal, nil, inventoryImageHandles[inventoryImageJournalLit], 9105)
		*memmap.PtrUint8(0x5D4594, 1049870) = 0
		setInventoryPanelButton(inventoryWindowOwner.stats, inventoryImageHandles[inventoryImageStats], inventoryImageHandles[inventoryImageStatsLit], 9107)
		inventoryWindowOwner.weapon.Show()
	}
}
