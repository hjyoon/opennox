package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type inventoryRuntimeOwner struct {
	equipped               [9]*client.Drawable // GAME.EXE heads at 006D4AA4.
	root                   *gui.Window         // GAME.EXE window slot at 006D7BC8.
	interactionMode_6D4A9C uint32              // GAME.EXE reads this word at 004675B0.
}

const (
	inventoryBrowseMode      = 0
	inventoryWorldTargetMode = 4 // Set at 00461A59 before the world-target prompt.
	inventoryIdentifyMode    = 5 // Set at 00465CAF when Identify is opened.
	inventoryShopMode        = 6 // Set at 00467657 while the shop owns inventory input.
)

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
		return unsafe.Pointer(&inventoryOwner.interactionMode_6D4A9C)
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
		for drawable := head; drawable != nil; drawable = drawable.NextDrawable {
			if drawable.TypeIDVal == thingType {
				return drawable
			}
		}
	}
	return nil
}

func inventoryStateHasClass461930() int32 {
	for _, head := range inventoryStateNativeHeads() {
		for drawable := head; drawable != nil; drawable = drawable.NextDrawable {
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

func clearInventoryShopMode_467680() {
	state := (*uint32)(inventoryStateNativeSlot(1))
	if *state == inventoryShopMode {
		*state = inventoryBrowseMode
	}
}

// GAME.EXE 00467744 records the last quiver's network code in 006D7BEC.
func setLastQuiverCode_467740(code int32) int32 {
	clientItemStorageNative.equippedItemCode = uint32(code)
	return code
}

var clientInventoryViewport, _ = alloc.NewHigh(noxrender.Viewport{})
var clientInventoryDragged *client.Drawable
var (
	inventoryIdentifyItem_6D7E60     *client.Drawable // GAME.EXE 00462912 reads the current selection.
	inventoryIdentifyLastItem_6D7E64 *client.Drawable // GAME.EXE 0046299A records the selection displayed in the panel.
)

func legacyViewportFromWords32(words *[13]uint32) noxrender.Viewport {
	point := func(i int) image.Point {
		return image.Pt(int(int32(words[i])), int(int32(words[i+1])))
	}
	return noxrender.Viewport{
		Screen:       image.Rectangle{Min: point(0), Max: point(2)},
		World:        image.Rectangle{Min: point(4), Max: point(6)},
		Size:         point(8),
		ReservedAt28: uint(words[10]),
		ReservedAt2C: uint(words[11]),
		CameraShakeY: int(int32(words[12])),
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
	return int(memmap.Uint8(0x5D4594, inventoryAnimationStateOffset_6D4AA0))
}

func Nox_client_inventoryAnimationOffset() int {
	return int(int32(legacyWords.inventoryTrayOffsetY_5A83F8))
}

func Nox_client_inventoryHasDragged() bool {
	return clientInventoryDragged != nil
}

// InventoryWindow_4676A0 returns the inventory root window stored at 006D7BC8.
func InventoryWindow_4676A0() *gui.Window {
	return inventoryOwner.root
}

func inventoryEquippedWeaponDrawable() *client.Drawable {
	bow := memmap.PtrUint32(0x5D4594, 1063640)
	if *bow == 0 {
		*bow = uint32(GetClient().Cli().Things.IndByID("Bow"))
	}
	equipped := inventoryStateNativeHeads()
	for item := equipped[8]; item != nil; item = item.NextDrawable {
		if item.TypeIDVal == *bow {
			return equipped[8]
		}
	}
	return equipped[7]
}

func inventoryEquippedShieldDrawable() *client.Drawable {
	for item := inventoryStateNativeHeads()[8]; item != nil; item = item.NextDrawable {
		if inventoryShieldDrawable(item) {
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
				currentHealth = uint16(cell.drawable.ItemDurability)
				maximumHealth = uint16(cell.drawable.ItemMaxDurability)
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
	return cell != nil && cell.equipped != 0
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
	return inventoryAlternateWeaponDrawable()
}
