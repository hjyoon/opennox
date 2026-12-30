package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	inventoryImageInventory       = 18
	inventoryImageInventoryLit    = 19
	inventoryImageDollLit         = 20
	inventoryGridScrollMax_46633E = 850
)

func inventoryPanelSlider(win *gui.Window) *gui.SliderData {
	if win == nil {
		return nil
	}
	return (*gui.SliderData)(win.WidgetData)
}

func handleInventoryPanelControl_466220(event int, control *gui.Window, value uintptr) uintptr {
	switch event {
	case gui.EventSliderChanged:
		if slider := inventoryPanelSlider(inventoryWindowOwner.slider); slider != nil {
			legacyWords.inventoryPanelScrollY_6D7C04 = legacyUint32(slider.Max - uint32(value))
		}
	case gui.EventControlActivated:
		id := control.ID()
		switch id {
		case 9102, 9103:
			scroll := inventoryWindowOwner.slider
			slider := inventoryPanelSlider(scroll)
			if slider == nil {
				return 0
			}
			value := int32(legacyWords.inventoryPanelScrollY_6D7C04)
			if id == 9102 {
				value = max(0, value-25) / 50 * 50
			} else {
				value += 50
				// GAME.EXE 004662D3 stores the next position before reading the maximum.
				legacyWords.inventoryPanelScrollY_6D7C04 = legacyUint32(value)
				maximum := int32(slider.Max)
				if value <= maximum {
					value -= value % 50
				} else {
					value = maximum
				}
			}
			legacyWords.inventoryPanelScrollY_6D7C04 = legacyUint32(value)
			syncInventoryPanelScroll(scroll)
			Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		case 9105:
			height := inventoryJournalScrollLimit()
			if inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode {
				return 0
			}
			*memmap.PtrUint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) = 1
			legacyWords.inventorySavedGridScrollY_6D7C08 = legacyWords.inventoryPanelScrollY_6D7C04
			legacyWords.inventoryPanelScrollY_6D7C04 = legacyWords.inventorySavedJournalScrollY_6D7C0C
			changeInventoryScrollRange(height)
			setInventoryPanelButton(inventoryWindowOwner.journal, inventoryImageHandles[inventoryImageInventory], inventoryImageHandles[inventoryImageInventoryLit], 9106)
		case 9106:
			*memmap.PtrUint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) = 0
			legacyWords.inventorySavedJournalScrollY_6D7C0C = legacyWords.inventoryPanelScrollY_6D7C04
			legacyWords.inventoryPanelScrollY_6D7C04 = legacyWords.inventorySavedGridScrollY_6D7C08
			changeInventoryScrollRange(inventoryGridScrollMax_46633E)
			setInventoryJournalButton_466384()
		case 9107:
			if inventoryOwner.interactionMode_6D4A9C != inventoryIdentifyMode {
				*memmap.PtrUint8(0x5D4594, inventoryStatsPanelOffset_6D4AA2) = 1
				setInventoryPanelButton(inventoryWindowOwner.stats, nil, inventoryImageHandles[inventoryImageDollLit], 9108)
				inventoryWindowOwner.weapon.Hide()
			}
		case 9108:
			if inventoryOwner.interactionMode_6D4A9C != inventoryIdentifyMode {
				showInventoryDoll_4664CE()
			}
		case 9111:
			CloseInventoryTray_467C10()
		}
	}
	return 0
}

func journalContentHeight_469FA0() int32 {
	return memmap.Int32(0x5D4594, journalContentHeightOffset_6D8524)
}

func inventoryJournalScrollLimit() int32 {
	return max(0, journalContentHeight_469FA0()-clientJournalHeight)
}

func refreshInventoryJournalScroll() {
	limit := inventoryJournalScrollLimit()
	saved := int32(legacyWords.inventorySavedJournalScrollY_6D7C0C)
	legacyWords.inventorySavedJournalScrollY_6D7C0C = legacyUint32(min(max(0, saved), limit))
	if memmap.Uint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) == 1 {
		current := int32(legacyWords.inventoryPanelScrollY_6D7C04)
		legacyWords.inventoryPanelScrollY_6D7C04 = legacyUint32(min(max(0, current), limit))
		changeInventoryScrollRange(limit)
	}
}

func changeInventoryScrollRange(maximum int32) {
	win := inventoryWindowOwner.slider
	if inventoryPanelSlider(win) == nil {
		return
	}
	win.DispatchWindowMessage(gui.AsWindowEvent(gui.EventSliderSetRange, 0, uintptr(uint32(maximum))))
	// GAME.EXE 00466363 reloads the active slider and its widget data after dispatch.
	syncInventoryPanelScroll(inventoryWindowOwner.slider)
}

func syncInventoryPanelScroll(win *gui.Window) {
	if slider := inventoryPanelSlider(win); slider != nil {
		value := slider.Max - uint32(legacyWords.inventoryPanelScrollY_6D7C04)
		win.DispatchWindowMessage(gui.AsWindowEvent(gui.EventSliderSetValue, uintptr(value), 0))
	}
}

func setInventoryPanelButton(win *gui.Window, image, selected noxrender.ImageHandle, id int32) {
	windowFieldImage(win, unsafe.Pointer(image), 1)
	windowFieldImage(win, unsafe.Pointer(selected), 3)
	win.SetID(uint(id))
}

func setInventoryJournalButton_466384() {
	setInventoryPanelButton(inventoryWindowOwner.journal, nil, inventoryImageHandles[inventoryImageJournalLit], 9105)
}

func showInventoryDoll_4664CE() int32 {
	*memmap.PtrUint8(0x5D4594, inventoryStatsPanelOffset_6D4AA2) = 0
	setInventoryPanelButton(inventoryWindowOwner.stats, inventoryImageHandles[inventoryImageStats], inventoryImageHandles[inventoryImageStatsLit], 9107)
	weapon := inventoryWindowOwner.weapon
	if weapon == nil {
		return -2
	}
	weapon.Show()
	return 0
}

func advanceInventoryTraySlide_46370E() {
	state := memmap.PtrUint8(0x5D4594, inventoryAnimationStateOffset_6D4AA0)
	offset := int32(legacyWords.inventoryTrayOffsetY_5A83F8)
	switch *state {
	case 1:
		offset += 64
		if offset > 0 {
			offset = 0
			*state = 2
		}
		legacyWords.inventoryTrayOffsetY_5A83F8 = legacyUint32(offset)
	case 3:
		offset -= 32
		if offset > -225 {
			legacyWords.inventoryTrayOffsetY_5A83F8 = legacyUint32(offset)
			return
		}
		legacyWords.inventoryTrayOffsetY_5A83F8 = ^legacyUint32(224)
		*state = 0
		journal := memmap.PtrUint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1)
		switch *journal {
		case 0:
			legacyWords.inventorySavedGridScrollY_6D7C08 = legacyWords.inventoryPanelScrollY_6D7C04
		case 1:
			legacyWords.inventorySavedJournalScrollY_6D7C0C = legacyWords.inventoryPanelScrollY_6D7C04
		}
		*journal = 0
		legacyWords.inventoryPanelScrollY_6D7C04 = legacyWords.inventorySavedGridScrollY_6D7C08
		changeInventoryScrollRange(inventoryGridScrollMax_46633E)
		setInventoryJournalButton_466384()
		showInventoryDoll_4664CE()
	}
}
