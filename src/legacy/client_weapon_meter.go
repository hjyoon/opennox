package legacy

import (
	"image"
	"math"
	"strconv"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var weaponMeterEventC, weaponMeterDrawC, weaponMeterTooltipC unsafe.Pointer
var weaponChargeDrawC, weaponChargeNumberDrawC unsafe.Pointer

const (
	weaponMeterFullTurn                     = 256
	equippedWeaponTooltipOffset_6DEF14      = 0x6DEF14 - 0x5D4594
	quiverTooltipTypeOffset_6DFFF8          = 0x6DFFF8 - 0x5D4594
	criticalWeaponDurabilityOffset_5839D8   = 0x5839D8 - 0x581450
	criticalWeaponWarningColorOffset_85B7A8 = 0x85B7A8 - 0x85B3FC
)

func initEquippedWeaponMeter(parent *gui.Window, x, y, width, height int32) {
	procedures := clientMeterCallbacks{weaponMeterEventC, weaponMeterDrawC}
	win := createMeterWindow(parent, gui.StatusEnabled|gui.StatusNoFocus, x, y, width, height, equippedWeaponTube,
		procedures, equippedWeaponMeterEvent, drawEquippedWeaponMeter_470F40, "")
	storeGUIWindowReference(&clientTubeMeters[equippedWeaponTube].win, win)
	if win == nil {
		return
	}
	if weaponMeterTooltipC != nil {
		win.SetTooltipFunc(weaponMeterTooltipC)
	} else {
		win.SetTooltip(func(*gui.Window, *gui.WindowData, uintptr) { equippedWeaponMeterTooltip_4710B0() })
	}
}

func initWeaponCharges_471160(parent *gui.Window, x, y, width, height int32) bool {
	charges := createMeterWindow(parent, gui.StatusEnabled|gui.StatusNoFocus, x, y, width, height, weaponChargesTube,
		clientMeterCallbacks{draw: weaponChargeDrawC}, nil, drawWeaponCharges_471250, "ToolTipCharges")
	storeGUIWindowReference(&clientTubeMeters[weaponChargesTube].win, charges)
	number := createMeterWindow(parent, gui.StatusEnabled|gui.StatusNoFocus, x-17, y-15, 15, 15, weaponChargeLabel,
		clientMeterCallbacks{draw: weaponChargeNumberDrawC}, nil, drawWeaponChargeNumber_471450, "ToolTipCharges")
	storeGUIWindowReference(&clientTubeMeters[weaponChargeLabel].win, number)
	return charges != nil
}

func equippedWeaponMeterEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleEquippedWeaponMeter_470E90(event.EventCode()))
}

func handleEquippedWeaponMeter_470E90(event int) int32 {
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

func equippedWeaponMeterTooltip_4710B0() int32 {
	current := inventoryCurrentWeapon_4615C0()
	if current == nil {
		SetCursorTooltipUTF16_4776B0(loadOriginalLocalizedString_40F1D0("ToolTipCurWeapon", clientMeterSource))
		return 1
	}
	text := memmap.PtrUint16(0x5D4594, equippedWeaponTooltipOffset_6DEF14)
	copyLegacyWide(text, ClientItemTooltipUTF16_4BF050(current))
	if current.ObjSubClass.AsWeapon().HasAny(object.WeaponBow | object.WeaponCrossbow) {
		quiverType := memmap.PtrUint32(0x5D4594, quiverTooltipTypeOffset_6DFFF8)
		if *quiverType == 0 {
			*quiverType = uint32(GetServer().S().Types.IndByID("Quiver"))
		}
		if quiver := findEquippedDrawableByType_461600(*quiverType); quiver != nil {
			appendLegacyWide(text, alloc.InternCString16("\n"))
			appendLegacyWide(text, ClientItemTooltipUTF16_4BF050(quiver))
		}
	}
	SetCursorTooltipUTF16_4776B0(text)
	return 1
}

func inventoryEquippedDurability_4678D0() *client.Drawable {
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

func drawEquippedWeaponMeter_470F40(win *gui.Window, _ *gui.WindowData) int {
	meter := &clientTubeMeters[uintptr(win.WidgetData)]
	pos, size := win.GlobalPos(), win.Size()
	x, y, w, h := int32(pos.X), int32(pos.Y), int32(size.X), int32(size.Y)
	hasCapacity := meter.maximum != 0
	var angle int32
	if hasCapacity {
		// 00470FB4 scales the DWORD by 256 before the signed divide at 00470FB8.
		angle = meter.scaledFill(weaponMeterFullTurn)
	}
	meter.shadow = meter.color
	if !hasCapacity {
		return drawInventoryCurrentWeapon_465D50(win)
	}
	drawSector := true
	if angle >= weaponMeterFullTurn {
		drawSector = false
		angle = 1
		if weapon := inventoryEquippedDurability_4678D0(); weapon != nil {
			current, maximum := float64(weapon.ItemDurability), float64(weapon.ItemMaxDurability)
			if current < maximum*memmap.Float64(0x581450, criticalWeaponDurabilityOffset_5839D8) {
				meter.shadow = memmap.Uint32(0x85B3FC, criticalWeaponWarningColorOffset_85B7A8)
				drawSector = true
			} else if current < maximum*math.Float64frombits(uint64(legacyWords.doubleHalfBits_583998)) {
				meter.shadow = clientRenderColors.yellow
				drawSector = true
			}
		}
	}
	if drawSector {
		render := GetClient().R2()
		render.Data().SetAlphaEnabled(true)
		render.Data().SetAlpha(0x40)
		render.DrawCircleSegment_4AE6F0(int(x+w/2), int(y+h/2), int(w/2), int(angle), noxcolor.RGBA5551(meter.shadow))
		render.Data().SetAlphaEnabled(false)
	}
	return drawInventoryCurrentWeapon_465D50(win)
}

const (
	weaponChargeRowCount         = 61
	weaponChargePhaseSeed_471334 = float32(0.001)
)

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

func drawWeaponChargeRow(render Render2, x, y int32, row *weaponChargeGaugeRow) {
	// The original adds the row offsets before passing signed DWORD coordinates.
	render.DrawRectFilledOpaquePacked(int(x+int32(row.x)), int(y+int32(row.y)), int(row.width), 1, render.Data().Color2Packed())
}

func weaponChargeLayout_47130C(maximum int32) (gap, rowsPerCharge int32, fraction float32) {
	if maximum <= 30 {
		gap = 1
	}
	rows := gap + weaponChargeRowCount
	rowsPerCell := rows / maximum
	remainder := rows - rowsPerCell*maximum
	fraction = legacycrt.Float32TowardZero(legacycrt.Div53TowardZero(float64(remainder), float64(maximum)))
	return gap, rowsPerCell - gap, fraction
}

func advanceWeaponChargePhase_471381(phase, fraction float32, unit float64) (next float32, extraRow bool) {
	// FST stores the phase as binary32 while FCOMP compares the x87 sum.
	sum := legacycrt.Add53TowardZero(float64(phase), float64(fraction))
	next = legacycrt.Float32TowardZero(sum)
	if sum >= unit {
		return legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(next), -unit)), true
	}
	return next, false
}

// drawWeaponCharges_471250 draws the charge gauge. GAME.EXE PE32 offset 0x071250.
func drawWeaponCharges_471250(win *gui.Window, _ *gui.WindowData) int {
	meter := &clientTubeMeters[uintptr(win.WidgetData)]
	pos := win.GlobalPos()
	x, y := int32(pos.X), int32(pos.Y)
	render := GetClient().R2()
	rows := weaponChargeGaugeRows_5AB1C0()
	if int32(meter.maximum) < 1 {
		render.Data().SetColor2Packed(meter.color)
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
	gap, rowsPerCharge, fraction := weaponChargeLayout_47130C(maximum)
	phase := weaponChargePhaseSeed_471334
	unit := math.Float64frombits(uint64(legacyWords.doubleOneBits_583978))
	bottom := weaponChargeRowCount - rowsPerCharge
	for cell := int32(0); ; cell++ {
		color := meter.shadow
		if cell < int32(meter.current) {
			color = meter.color
		}
		row, count := bottom, max(1, rowsPerCharge)
		bottom -= rowsPerCharge + gap
		nextPhase, extraRow := advanceWeaponChargePhase_471381(phase, fraction, unit)
		phase = nextPhase
		if extraRow {
			bottom--
			row--
			count++
		}
		render.Data().SetColor2Packed(color)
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

func drawWeaponChargeNumber_471450(win *gui.Window, _ *gui.WindowData) int {
	meter := &clientTubeMeters[uintptr(win.WidgetData)]
	text := strconv.Itoa(int(int32(meter.current)))
	render := GetClient().R2()
	render.Data().SetTextColorPacked(clientRenderColors.white)
	font := render.GetFonts().AsFont(clientTubeState.labelFont)
	width := int32(render.GetStringSizeWrapped(font, text, 0).X)
	pos := win.GlobalPos()
	render.DrawString(font, text, image.Pt(int(int32(pos.X)-width/2+8), int(int32(pos.Y)+1)))
	return 1
}
