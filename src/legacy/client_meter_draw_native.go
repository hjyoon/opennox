package legacy

/*
#include "GAME2_1.h"
#include "GAME2_3.h"

*/
import "C"

import (
	"math"
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func meterWindowPosition(win *C.nox_window) (C.int, C.int) {
	var x, y C.uint
	nox_client_wndGetPosition_46AA60(win, &x, &y)
	return C.int(x), C.int(y)
}

//export sub_470F40_draw
func sub_470F40_draw(win *C.nox_window, _ *C.nox_window_data) C.int {
	meter := &clientMeterRecords[uintptr(win.widget_data)]
	x, y := meterWindowPosition(win)
	var w, h C.int
	nox_window_get_size(win, &w, &h)
	meter.color_2 = meter.color_1
	if meter.field_2 == 0 {
		sub_465D50_draw(win)
		return 1
	}
	progress := int32((meter.field_1 << 8) / meter.field_2)
	dial := true
	if progress >= 256 {
		dial = false
		progress = 1
		if weapon := sub_4678D0(); weapon != nil {
			current, maximum := float64(weapon.field_73_1), float64(weapon.field_73_2)
			if current < maximum*memmap.Float64(0x581450, 9608) {
				meter.color_2 = C.uint32_t(memmap.Uint32(0x85B3FC, 940))
				dial = true
			} else if current < maximum*math.Float64frombits(uint64(legacyWords.qword_581450_9544)) {
				meter.color_2 = renderPalette.yellow
				dial = true
			}
		}
	}
	if dial {
		nox_client_drawEnableAlpha_434560(1)
		nox_client_drawSetAlpha_434580(0x40)
		sub_4AE6F0(int32(x+w/2), int32(y+h/2), int32(w/2), progress, int32(meter.color_2))
		nox_client_drawEnableAlpha_434560(0)
	}
	sub_465D50_draw(win)
	return 1
}

const meterChargeRows = 61

func drawMeterChargeRow(x, y C.int, row uintptr) {
	pos := memmap.PtrT[[3]byte](0x587000, 147904+8*row)
	nox_client_drawRectFilledOpaque_49CE30(int32(x+C.int(pos[0])), int32(y+C.int(pos[1])), int32(pos[2]), 1)
}

//export sub_471250
func sub_471250(win *C.nox_window, _ *C.nox_window_data) C.int {
	meter := &clientMeterRecords[uintptr(win.widget_data)]
	x, y := meterWindowPosition(win)
	if meter.field_2 == 0 {
		nox_client_drawSetColor_434460(int32(meter.color_1))
		nox_client_drawEnableAlpha_434560(1)
		for row := range uintptr(meterChargeRows) {
			drawMeterChargeRow(x, y, row)
		}
		nox_client_drawEnableAlpha_434560(0)
		return 1
	}

	sequence := uint32(nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	maximum := int32(meter.field_2)
	if maximum <= 0 {
		return 1
	}
	gap := int32(1)
	if maximum > 30 {
		gap = 0
	}
	rowsPerCharge := (gap+meterChargeRows)/maximum - gap
	fraction := float32(float64(gap+meterChargeRows-maximum*((gap+meterChargeRows)/maximum)) / float64(maximum))
	phase := float32(0.001)
	unit := math.Float64frombits(uint64(legacyWords.qword_581450_9512))
	bottom := meterChargeRows - rowsPerCharge
	for cell := uint32(0); ; cell++ {
		color := meter.color_2
		if cell < uint32(meter.field_1) {
			color = meter.color_1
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
		nox_client_drawSetColor_434460(int32(color))
		nox_client_drawEnableAlpha_434560(1)
		if row < 0 {
			count += row
			row = 0
		}
		for end := min(row+count, meterChargeRows); row < end; row++ {
			last := memmap.PtrUint32(0x587000, 147908+8*uintptr(row))
			if *last != sequence {
				drawMeterChargeRow(x, y, uintptr(row))
				*last = sequence
			}
		}
		nox_client_drawEnableAlpha_434560(0)
		if cell+1 >= uint32(meter.field_2) {
			break
		}
	}
	return 1
}

func meterDecimalText(buffer *[16]uint16, number int32) *wchar2_t {
	p := (*wchar2_t)(unsafe.Pointer(buffer))
	WStrCopy(p, len(buffer), strconv.FormatInt(int64(number), 10))
	return p
}

//export sub_471450
func sub_471450(win *C.nox_window, _ *C.nox_window_data) C.int {
	var buffer [16]uint16
	meter := &clientMeterRecords[uintptr(win.widget_data)]
	text := meterDecimalText(&buffer, int32(meter.field_1))
	nox_xxx_drawSetTextColor_434390(int32(renderPalette.white))
	var width C.int
	nox_xxx_drawGetStringSize_43F840(meterState.font, text, &width, nil, 0)
	x, y := meterWindowPosition(win)
	nox_xxx_drawString_43F6E0(meterState.font, text, int32(x-width/2+8), int32(y+1))
	return 1
}

//export nox_xxx_guiBottleSlotDrawFn_471A80
func nox_xxx_guiBottleSlotDrawFn_471A80(win *C.nox_window, _ *C.nox_window_data) C.int {
	return C.int(drawClientBottle(asWindow(win), nil))
}

//export nox_xxx_guiBottleSlotProc_471B90
func nox_xxx_guiBottleSlotProc_471B90(win *C.nox_window, event C.int) C.int {
	return C.int(handleClientBottleEvent(asWindow(win), int(event)))
}

//export nox_xxx_drawHealthManaBar_471C00
func nox_xxx_drawHealthManaBar_471C00(win *C.nox_window, _ *C.nox_window_data) C.int {
	return C.int(drawClientFloatingMeter(asWindow(win), nil))
}
