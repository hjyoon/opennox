package legacy

import (
	"image"
	"math"
	"slices"
	"strconv"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	inventoryImageFirstTray     = 2
	inventoryImageSpecialTray   = 5
	inventoryImageIdentifyLit   = 6
	inventoryImageMapLit        = 7
	inventoryImageEquipRing     = 14
	inventoryImageQuickItemRing = 15
	inventoryImageFist          = 23
)

var inventoryFont unsafe.Pointer

func InventoryDrawTrayClipped(pos image.Point) bool {
	x, y := int32(pos.X), int32(pos.Y)
	saveRenderClip49F7F0()
	clipped := applyCurrentDrawClip(x, y, 260, 150) != 0
	if clipped {
		drawInventoryTray(x, y)
	}
	restoreRenderClip49F860()
	return clipped
}

func InventoryDrawWeapon(alternate bool) bool {
	if alternate {
		win := inventoryWindowOwner.weapon
		return win != nil && drawInventoryAlternateWeapon(win) != 0
	}
	win := clientTubeMeters[4].win
	return win != nil && drawInventoryCurrentWeapon(win) != 0
}

func drawInventoryImage(render Render2, index int, x, y int32) {
	img := render.GetBag().AsImage(inventoryImageHandles[index])
	render.DrawImageAt(img, image.Pt(int(x), int(y)))
}

func drawInventoryCurrentWeapon(win *gui.Window) int {
	if win == nil || win.Parent() == nil {
		return 1
	}
	at := win.Parent().GlobalPos()
	x, y := int32(at.X), int32(at.Y)
	if item := inventoryEquippedWeaponDrawable(); item != nil {
		item.PosVec = image.Pt(int(x+51), int(y+81))
		if item.DrawFuncPtr != nil {
			item.CallDrawUnchecked(inventoryViewportNative())
		}
	} else if legacyWords.dword_5d4594_1062496 == 0 && inventorySwitchingWeapon == nil {
		drawInventoryImage(GetClient().R2(), inventoryImageFist, x+21, y+50)
	}
	return 1
}

func drawInventoryAlternateWeapon(win *gui.Window) int {
	if inventoryOwner.mode == 5 {
		return 1
	}
	pos, size := win.GlobalPos(), win.Size()
	x, y, w, h := int32(pos.X), int32(pos.Y), int32(size.X), int32(size.Y)
	if y+h <= 0 {
		return 1
	}
	render := GetClient().R2()
	render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
	if cell := savedAlternateWeaponCell(); cell != nil && cell.drawable != nil {
		item := cell.drawable
		item.PosVec = image.Pt(int(x+w/2), int(y+h/2))
		if item.DrawFuncPtr != nil {
			item.CallDrawUnchecked(inventoryViewportNative())
		}
	}
	key := GetClient().GetCtrlEvent().Sub_42E8E0_go(keybind.Event(35), 1)
	render.DrawString(render.GetFonts().AsFont(inventoryFont), key, image.Pt(int(x+22), int(y+41)))
	return 1
}

func drawInventoryTray(x, y int32) int32 {
	render := GetClient().R2()
	drawInventoryImage(render, inventoryImageSpecialTray, x, y)
	gold := strconv.Itoa(int(int32(clientUIWords.player_gold)))
	render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.yellow))
	font := render.GetFonts().AsFont(inventoryFont)
	width := int32(render.GetStringSizeWrapped(font, gold, 0).X)
	render.DrawString(font, gold, image.Pt(int(x-width+43), int(y+36)))
	if inventoryOwner.mode == 5 {
		drawInventoryImage(render, inventoryImageIdentifyLit, x, y+50)
	}
	if Sub_473670() != 0 {
		drawInventoryImage(render, inventoryImageMapLit, x, y+100)
	}
	handCodes := inventoryWarriorHandCodes()
	for row := range inventoryRows {
		rowY := y - int32(legacyWords.dword_5d4594_1062512) + 50*int32(row)
		if rowY <= y-50 {
			continue
		}
		if rowY > y+150 {
			break
		}
		drawInventoryImage(render, inventoryImageFirstTray+row%3, x+60, rowY)
		for column := range inventoryColumns {
			cell := saveInventoryCell(row, column)
			if cell.count != 0 && cell.drawable != nil {
				drawInventoryTrayCell(render, cell, x+60+50*int32(column), rowY, handCodes)
			}
		}
	}
	return y + 150
}

// Use the equipment reports that also drive the player doll. The net codes
// distinguish the items in the warrior's hands from identical items in the tray.
func inventoryWarriorHandCodes() [2]uint32 {
	pl := Get_dword_8531A0_2576()
	if pl == nil || pl.PlayerClass() != player.Warrior {
		return [2]uint32{}
	}
	shield := inventoryEquippedShieldDrawable()
	if shield == nil {
		return [2]uint32{}
	}
	weapon := inventoryEquippedWeaponDrawable()
	if weapon == nil || !weapon.Class().HasAny(equipmentWeaponClasses) || clientInventoryAmmo(weapon.TypeIDVal)&shieldConflictingWeaponMask != 0 {
		return [2]uint32{}
	}
	return [2]uint32{weapon.NetCode32, shield.NetCode32}
}

func inventoryEquippedRing(codes []uint32, handCodes [2]uint32) int {
	if handCodes[0] != 0 && handCodes[1] != 0 && (slices.Contains(codes, handCodes[0]) || slices.Contains(codes, handCodes[1])) {
		return inventoryImageQuickItemRing
	}
	return inventoryImageEquipRing
}

func drawInventoryTrayCell(render Render2, cell *inventoryCell, x, y int32, handCodes [2]uint32) {
	drawable := cell.drawable
	data := render.Data()
	data.SetAlphaEnabled(true)
	data.SetAlpha(0x40)
	durability, maximum := float64(drawable.Field_73_1), float64(drawable.Field_73_2)
	color := uint32(0x80000000)
	if durability < maximum*memmap.Float64(0x581450, 9608) {
		color = memmap.Uint32(0x85B3FC, 940)
	} else if durability < maximum*math.Float64frombits(uint64(legacyWords.qword_581450_9544)) {
		color = clientRenderColors.yellow
	}
	if color != 0x80000000 {
		data.SetColor2(noxcolor.RGBA5551(color))
		render.DrawRectFilledOpaque(int(x), int(y), 50, 50, data.Color2())
	}
	data.SetAlpha(0x80)
	switch {
	case cell.field132 != 0:
		ring := inventoryEquippedRing(cell.codes[:cell.count], handCodes)
		drawInventoryImage(render, ring, x, y)
	case cell.alternate != 0:
		drawInventoryImage(render, inventoryImageQuickItemRing, x, y)
	case cell.codes[0] == clientItemStorageNative.equippedItemCode:
		if alt := savedAlternateWeaponCell(); alt != nil && alt.drawable != nil &&
			alt.drawable.ObjClass&0x1000000 != 0 && alt.drawable.ObjSubClass&0xc != 0 {
			drawInventoryImage(render, inventoryImageQuickItemRing, x, y)
		}
	}
	data.SetAlphaEnabled(false)
	drawable.PosVec = image.Pt(int(x+25), int(y+25))
	if drawable.DrawFuncPtr != nil {
		drawable.CallDrawUnchecked(inventoryViewportNative())
	}
	item := (*client.DrawableUnionItem)(unsafe.Pointer(&drawable.Union))
	if inventoryOwner.mode == 6 {
		depletedAmmo := drawable.ObjClass&0x1000 != 0 && item.Field_112_2 != 0 && item.Field_112_0 < item.Field_112_2
		if (drawable.Field_73_1 == drawable.Field_73_2 || drawable.Field_73_2 == 0) && !depletedAmmo {
			render.DrawRectFilledAlpha(int(x), int(y), 50, 50)
		}
	}
	font := render.GetFonts().AsFont(inventoryFont)
	if cell.count > 1 {
		data.SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
		render.DrawString(font, strconv.Itoa(int(cell.count)), image.Pt(int(x+6), int(y+6)))
	}
	if drawable.ObjClass&0x13001000 != 0 && item.Field_112_0 >= 0 {
		text := strconv.Itoa(int(item.Field_112_0))
		data.SetTextColor(noxcolor.RGBA5551(clientRenderColors.blue))
		width := int32(render.GetStringSizeWrapped(font, text, 0).X)
		render.DrawString(font, text, image.Pt(int(x-width+44), int(y+6)))
	}
}
