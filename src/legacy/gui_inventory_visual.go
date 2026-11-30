package legacy

/*
#include "GAME2_1.h"
#include "GAME2_3.h"
*/
import "C"

import (
	"image"
)

func InventoryDrawTrayClipped(pos image.Point) bool {
	x, y := C.int(pos.X), C.int(pos.Y)
	nox_xxx_wndDraw_49F7F0()
	clipped := currentDrawClipRect(x, y, 260, 150) != 0
	if clipped {
		nox_xxx_guiDrawInventoryTray_4643B0(x, y)
	}
	sub_49F860()
	return clipped
}

func inventoryWeaponWindow(alternate bool) *nox_window {
	if alternate {
		return inventoryWindows.weapon
	}
	return clientMeterRecords[4].win
}

func InventoryDrawWeapon(alternate bool) bool {
	win := inventoryWeaponWindow(alternate)
	if win == nil {
		return false
	}
	if alternate {
		return sub_4625D0(win, &win.draw_data) != 0
	}
	return sub_465D50_draw(win) != 0
}
