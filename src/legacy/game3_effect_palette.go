package legacy

/*
#include "GAME3.h"
*/
import "C"

import (
	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_4B5CD0
func sub_4B5CD0() int32 {
	return initEffectGradient4B5CD0()
}

//export sub_4B64C0
func sub_4B64C0() int32 {
	return initEffectPalette4B64C0()
}

type game3LinePoint struct{ x, y int32 }

// game3HarpoonLines preserves the PE32 geometry and the three draw-call order.
// Keeping the scalar geometry separate also allows bounded original controls.
func game3HarpoonLines(a, b game3LinePoint, draw func(game3LinePoint, game3LinePoint, bool) int32) int32 {
	draw(a, b, false)
	dx, dy := b.x-a.x, b.y-a.y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx <= dy {
		draw(game3LinePoint{a.x - 1, a.y}, game3LinePoint{b.x - 1, b.y}, true)
		return draw(game3LinePoint{a.x + 1, a.y}, game3LinePoint{b.x + 1, b.y}, true)
	}
	draw(game3LinePoint{a.x, a.y - 1}, game3LinePoint{b.x, b.y - 1}, true)
	return draw(game3LinePoint{a.x, a.y + 1}, game3LinePoint{b.x, b.y + 1}, true)
}

//export sub_4B63B0
func sub_4B63B0(a, b *C.int2) int32 {
	colorSet, lastEdge := false, false
	return game3HarpoonLines(
		game3LinePoint{int32(a.field_0), int32(a.field_4)},
		game3LinePoint{int32(b.field_0), int32(b.field_4)},
		func(start, end game3LinePoint, edge bool) int32 {
			if !colorSet || edge != lastEdge {
				off := uintptr(1312492)
				if edge {
					off = 1312496
				}
				nox_client_drawSetColor_434460(int32(*memmap.PtrUint32(0x5D4594, off)))
				colorSet, lastEdge = true, edge
			}
			nox_client_drawAddPoint_49F500(start.x, start.y)
			nox_client_drawAddPoint_49F500(end.x, end.y)
			return nox_client_drawLineFromPoints_49E4B0()
		})
}
