package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type inventoryRuntimeOwner struct {
	equipped [9]*client.Drawable
	root     *gui.Window
	mode     uint32
}

var inventoryOwner, _ = alloc.New(inventoryRuntimeOwner{})

var inventoryWindowOwner struct {
	panel, weapon, identify, slider, weaponHUD  *gui.Window
	journal, stats, scrollUp, scrollDown, close *gui.Window
}

func inventoryStateNativeSlot(index int) unsafe.Pointer {
	switch uint32(index) {
	case 0:
		return unsafe.Pointer(&inventoryOwner.equipped[0])
	case 1:
		return unsafe.Pointer(&inventoryOwner.mode)
	case 2:
		return unsafe.Pointer(&inventoryOwner.root)
	default:
		return nil
	}
}

func inventoryStateNativeHeads() *[9]*client.Drawable {
	return &inventoryOwner.equipped
}

func inventoryStateFindType461600(thingType uint32) *client.Drawable {
	for _, head := range inventoryStateNativeHeads() {
		for drawable := head; drawable != nil; drawable = drawable.NextPtr {
			if drawable.TypeIDVal == thingType {
				return drawable
			}
		}
	}
	return nil
}

func inventoryStateHasClass461930() int32 {
	for _, head := range inventoryStateNativeHeads() {
		for drawable := head; drawable != nil; drawable = drawable.NextPtr {
			if uint32(drawable.ObjClass)&0x01001000 != 0 {
				return 1
			}
		}
	}
	return 0
}

func inventoryStateBounds464B40(column, row int32) int32 {
	if column >= 0 && column < 4 && row >= 0 && row < 21 {
		return 1
	}
	return 0
}

func inventoryStateEquippedZone465990(point ntype.Point32) int32 {
	point.X -= 11
	point.Y -= 15
	heads := inventoryStateNativeHeads()
	zones := memmap.PtrT[[9][4]int32](0x587000, 136192)
	for slot := range zones {
		if guiGeometryPointInRect4281F0(&point, &zones[slot]) == 0 {
			continue
		}
		switch {
		case slot == 0 && heads[0] == nil:
			continue
		case slot == 6:
			if inventoryEquippedShieldDrawable() != nil {
				return 8
			}
			return 5
		default:
			return int32(slot)
		}
	}
	return -1
}

func inventoryStateReset467680() {
	state := (*uint32)(inventoryStateNativeSlot(1))
	if *state == 6 {
		*state = 0
	}
}

func inventoryStateSet467740(value int32) int32 {
	clientItemStorageNative.equippedItemCode = uint32(value)
	return value
}

var clientInventoryViewport, _ = alloc.NewHigh(noxrender.Viewport{})
var clientInventoryDragged *client.Drawable
var inventoryTooltipItem, inventoryPreviousTooltipItem *client.Drawable

func legacyViewportFromWords32(words *[13]uint32) noxrender.Viewport {
	point := func(i int) image.Point {
		return image.Pt(int(int32(words[i])), int(int32(words[i+1])))
	}
	return noxrender.Viewport{
		Screen:   image.Rectangle{Min: point(0), Max: point(2)},
		World:    image.Rectangle{Min: point(4), Max: point(6)},
		Size:     point(8),
		Field10:  uint(words[10]),
		Field11:  uint(words[11]),
		Jiggle12: int(int32(words[12])),
	}
}

func inventoryViewportNative() *noxrender.Viewport {
	words := memmap.PtrT[[13]uint32](0x5D4594, 1049732)
	*clientInventoryViewport = legacyViewportFromWords32(words)
	return clientInventoryViewport
}

func setInventoryDragged(drawable *client.Drawable) {
	clientInventoryDragged = drawable
	if unsafe.Sizeof(uintptr(0)) == 4 {
		*memmap.PtrUint32(0x5D4594, 1049848) = uint32(uintptr(drawable.C()))
	}
}

func Nox_client_inventoryAnimationState() int {
	return int(memmap.Uint8(0x5D4594, 1049868))
}

func Nox_client_inventoryAnimationOffset() int {
	return int(int32(legacyWords.dword_587000_136184))
}

func Nox_client_inventoryHasDragged() bool {
	return clientInventoryDragged != nil
}

func Get_dword_5d4594_1062452() *gui.Window {
	return inventoryOwner.root
}

func inventoryEquippedWeaponDrawable() *client.Drawable {
	bow := memmap.PtrUint32(0x5D4594, 1063640)
	if *bow == 0 {
		*bow = uint32(GetClient().Cli().Things.IndByID("Bow"))
	}
	equipped := inventoryStateNativeHeads()
	for item := equipped[8]; item != nil; item = item.NextPtr {
		if item.TypeIDVal == *bow {
			return equipped[8]
		}
	}
	return equipped[7]
}

func inventoryEquippedShieldDrawable() *client.Drawable {
	for item := inventoryStateNativeHeads()[8]; item != nil; item = item.NextPtr {
		if item.Class().Has(object.ClassArmor) && item.SubClass().AsArmor().Has(object.ArmorShield) {
			return item
		}
	}
	return nil
}

func inventoryItemCell(row, column int, thingType uint32) *inventoryCell {
	cell := saveInventoryCell(row, column)
	if cell.count == 0 || cell.drawable == nil || uint32(cell.drawable.TypeIDVal) != thingType {
		return nil
	}
	return cell
}

func Nox_client_inventoryItemState(thingType uint32) (found bool, count uint32, currentHealth, maximumHealth uint16) {
	for row := range inventoryRows {
		for column := range inventoryColumns {
			cell := inventoryItemCell(row, column, thingType)
			if cell == nil {
				continue
			}
			count += uint32(cell.count)
			if !found {
				currentHealth = uint16(cell.drawable.Field_73_1)
				maximumHealth = uint16(cell.drawable.Field_73_2)
				found = true
			}
		}
	}
	return
}

func Nox_client_inventoryItemLocation(thingType uint32) (found bool, column, row int, netCode uint32) {
	for row := range inventoryRows {
		for column := range inventoryColumns {
			if cell := inventoryItemCell(row, column, thingType); cell != nil {
				return true, column, row, cell.codes[0]
			}
		}
	}
	return false, -1, -1, 0
}

func InventoryWindow() *gui.Window {
	return inventoryWindowOwner.panel
}

func InventoryIdentifyWindow() *gui.Window {
	return inventoryWindowOwner.identify
}

func InventoryScrollButton(down bool) *gui.Window {
	if down {
		return inventoryWindowOwner.scrollDown
	}
	return inventoryWindowOwner.scrollUp
}

func InventoryGridMetrics() (columns, rows, filled, lastRow int) {
	lastRow = -1
	// The final native row holds equipped items outside the tray.
	for row := range inventoryRows - 1 {
		for column := range inventoryColumns {
			cell := saveInventoryCell(row, column)
			if cell.drawable != nil && cell.count != 0 {
				filled++
				lastRow = row
			}
		}
	}
	return inventoryColumns, inventoryRows, filled, lastRow
}

func InventoryCellDrawable(column, row int) *client.Drawable {
	if cell := inventoryTrayCell(column, row); cell != nil {
		return cell.drawable
	}
	return nil
}

func InventoryCellEquipped(column, row int) bool {
	cell := inventoryTrayCell(column, row)
	return cell != nil && cell.field132 != 0
}

func inventoryTrayCell(column, row int) *inventoryCell {
	column, row = int(int32(column)), int(int32(row))
	if column < 0 || column >= inventoryColumns || row < 0 || row >= inventoryRows-1 {
		return nil
	}
	cell := saveInventoryCell(row, column)
	if cell.count == 0 || cell.drawable == nil {
		return nil
	}
	return cell
}

func InventoryWeaponWindow(alternate bool) *gui.Window {
	if alternate {
		return inventoryWindowOwner.weapon
	}
	return clientTubeMeters[4].win
}

func InventoryWeaponDrawable(alternate bool) *client.Drawable {
	if !alternate {
		return inventoryEquippedWeaponDrawable()
	}
	if cell := savedAlternateWeaponCell(); cell != nil {
		return cell.drawable
	}
	return nil
}
