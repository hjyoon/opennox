package legacy

import (
	"image"
	"math"
	"slices"
	"strconv"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"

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

var inventorySmallFont_6D8068 unsafe.Pointer // GAME.EXE 00463893 reads this font for the stats panel.

func InventoryDrawTrayClipped(pos image.Point) bool {
	x, y := int32(pos.X), int32(pos.Y)
	saveRenderClip_49F7F0()
	clipped := applyCurrentRenderClip_49F6F0(x, y, 260, 150) != 0
	if clipped {
		drawInventoryTray(x, y)
	}
	restoreRenderClip_49F860()
	return clipped
}

func InventoryDrawWeapon(alternate bool) bool {
	if alternate {
		win := inventoryWindowOwner.weapon
		return win != nil && drawInventoryAlternateWeapon(win) != 0
	}
	win := clientTubeMeters[equippedWeaponTube].win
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
		item.WorldPosition = image.Pt(int(x+51), int(y+81))
		if item.DrawFuncPtr != nil {
			item.CallDrawUnchecked(inventoryViewportNative())
		}
	} else if legacyWords.pendingReturnWeaponCode_6D7BF4 == 0 && weaponAwaitingDequip_6D7BF0 == nil {
		drawInventoryImage(GetClient().R2(), inventoryImageFist, x+21, y+50)
	}
	return 1
}

func drawInventoryAlternateWeapon(win *gui.Window) int {
	if inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode {
		return 1
	}
	pos, size := win.GlobalPos(), win.Size()
	x, y, w, h := int32(pos.X), int32(pos.Y), int32(size.X), int32(size.Y)
	if y+h <= 0 {
		return 1
	}
	render := GetClient().R2()
	render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
	weapon, shield := inventoryAlternateWeaponDrawable(), InventoryAlternateShieldDrawable()
	if weapon != nil && shield != nil {
		drawInventoryAlternatePair(win, weapon, shield)
	} else {
		item := weapon
		if item == nil {
			item = shield
		}
		if item != nil {
			item.WorldPosition = image.Pt(int(x+w/2), int(y+h/2))
			if item.DrawFuncPtr != nil {
				item.CallDrawUnchecked(inventoryViewportNative())
			}
		}
	}
	key := GetClient().GetCtrlEvent().BindingTitle_42E8E0(keybind.Event(35), 1)
	render.DrawString(render.GetFonts().AsFont(inventorySmallFont_6D8068), key, image.Pt(int(x+22), int(y+41)))
	return 1
}

func drawInventoryTray(x, y int32) int32 {
	render := GetClient().R2()
	drawInventoryImage(render, inventoryImageSpecialTray, x, y)
	gold := strconv.Itoa(int(int32(clientUIWords.localPlayerGold_6D7C2C)))
	render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.yellow))
	font := render.GetFonts().AsFont(inventorySmallFont_6D8068)
	width := int32(render.GetStringSizeWrapped(font, gold, 0).X)
	render.DrawString(font, gold, image.Pt(int(x-width+43), int(y+36)))
	if inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode {
		drawInventoryImage(render, inventoryImageIdentifyLit, x, y+50)
	}
	if MinimapVisible_473670() != 0 {
		drawInventoryImage(render, inventoryImageMapLit, x, y+100)
	}
	for row := range inventoryRows {
		rowY := y - int32(legacyWords.inventoryPanelScrollY_6D7C04) + 50*int32(row)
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
				drawInventoryTrayCell(render, cell, x+60+50*int32(column), rowY)
			}
		}
	}
	return y + 150
}

func drawInventoryTrayCell(render Render2, cell *inventoryCell, x, y int32) {
	drawable := cell.drawable
	data := render.Data()
	data.SetAlphaEnabled(true)
	data.SetAlpha(0x40)
	durability, maximum := float64(drawable.ItemDurability), float64(drawable.ItemMaxDurability)
	color := uint32(0x80000000)
	if durability < maximum*memmap.Float64(0x581450, 9608) {
		color = memmap.Uint32(0x85B3FC, 940)
	} else if durability < maximum*math.Float64frombits(uint64(legacyWords.doubleHalfBits_583998)) {
		color = clientRenderColors.yellow
	}
	if color != 0x80000000 {
		data.SetColor2(noxcolor.RGBA5551(color))
		render.DrawRectFilledOpaque(int(x), int(y), 50, 50, data.Color2())
	}
	data.SetAlpha(0x80)
	switch {
	case cell.equipped != 0:
		drawInventoryImage(render, inventoryImageEquipRing, x, y)
	case cell.alternate != 0 || (inventoryAlternateHands.shield != 0 && slices.Contains(cell.codes[:cell.count], inventoryAlternateHands.shield)):
		drawInventoryImage(render, inventoryImageQuickItemRing, x, y)
	case cell.codes[0] == clientItemStorageNative.equippedItemCode:
		if alt := savedAlternateWeaponCell(); alt != nil && alt.drawable != nil &&
			alt.drawable.ObjClass&0x1000000 != 0 && alt.drawable.ObjSubClass&0xc != 0 {
			drawInventoryImage(render, inventoryImageQuickItemRing, x, y)
		}
	}
	data.SetAlphaEnabled(false)
	drawable.WorldPosition = image.Pt(int(x+25), int(y+25))
	if drawable.DrawFuncPtr != nil {
		drawable.CallDrawUnchecked(inventoryViewportNative())
	}
	item := (*client.DrawableUnionItem)(unsafe.Pointer(&drawable.Union))
	if inventoryOwner.interactionMode_6D4A9C == inventoryShopMode {
		depletedAmmo := drawable.ObjClass&0x1000 != 0 && item.MaxCharges != 0 && item.CurrentCharges < item.MaxCharges
		if (drawable.ItemDurability == drawable.ItemMaxDurability || drawable.ItemMaxDurability == 0) && !depletedAmmo {
			render.DrawRectFilledAlpha(int(x), int(y), 50, 50)
		}
	}
	font := render.GetFonts().AsFont(inventorySmallFont_6D8068)
	if cell.count > 1 {
		data.SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
		render.DrawString(font, strconv.Itoa(int(cell.count)), image.Pt(int(x+6), int(y+6)))
	}
	if drawable.ObjClass&0x13001000 != 0 && item.CurrentCharges >= 0 {
		text := strconv.Itoa(int(item.CurrentCharges))
		data.SetTextColor(noxcolor.RGBA5551(clientRenderColors.skyBlue))
		width := int32(render.GetStringSizeWrapped(font, text, 0).X)
		render.DrawString(font, text, image.Pt(int(x-width+44), int(y+6)))
	}
}
