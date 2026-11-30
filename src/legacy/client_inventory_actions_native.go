package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guiinv.h"
#include "client__gui__window.h"

*/
import "C"

import (
	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_client_invAlterWeapon_4672C0
func nox_client_invAlterWeapon_4672C0() { Nox_client_invAlterWeapon_4672C0() }

//export sub_467980
func sub_467980() C.int {
	for row := range inventoryRows {
		for column := range inventoryColumns {
			cell := inventoryGridCell(row, column)
			if cell.field_0 != nil {
				nox_xxx_spriteDelete_45A4B0(cell.field_0)
				cell.field_0 = nil
			}
			cell.field_140 = 0
			cell.field_132 = 0
			cell.field_136 = 0
		}
	}
	nox_client_inventory_set_dragged(nil)
	legacyWords.dword_5d4594_1049856 = 0
	sub_462740()
	inventoryState.mode = 0
	nox_xxx_clientSetAltWeapon_461550(nil)
	clientItemStorage.equipped_item_code = 0
	clear(inventoryStateNativeHeads()[:])
	inventorySwitchingWeapon = nil
	legacyWords.dword_5d4594_1062496 = 0
	*memmap.PtrUint8(0x5D4594, 1062536) = 0
	*memmap.PtrUint32(0x5D4594, 1062540) = 0
	*memmap.PtrUint32(0x5D4594, 1062544) = 0
	*memmap.PtrUint32(0x5D4594, 1062548) = 0
	clientUIWords.player_gold = 0
	sub_472310()
	legacyWords.dword_587000_136184 = ^C.uint32_t(224) // -225, the closed tray offset.
	*memmap.PtrUint8(0x5D4594, 1049868) = 0
	*memmap.PtrUint8(0x5D4594, 1049869) = 0
	legacyWords.dword_5d4594_1062516 = 0
	legacyWords.dword_5d4594_1062520 = 0
	legacyWords.dword_5d4594_1062512 = 0

	scroll := inventoryWindows.slider
	if slider := game3Slider(scroll); slider != nil {
		file := internCStr("client_inventory_actions_native.go")
		nox_window_call_field_94_fnc(scroll, 16395, 0, 850, file, 0)
		nox_window_call_field_94_fnc(scroll, 16394, uintptr(uint32(slider.Max)-uint32(legacyWords.dword_5d4594_1062512)), 0, file, 0)
	}
	journal := inventoryWindows.journal
	nox_xxx_wndSetIcon_46AE60(journal, nil)
	sub_46AEC0(journal, inventoryImages[C.NOX_INV_IMG_JOURNAL_LIT])
	nox_xxx_wndSetID_46B080(journal, 9105)
	*memmap.PtrUint8(0x5D4594, 1049870) = 0
	stats := inventoryWindows.stats
	nox_xxx_wndSetIcon_46AE60(stats, inventoryImages[C.NOX_INV_IMG_STATS])
	sub_46AEC0(stats, inventoryImages[C.NOX_INV_IMG_STATS_LIT])
	nox_xxx_wndSetID_46B080(stats, 9107)
	return C.int(nox_window_set_hidden(inventoryWindows.weapon, 0))
}

//export sub_467CD0
func sub_467CD0() C.int {
	return C.int(bool2int(cancelInventoryDrag()))
}
