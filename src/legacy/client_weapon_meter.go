package legacy

import (
	"image"
	"math"
	"strconv"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var weaponMeterEventC, weaponMeterDrawC, weaponMeterTooltipC unsafe.Pointer
var weaponChargeDrawC, weaponChargeNumberDrawC unsafe.Pointer

func initEquippedWeaponMeter(parent *gui.Window, x, y, width, height int32) {
	procedures := clientMeterCallbacks{weaponMeterEventC, weaponMeterDrawC}
	win := createMeterWindow(parent, 0x408, x, y, width, height, 4, procedures, equippedWeaponMeterEvent, drawEquippedWeaponMeter, "")
	storeGUIWindowReference(&clientTubeMeters[4].win, win)
	if win == nil {
		return
	}
	if weaponMeterTooltipC != nil {
		win.SetTooltipFunc(weaponMeterTooltipC)
	} else {
		win.SetTooltip(func(*gui.Window, *gui.WindowData, uintptr) { equippedWeaponMeterTooltip() })
	}
}

func initWeaponCharges(parent *gui.Window, x, y, width, height int32) bool {
	charges := createMeterWindow(parent, 1032, x, y, width, height, 5,
		clientMeterCallbacks{draw: weaponChargeDrawC}, nil, drawWeaponCharges_471250, "ToolTipCharges")
	storeGUIWindowReference(&clientTubeMeters[5].win, charges)
	number := createMeterWindow(parent, 1032, x-17, y-15, 15, 15, 6,
		clientMeterCallbacks{draw: weaponChargeNumberDrawC}, nil, drawWeaponChargeNumber, "ToolTipCharges")
	storeGUIWindowReference(&clientTubeMeters[6].win, number)
	return charges != nil
}

func equippedWeaponMeterEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleEquippedWeaponMeter(event.EventCode()))
}

func handleEquippedWeaponMeter(event int) int32 {
	switch event {
	case 5:
		SwapAlternateEquipment_4672C0()
		return 1
	case 8, 12, 16:
		return 0
	default:
		return 1
	}
}

func equippedWeaponMeterTooltip() int32 {
	current := inventoryEquippedWeaponDrawable()
	if current == nil {
		SetCursorTooltipUTF16_4776B0(loadLocalizedString("ToolTipCurWeapon", clientMeterSource))
		return 1
	}
	text := memmap.PtrUint16(0x5D4594, 1091968)
	copyLegacyWide(text, inventoryAskInfoWide(current))
	if current.ObjSubClass&0xc != 0 {
		quiverType := memmap.PtrUint32(0x5D4594, 1096292)
		if *quiverType == 0 {
			*quiverType = uint32(GetServer().S().Types.IndByID("Quiver"))
		}
		if quiver := inventoryStateFindType461600(*quiverType); quiver != nil {
			appendLegacyWide(text, alloc.InternCString16("\n"))
			appendLegacyWide(text, inventoryAskInfoWide(quiver))
		}
	}
	SetCursorTooltipUTF16_4776B0(text)
	return 1
}

func inventoryEquippedDurability() *client.Drawable {
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return nil
	}
	if item := inventoryEquippedWeapon(player.WeaponEquip); item != nil {
		if cell, _ := findInventoryCode(item.NetCode32); cell != nil {
			return cell.drawable
		}
	}
	return nil
}

func drawEquippedWeaponMeter(win *gui.Window, _ *gui.WindowData) int {
	meter := &clientTubeMeters[uintptr(win.WidgetData)]
	pos, size := win.GlobalPos(), win.Size()
	x, y, w, h := int32(pos.X), int32(pos.Y), int32(size.X), int32(size.Y)
	meter.shadow = meter.color
	if meter.maximum == 0 {
		return drawInventoryCurrentWeapon(win)
	}
	progress := int32((meter.current << 8) / meter.maximum)
	dial := true
	if progress >= 256 {
		dial = false
		progress = 1
		if weapon := inventoryEquippedDurability(); weapon != nil {
			current, maximum := float64(weapon.ItemDurability), float64(weapon.ItemMaxDurability)
			if current < maximum*memmap.Float64(0x581450, 9608) {
				meter.shadow = memmap.Uint32(0x85B3FC, 940)
				dial = true
			} else if current < maximum*math.Float64frombits(uint64(legacyWords.doubleHalfBits_583998)) {
				meter.shadow = clientRenderColors.yellow
				dial = true
			}
		}
	}
	if dial {
		render := GetClient().R2()
		render.Data().SetAlphaEnabled(true)
		render.Data().SetAlpha(0x40)
		render.DrawCircleSegment(int(x+w/2), int(y+h/2), int(w/2), int(progress), noxcolor.RGBA5551(meter.shadow))
		render.Data().SetAlphaEnabled(false)
	}
	return drawInventoryCurrentWeapon(win)
}

const weaponChargeRowCount = 61

type weaponChargeGaugeRow struct {
	x                 uint8 // PE32 +0x00.
	y                 uint8 // PE32 +0x01.
	width             uint8 // PE32 +0x02.
	_                 uint8
	lastInputSequence uint32 // PE32 +0x04, compared at GAME.EXE 004713E1.
}

func weaponChargeGaugeRows_5AB1C0() *[weaponChargeRowCount]weaponChargeGaugeRow {
	return memmap.PtrT[[weaponChargeRowCount]weaponChargeGaugeRow](0x587000, 0x5AB1C0-0x587000)
}

func drawWeaponChargeRow(render Render2, x, y int, row *weaponChargeGaugeRow) {
	render.DrawRectFilledOpaque(x+int(row.x), y+int(row.y), int(row.width), 1, render.Data().Color2())
}

// drawWeaponCharges_471250 draws the charge gauge. GAME.EXE PE32 offset 0x071250.
func drawWeaponCharges_471250(win *gui.Window, _ *gui.WindowData) int {
	meter := &clientTubeMeters[uintptr(win.WidgetData)]
	pos := win.GlobalPos()
	x, y := int(int32(pos.X)), int(int32(pos.Y))
	render := GetClient().R2()
	rows := weaponChargeGaugeRows_5AB1C0()
	if int32(meter.maximum) < 1 {
		render.Data().SetColor2(noxcolor.RGBA5551(meter.color))
		render.Data().SetAlphaEnabled(true)
		for i := range rows {
			drawWeaponChargeRow(render, x, y, &rows[i])
		}
		render.Data().SetAlphaEnabled(false)
		return 1
	}

	sequence := uint32(GetClient().GetInputSeq())
	maximum := int32(meter.maximum)
	if maximum <= 0 {
		return 1
	}
	gap := int32(1)
	if maximum > 30 {
		gap = 0
	}
	rowsPerCharge := (gap+weaponChargeRowCount)/maximum - gap
	fraction := float32(float64(gap+weaponChargeRowCount-maximum*((gap+weaponChargeRowCount)/maximum)) / float64(maximum))
	phase := float32(0.001)
	unit := math.Float64frombits(uint64(legacyWords.doubleOneBits_583978))
	bottom := weaponChargeRowCount - rowsPerCharge
	for cell := int32(0); ; cell++ {
		color := meter.shadow
		if cell < int32(meter.current) {
			color = meter.color
		}
		row, count := bottom, max(1, rowsPerCharge)
		bottom -= rowsPerCharge + gap
		phase = float32(phase + fraction)
		if float64(phase) >= unit {
			bottom--
			row--
			count++
			phase = float32(float64(phase) - unit)
		}
		render.Data().SetColor2(noxcolor.RGBA5551(color))
		render.Data().SetAlphaEnabled(true)
		if row < 0 {
			count += row
			row = 0
		}
		for end := min(row+count, weaponChargeRowCount); row < end; row++ {
			entry := &rows[row]
			if entry.lastInputSequence != sequence {
				drawWeaponChargeRow(render, x, y, entry)
				entry.lastInputSequence = sequence
			}
		}
		render.Data().SetAlphaEnabled(false)
		if cell+1 >= int32(meter.maximum) {
			break
		}
	}
	return 1
}

func drawWeaponChargeNumber(win *gui.Window, _ *gui.WindowData) int {
	meter := &clientTubeMeters[uintptr(win.WidgetData)]
	text := strconv.Itoa(int(int32(meter.current)))
	render := GetClient().R2()
	render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
	font := render.GetFonts().AsFont(clientTubeState.labelFont)
	width := int32(render.GetStringSizeWrapped(font, text, 0).X)
	pos := win.GlobalPos()
	render.DrawString(font, text, image.Pt(int(int32(pos.X)-width/2+8), int(int32(pos.Y)+1)))
	return 1
}
